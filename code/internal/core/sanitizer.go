package core

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
)

const redactedValue = "[REDACTED]"

var exactSensitiveKeys = map[string]struct{}{
	"authorization":               {},
	"cookie":                      {},
	"set-cookie":                  {},
	"x-fc-access-key-id":          {},
	"x-fc-access-key-secret":      {},
	"x-fc-security-token":         {},
	"access_token":                {},
	"token":                       {},
	"password":                    {},
	"secret":                      {},
	"access_key":                  {},
	"alibaba_cloud_access_key_id": {},
}

func IsSensitiveLogKey(key string) bool {
	normalized := strings.ToLower(key)
	if _, ok := exactSensitiveKeys[normalized]; ok {
		return true
	}
	return strings.Contains(normalized, "access_token") ||
		strings.HasSuffix(normalized, "_token") ||
		strings.Contains(normalized, "password") ||
		strings.Contains(normalized, "secret") ||
		strings.Contains(normalized, "access_key")
}

func CleanLogObject(fields map[string]any) map[string]any {
	if len(fields) == 0 {
		return map[string]any{}
	}
	cleaned, ok := sanitizeValue(fields, "").(map[string]any)
	if !ok {
		return map[string]any{}
	}
	return removeEmpty(cleaned)
}

func sanitizeValue(value any, key string) any {
	if IsSensitiveLogKey(key) {
		return redactedValue
	}
	if value == nil {
		return nil
	}

	switch typed := value.(type) {
	case error:
		return map[string]any{
			"name":    reflect.TypeOf(typed).String(),
			"message": typed.Error(),
		}
	case string:
		return truncateLogString(typed)
	case []byte:
		return truncateLogString(string(typed))
	case map[string]any:
		result := make(map[string]any, len(typed))
		for childKey, childValue := range typed {
			result[childKey] = sanitizeValue(childValue, childKey)
		}
		return result
	case map[string]string:
		result := make(map[string]any, len(typed))
		for childKey, childValue := range typed {
			result[childKey] = sanitizeValue(childValue, childKey)
		}
		return result
	case []any:
		result := make([]any, 0, len(typed))
		for _, item := range typed {
			result = append(result, sanitizeValue(item, ""))
		}
		return result
	}

	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
		result := make([]any, 0, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			result = append(result, sanitizeValue(rv.Index(i).Interface(), ""))
		}
		return result
	}
	return value
}

func removeEmpty(value map[string]any) map[string]any {
	result := make(map[string]any, len(value))
	for key, item := range value {
		if isEmptyLogValue(item) {
			continue
		}
		if child, ok := item.(map[string]any); ok {
			item = removeEmpty(child)
			if isEmptyLogValue(item) {
				continue
			}
		}
		result[key] = item
	}
	return result
}

func isEmptyLogValue(value any) bool {
	if value == nil {
		return true
	}
	switch typed := value.(type) {
	case string:
		return typed == ""
	case []any:
		return len(typed) == 0
	case map[string]any:
		return len(typed) == 0
	}
	return false
}

func logBodyMaxBytes() int64 {
	limit := int64(65536)
	if raw := os.Getenv("LOG_BODY_MAX_BYTES"); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	return limit
}

func truncateLogString(value string) string {
	limit := logBodyMaxBytes()
	if int64(len(value)) <= limit {
		return value
	}
	if limit <= 0 {
		return "[truncated]"
	}
	return fmt.Sprintf("%s[truncated]", value[:limit])
}
