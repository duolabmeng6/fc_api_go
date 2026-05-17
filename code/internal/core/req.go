package core

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	unsafeFilenameChars  = regexp.MustCompile(`[^0-9A-Za-z\p{Han}._-]+`)
	unsafeExtensionChars = regexp.MustCompile(`[^0-9A-Za-z]+`)
)

type FileValidateOptions struct {
	MaxSize     int64
	AllowedExts []string
}

type SaveFileResult struct {
	Success bool   `json:"success"`
	Path    string `json:"path"`
	AbsPath string `json:"abs_path"`
	Size    int64  `json:"size"`
	Ext     string `json:"ext"`
	MD5     string `json:"md5"`
	Error   any    `json:"error"`
}

func GetClientIP(c *gin.Context) string {
	if forwarded := c.GetHeader("x-forwarded-for"); forwarded != "" {
		return strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}
	if realIP := c.GetHeader("x-real-ip"); realIP != "" {
		return realIP
	}
	if c.Request == nil || c.Request.RemoteAddr == "" {
		return ""
	}
	host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		return c.Request.RemoteAddr
	}
	return host
}

func GetParam(c *gin.Context, name string, defaultValue any) any {
	params := GetParamAll(c)
	if value, ok := params[name]; ok {
		return value
	}
	return defaultValue
}

func GetParamAll(c *gin.Context) map[string]any {
	if cached, ok := c.Get(ContextParamsCache); ok {
		if params, ok := cached.(map[string]any); ok {
			return params
		}
	}

	params := map[string]any{}
	mergeDefaults(params, getJSONBody(c))
	mergeDefaults(params, getPathParams(c))
	mergeDefaults(params, getQueryParams(c.Request))
	mergeDefaults(params, getFormFields(c.Request))
	mergeDefaults(params, getCookies(c.Request))
	mergeDefaults(params, getHeaders(c.Request))
	mergeDefaults(params, getFilesByField(c.Request))

	c.Set(ContextParamsCache, params)
	return params
}

func GetFile(c *gin.Context, name string) (*multipart.FileHeader, bool) {
	files := GetFiles(c, name)
	if len(files) == 0 {
		return nil, false
	}
	return files[0], true
}

func GetFiles(c *gin.Context, name string) []*multipart.FileHeader {
	ensureMultipartForm(c.Request)
	if c.Request == nil || c.Request.MultipartForm == nil {
		return nil
	}
	return c.Request.MultipartForm.File[name]
}

func ValidateFile(file *multipart.FileHeader, opts FileValidateOptions) error {
	if file == nil || file.Filename == "" {
		return errors.New("file必须是有效文件")
	}
	if opts.MaxSize > 0 && file.Size > opts.MaxSize {
		return fmt.Errorf("文件大小超过限制 (%d bytes)", opts.MaxSize)
	}
	if len(opts.AllowedExts) > 0 {
		ext := SanitizeExtension(file.Filename)
		allowed := map[string]struct{}{}
		for _, item := range opts.AllowedExts {
			allowed[strings.ToLower(strings.TrimSpace(item))] = struct{}{}
		}
		if _, ok := allowed[ext]; !ok {
			return fmt.Errorf("不支持的文件类型，允许: %s", strings.Join(opts.AllowedExts, ","))
		}
	}
	return nil
}

func SaveFile(file *multipart.FileHeader, pattern string, index int) (SaveFileResult, error) {
	result := SaveFileResult{Success: false, Ext: SanitizeExtension(file.Filename), Error: nil}
	src, err := file.Open()
	if err != nil {
		return failedSaveResult(result, err)
	}
	defer src.Close()

	content, err := io.ReadAll(src)
	if err != nil {
		return failedSaveResult(result, err)
	}

	hash := md5.Sum(content)
	md5Value := hex.EncodeToString(hash[:])
	safeName := SanitizeFilenameStem(file.Filename)
	pathValue := strings.NewReplacer(
		"[time]", timestampForFile(),
		"[md5]", md5Value,
		"[ext]", result.Ext,
		"[name]", safeName,
		"[index]", fmt.Sprintf("%d", index),
	).Replace(pattern)

	absPath, err := ResolveStoragePath(pathValue)
	if err != nil {
		return failedSaveResult(result, err)
	}

	if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		return failedSaveResult(result, err)
	}
	if err := os.WriteFile(absPath, content, 0o644); err != nil {
		return failedSaveResult(result, err)
	}

	relPath, err := filepath.Rel(BaseDir(), absPath)
	if err != nil {
		relPath = absPath
	}

	result.Success = true
	result.Path = filepath.ToSlash(relPath)
	result.AbsPath = absPath
	result.Size = int64(len(content))
	result.MD5 = md5Value
	return result, nil
}

func SaveFiles(files []*multipart.FileHeader, pattern string) ([]SaveFileResult, error) {
	results := make([]SaveFileResult, 0, len(files))
	for index, file := range files {
		result, err := SaveFile(file, pattern, index)
		results = append(results, result)
		if err != nil {
			return results, err
		}
	}
	return results, nil
}

func FileSummary(file *multipart.FileHeader) map[string]any {
	if file == nil {
		return nil
	}
	contentType := file.Header.Get("Content-Type")
	return map[string]any{
		"filename":     file.Filename,
		"content_type": contentType,
		"size":         file.Size,
	}
}

func SanitizeFilenameStem(filename string) string {
	rawName := filepath.Base(strings.ReplaceAll(filename, "\\", "/"))
	if dot := strings.LastIndex(rawName, "."); dot >= 0 {
		rawName = rawName[:dot]
	}
	rawName = strings.TrimSpace(rawName)
	safeName := unsafeFilenameChars.ReplaceAllString(rawName, "_")
	for strings.Contains(safeName, "__") {
		safeName = strings.ReplaceAll(safeName, "__", "_")
	}
	safeName = strings.Trim(safeName, "._- \t\r\n")
	if safeName == "" {
		return "file"
	}
	return safeName
}

func SanitizeExtension(filename string) string {
	rawName := filepath.Base(strings.ReplaceAll(filename, "\\", "/"))
	dot := strings.LastIndex(rawName, ".")
	if dot < 0 {
		return ""
	}
	rawExt := strings.ToLower(rawName[dot+1:])
	return unsafeExtensionChars.ReplaceAllString(rawExt, "")
}

func ResolveStoragePath(pathValue string) (string, error) {
	storageRoot := filepath.Join(BaseDir(), "storage")
	normalized := strings.ReplaceAll(pathValue, "\\", "/")
	rawParts := strings.Split(normalized, "/")
	parts := make([]string, 0, len(rawParts))
	for _, part := range rawParts {
		if part == "" || part == "." || part == ".." {
			continue
		}
		parts = append(parts, part)
	}
	if len(parts) > 0 && parts[0] == "storage" {
		parts = parts[1:]
	}
	if len(parts) == 0 {
		parts = append(parts, "file")
	}

	absPath := filepath.Join(append([]string{storageRoot}, parts...)...)
	rel, err := filepath.Rel(storageRoot, absPath)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", errors.New("上传路径必须位于 storage 目录内")
	}
	return absPath, nil
}

func failedSaveResult(result SaveFileResult, err error) (SaveFileResult, error) {
	result.Error = fmt.Sprintf("保存文件失败: %s", err.Error())
	return result, err
}

func getJSONBody(c *gin.Context) map[string]any {
	contentType := c.GetHeader("content-type")
	if !strings.Contains(contentType, "application/json") {
		return nil
	}
	var body []byte
	if value, ok := c.Get(ContextRawBody); ok {
		if raw, ok := value.([]byte); ok {
			body = raw
		}
	}
	if len(body) == 0 && c.Request != nil && c.Request.Body != nil {
		raw, err := io.ReadAll(c.Request.Body)
		if err == nil {
			body = raw
			c.Request.Body = io.NopCloser(strings.NewReader(string(raw)))
		}
	}
	if len(body) == 0 {
		return nil
	}
	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		return nil
	}
	return data
}

func getPathParams(c *gin.Context) map[string]any {
	if len(c.Params) == 0 {
		return nil
	}
	params := make(map[string]any, len(c.Params))
	for _, param := range c.Params {
		params[param.Key] = param.Value
	}
	return params
}

func getQueryParams(request *http.Request) map[string]any {
	if request == nil || request.URL == nil {
		return nil
	}
	values := request.URL.Query()
	params := make(map[string]any, len(values))
	for key, value := range values {
		if len(value) > 0 {
			params[key] = value[0]
		}
	}
	return params
}

func getFormFields(request *http.Request) map[string]any {
	if request == nil {
		return nil
	}
	ensureMultipartForm(request)
	fields := map[string]any{}
	if request.MultipartForm != nil {
		for key, values := range request.MultipartForm.Value {
			if len(values) > 0 {
				fields[key] = values[0]
			}
		}
	}
	if strings.Contains(request.Header.Get("content-type"), "application/x-www-form-urlencoded") {
		_ = request.ParseForm()
		for key, values := range request.PostForm {
			if len(values) > 0 {
				fields[key] = values[0]
			}
		}
	}
	if len(fields) == 0 {
		return nil
	}
	return fields
}

func getCookies(request *http.Request) map[string]any {
	if request == nil {
		return nil
	}
	cookies := request.Cookies()
	if len(cookies) == 0 {
		return nil
	}
	values := make(map[string]any, len(cookies))
	for _, cookie := range cookies {
		values[cookie.Name] = cookie.Value
	}
	return values
}

func getHeaders(request *http.Request) map[string]any {
	if request == nil {
		return nil
	}
	headers := make(map[string]any, len(request.Header))
	for key, values := range request.Header {
		if len(values) > 0 {
			headers[strings.ToLower(key)] = values[0]
		}
	}
	return headers
}

func getFilesByField(request *http.Request) map[string]any {
	if request == nil {
		return nil
	}
	ensureMultipartForm(request)
	if request.MultipartForm == nil || len(request.MultipartForm.File) == 0 {
		return nil
	}
	result := map[string]any{}
	for field, files := range request.MultipartForm.File {
		cleaned := make([]*multipart.FileHeader, 0, len(files))
		for _, file := range files {
			if file != nil && file.Filename != "" {
				cleaned = append(cleaned, file)
			}
		}
		if len(cleaned) == 0 {
			continue
		}
		if field == "files" || len(cleaned) > 1 {
			result[field] = cleaned
		}
		if field != "files" && len(cleaned) == 1 {
			result[field] = cleaned[0]
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func ensureMultipartForm(request *http.Request) {
	if request == nil || request.MultipartForm != nil {
		return
	}
	if !strings.Contains(request.Header.Get("content-type"), "multipart/form-data") {
		return
	}
	_ = request.ParseMultipartForm(32 << 20)
}

func mergeDefaults(target map[string]any, source map[string]any) {
	for key, value := range source {
		if _, exists := target[key]; !exists {
			target[key] = value
		}
	}
}

func timestampForFile() string {
	loc, err := time.LoadLocation(beijingTimeZone)
	if err != nil {
		loc = time.FixedZone("CST", 8*60*60)
	}
	return time.Now().In(loc).Format("20060102_150405")
}

func ParseURLEncoded(raw string) map[string]any {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return nil
	}
	result := make(map[string]any, len(values))
	for key, items := range values {
		if len(items) > 0 {
			result[key] = items[0]
		}
	}
	return result
}
