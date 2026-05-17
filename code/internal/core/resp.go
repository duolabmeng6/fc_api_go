package core

import (
	"mime/multipart"
	"reflect"
	"time"

	"github.com/gin-gonic/gin"
)

type JSONOptions struct {
	Code   int
	Status int
	Msg    string
}

func JSON(c *gin.Context, data any, opts JSONOptions) {
	code := opts.Code
	if code == 0 {
		code = 200
	}
	status := opts.Status
	if status == 0 {
		status = code
	}
	msg := opts.Msg
	if msg == "" {
		msg = "success"
	}

	payload := gin.H{
		"code": code,
		"data": normalizeResponseData(data),
		"msg":  msg,
	}

	if value, ok := c.Get(ContextFCRequestID); ok && value != "" {
		payload["fc_request_id"] = value
	}
	if value, ok := c.Get(ContextRequestID); ok && value != "" {
		payload["request_id"] = value
	}
	if value, ok := c.Get(ContextStartTime); ok {
		if start, ok := value.(time.Time); ok {
			payload["duration_ms"] = roundDurationMS(time.Since(start))
		}
	}

	c.JSON(status, payload)
}

func normalizeResponseData(value any) any {
	if value == nil {
		return gin.H{}
	}
	switch typed := value.(type) {
	case *multipart.FileHeader:
		if typed == nil {
			return nil
		}
		return FileSummary(typed)
	case multipart.FileHeader:
		return FileSummary(&typed)
	case time.Time:
		return typed.Format(time.RFC3339)
	case map[string]any:
		result := make(map[string]any, len(typed))
		for key, item := range typed {
			result[key] = normalizeResponseData(item)
		}
		return result
	case gin.H:
		result := make(gin.H, len(typed))
		for key, item := range typed {
			result[key] = normalizeResponseData(item)
		}
		return result
	case []any:
		result := make([]any, 0, len(typed))
		for _, item := range typed {
			result = append(result, normalizeResponseData(item))
		}
		return result
	}

	rv := reflect.ValueOf(value)
	if rv.IsValid() && (rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array) {
		result := make([]any, 0, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			result = append(result, normalizeResponseData(rv.Index(i).Interface()))
		}
		return result
	}
	return value
}

func roundDurationMS(duration time.Duration) float64 {
	return float64(duration.Microseconds()/10) / 100
}
