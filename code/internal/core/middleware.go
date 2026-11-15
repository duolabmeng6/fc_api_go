package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type bodyLogWriter struct {
	gin.ResponseWriter
	context   *gin.Context
	body      *bytes.Buffer
	limit     int64
	truncated bool
}

func (w *bodyLogWriter) Write(data []byte) (int, error) {
	n, err := w.ResponseWriter.Write(data)
	if n > 0 {
		w.body.Write(data[:w.captureLength(n)])
	}
	return n, err
}

func (w *bodyLogWriter) WriteString(data string) (int, error) {
	n, err := w.ResponseWriter.WriteString(data)
	if n > 0 {
		w.body.WriteString(data[:w.captureLength(n)])
	}
	return n, err
}

func (w *bodyLogWriter) captureLength(size int) int {
	if !shouldLogResponseBody(w.context) {
		w.truncated = true
		return 0
	}
	remaining := w.limit - int64(w.body.Len())
	if int64(size) > remaining {
		w.truncated = true
		return int(remaining)
	}
	return size
}

type requestSummary struct {
	Headers       map[string]string
	QueryParams   map[string]any
	ContentType   string
	ContentLength *int64
	Body          any
	FilesInfo     []UploadedFileInfo
	FormBody      map[string]any
	TooLarge      bool
}

func RequestLifecycleMiddleware(requestBodyLimit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		requestID := uuid.NewString()
		fcContext := extractFCContext(c.Request)
		fcRequestID, _ := fcContext["fc_request_id"].(string)
		clientIP := GetClientIP(c)

		c.Set(ContextStartTime, start)
		c.Set(ContextRequestID, requestID)
		c.Set(ContextFCRequestID, fcRequestID)
		c.Set(ContextFCContext, fcContext)
		if fcRequestID != "" {
			c.Header("x-fc-request-id", fcRequestID)
		}

		writer := &bodyLogWriter{ResponseWriter: c.Writer, context: c, body: bytes.NewBuffer(nil), limit: logBodyMaxBytes()}
		c.Writer = writer

		defer func() {
			if c.Request != nil && c.Request.MultipartForm != nil {
				_ = c.Request.MultipartForm.RemoveAll()
			}
			if recovered := recover(); recovered != nil {
				err := fmt.Errorf("%v", recovered)
				GetLogger("error").Error("Unhandled panic", buildErrorFields(c, err, debug.Stack()))
				if !c.Writer.Written() {
					JSON(c, gin.H{}, JSONOptions{Code: 500, Status: 500, Msg: "服务器内部错误"})
				}
				logResponse(c, writer, nil, clientIP, fcContext, start)
				c.Abort()
			}
		}()

		summary := buildRequestSummary(c, requestBodyLimit)
		logRequest(c, summary, clientIP, fcContext)

		if summary.TooLarge {
			JSON(c, gin.H{}, JSONOptions{Code: 413, Status: 413, Msg: "上传内容过大"})
			c.Abort()
			logResponse(c, writer, &summary, clientIP, fcContext, start)
			return
		}

		c.Next()

		if len(c.Errors) > 0 && !c.Writer.Written() {
			writeAppError(c, c.Errors.Last().Err)
		}

		logResponse(c, writer, &summary, clientIP, fcContext, start)
	}
}

func writeAppError(c *gin.Context, err error) {
	if err == nil {
		return
	}
	appErr, ok := err.(*AppError)
	if !ok {
		GetLogger("error").Error("Unhandled exception", buildErrorFields(c, err, debug.Stack()))
		JSON(c, gin.H{}, JSONOptions{Code: 500, Status: 500, Msg: "服务器内部错误"})
		return
	}

	if appErr.StatusCode >= 500 {
		GetLogger("error").Error(appErr.LogMessage, buildErrorFields(c, appErr, debug.Stack()))
	}
	JSON(c, appErr.Data, JSONOptions{
		Code:   appErr.Code,
		Status: appErr.StatusCode,
		Msg:    appErr.Msg,
	})
}

func buildRequestSummary(c *gin.Context, requestBodyLimit int64) requestSummary {
	request := c.Request
	summary := requestSummary{
		Headers:     headersForLog(request),
		QueryParams: getQueryParams(request),
	}
	if request == nil {
		return summary
	}

	contentType := request.Header.Get("content-type")
	if contentType != "" {
		summary.ContentType = contentType
	}
	if contentLength := parseContentLength(request.Header.Get("content-length")); contentLength != nil {
		summary.ContentLength = contentLength
		if *contentLength > requestBodyLimit {
			summary.TooLarge = true
			return summary
		}
	}

	if strings.Contains(contentType, "multipart/form-data") {
		request.Body = http.MaxBytesReader(c.Writer, request.Body, requestBodyLimit)
		if err := request.ParseMultipartForm(32 << 20); err != nil {
			if strings.Contains(err.Error(), "request body too large") {
				summary.TooLarge = true
			}
			return summary
		}
		formBody, filesInfo := summarizeMultipartForm(request.MultipartForm)
		summary.FormBody = formBody
		summary.FilesInfo = filesInfo
		if len(formBody) > 0 {
			c.Set(ContextFormBody, formBody)
		}
		if len(filesInfo) > 0 {
			c.Set(ContextFilesInfo, filesInfo)
		}
		return summary
	}

	if request.Body == nil {
		return summary
	}
	raw, tooLarge := readLimitedBody(request.Body, requestBodyLimit)
	request.Body = io.NopCloser(bytes.NewReader(raw))
	if tooLarge {
		summary.TooLarge = true
		return summary
	}
	if len(raw) == 0 {
		return summary
	}

	c.Set(ContextRawBody, raw)
	if strings.Contains(contentType, "application/json") {
		var decoded any
		if err := json.Unmarshal(raw, &decoded); err == nil {
			summary.Body = decoded
			return summary
		}
	}
	if strings.Contains(contentType, "application/x-www-form-urlencoded") {
		formBody := ParseURLEncoded(string(raw))
		summary.FormBody = formBody
		c.Set(ContextFormBody, formBody)
		return summary
	}
	summary.Body = string(raw)
	return summary
}

func readLimitedBody(body io.Reader, limit int64) ([]byte, bool) {
	var buffer bytes.Buffer
	limited := io.LimitReader(body, limit+1)
	_, _ = buffer.ReadFrom(limited)
	raw := buffer.Bytes()
	if int64(len(raw)) > limit {
		return raw[:limit], true
	}
	return raw, false
}

func logRequest(c *gin.Context, summary requestSummary, clientIP string, fcContext FCContext) {
	fields := map[string]any{
		"type":          "request",
		"method":        c.Request.Method,
		"path":          c.Request.URL.Path,
		"request_body":  summary.AsLogBody(),
		"client_ip":     clientIP,
		"request_id":    c.GetString(ContextRequestID),
		"fc_request_id": c.GetString(ContextFCRequestID),
	}
	for key, value := range fcContext {
		fields[key] = value
	}
	GetLogger("app").Info("Request received", fields)
}

func logResponse(c *gin.Context, writer *bodyLogWriter, summary *requestSummary, clientIP string, fcContext FCContext, start time.Time) {
	status := c.Writer.Status()
	if status == 0 {
		status = http.StatusOK
	}
	var requestBody any
	if summary != nil {
		requestBody = summary.AsLogBody()
	}
	fields := map[string]any{
		"type":          "response",
		"method":        c.Request.Method,
		"path":          c.Request.URL.Path,
		"status_code":   status,
		"duration_ms":   roundDurationMS(time.Since(start)),
		"request_body":  requestBody,
		"client_ip":     clientIP,
		"request_id":    c.GetString(ContextRequestID),
		"fc_request_id": c.GetString(ContextFCRequestID),
	}
	if shouldLogResponseBody(c) {
		contentType := c.Writer.Header().Get("content-type")
		if writer.truncated && strings.Contains(strings.ToLower(contentType), "json") {
			// Partial JSON cannot be decoded and key-based redaction would be bypassed.
			fields["response_body"] = "[truncated]"
		} else {
			fields["response_body"] = summarizeResponseBody(contentType, writer.body)
		}
		if writer.truncated {
			fields["response_body_truncated"] = true
		}
	}
	for key, value := range fcContext {
		fields[key] = value
	}
	GetLogger("app").Info("Response sent", fields)
}

func shouldLogResponseBody(c *gin.Context) bool {
	value, ok := c.Get(ContextLogResponse)
	if !ok {
		return true
	}
	enabled, ok := value.(bool)
	return !ok || enabled
}

func (s requestSummary) AsLogBody() map[string]any {
	body := map[string]any{}
	if len(s.Headers) > 0 {
		body["headers"] = s.Headers
	}
	if len(s.QueryParams) > 0 {
		body["query_params"] = s.QueryParams
	}
	if s.ContentType != "" {
		body["content_type"] = s.ContentType
	}
	if s.ContentLength != nil {
		body["content_length"] = *s.ContentLength
	}
	if len(s.FilesInfo) > 0 {
		body["files"] = s.FilesInfo
	}
	if len(s.FormBody) > 0 {
		body["body"] = s.FormBody
	} else if s.Body != nil && s.Body != "" {
		body["body"] = s.Body
	}
	return body
}

func summarizeMultipartForm(form *multipart.Form) (map[string]any, []UploadedFileInfo) {
	if form == nil {
		return nil, nil
	}
	formBody := map[string]any{}
	for key, values := range form.Value {
		if len(values) > 0 {
			formBody[key] = values[0]
		}
	}
	filesInfo := []UploadedFileInfo{}
	for field, files := range form.File {
		for _, file := range files {
			filesInfo = append(filesInfo, UploadedFileInfo{
				FieldName:   field,
				Filename:    file.Filename,
				ContentType: file.Header.Get("Content-Type"),
				Size:        file.Size,
			})
		}
	}
	return formBody, filesInfo
}

func summarizeResponseBody(contentType string, body *bytes.Buffer) any {
	if body == nil || body.Len() == 0 {
		return nil
	}
	raw := body.String()
	if !strings.Contains(contentType, "json") {
		return raw
	}
	var decoded any
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		return raw
	}
	return decoded
}

func headersForLog(request *http.Request) map[string]string {
	if request == nil {
		return nil
	}
	headers := make(map[string]string, len(request.Header))
	for key, values := range request.Header {
		if len(values) > 0 {
			headers[strings.ToLower(key)] = values[0]
		}
	}
	return headers
}

func parseContentLength(value string) *int64 {
	if value == "" {
		return nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil
	}
	return &parsed
}

func extractFCContext(request *http.Request) FCContext {
	header := func(key string) string {
		if request == nil {
			return ""
		}
		return request.Header.Get(key)
	}
	ctx := FCContext{
		"fc_request_id":         header("x-fc-request-id"),
		"fc_function_name":      header("x-fc-function-name"),
		"fc_function_memory":    header("x-fc-function-memory"),
		"fc_region":             header("x-fc-region"),
		"fc_account_id":         header("x-fc-account-id"),
		"fc_qualifier":          header("x-fc-qualifier"),
		"fc_version_id":         header("x-fc-version-id"),
		"fc_service_logproject": header("x-fc-service-logproject"),
		"fc_service_logstore":   header("x-fc-service-logstore"),
		"fc_control_path":       header("x-fc-control-path"),
		"fc_function_handler":   header("x-fc-function-handler"),
	}
	for key, value := range ctx {
		if value == "" {
			delete(ctx, key)
		}
	}
	return ctx
}

func buildErrorFields(c *gin.Context, err error, stack []byte) map[string]any {
	return map[string]any{
		"type":          "error",
		"error_type":    fmt.Sprintf("%T", err),
		"error_message": err.Error(),
		"stack":         string(stack),
		"path":          c.Request.URL.Path,
		"method":        c.Request.Method,
		"request_id":    c.GetString(ContextRequestID),
		"fc_request_id": c.GetString(ContextFCRequestID),
	}
}
