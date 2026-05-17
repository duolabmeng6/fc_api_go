package core

import (
	"fmt"
	"mime/multipart"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Rule func(value any, field string) RuleResult

type RuleResult struct {
	Message string
	Skip    bool
}

type ValidationResult struct {
	OK     bool
	Errors ValidationErrors
}

type FileOptions struct {
	MaxSize     int64
	AllowedExts []string
	Message     string
}

func Check(data map[string]any, rules map[string][]Rule) ValidationResult {
	errors := ValidationErrors{}
	for field, checks := range rules {
		value := data[field]
		fieldErrors := []string{}
		for _, check := range checks {
			result := check(value, field)
			if result.Skip {
				break
			}
			if result.Message != "" {
				fieldErrors = append(fieldErrors, result.Message)
			}
		}
		if len(fieldErrors) > 0 {
			errors[field] = fieldErrors
		}
	}
	return ValidationResult{OK: len(errors) == 0, Errors: errors}
}

func Required(message string) Rule {
	return func(value any, field string) RuleResult {
		if emptyToNil(value) == nil {
			return ruleMessage(message, fmt.Sprintf("%s不能为空", field))
		}
		return RuleResult{}
	}
}

func Optional() Rule {
	return func(value any, field string) RuleResult {
		if emptyToNil(value) == nil {
			return RuleResult{Skip: true}
		}
		return RuleResult{}
	}
}

func Length(min, max int, message string) Rule {
	return func(value any, field string) RuleResult {
		if emptyToNil(value) == nil {
			if min > 0 {
				return ruleMessage(message, fmt.Sprintf("%s长度不能少于%d个字符", field, min))
			}
			return RuleResult{}
		}
		text, ok := value.(string)
		if !ok {
			return ruleMessage(message, fmt.Sprintf("%s必须是字符串类型", field))
		}
		length := utf8.RuneCountInString(text)
		if min > 0 && length < min {
			return ruleMessage(message, fmt.Sprintf("%s长度不能少于%d个字符", field, min))
		}
		if max > 0 && length > max {
			return ruleMessage(message, fmt.Sprintf("%s长度不能超过%d个字符", field, max))
		}
		return RuleResult{}
	}
}

func IntType(message string) Rule {
	return func(value any, field string) RuleResult {
		if emptyToNil(value) == nil {
			return RuleResult{}
		}
		if !isIntegerValue(value) {
			return ruleMessage(message, fmt.Sprintf("%s必须是整数", field))
		}
		return RuleResult{}
	}
}

func StrType(message string) Rule {
	return func(value any, field string) RuleResult {
		if emptyToNil(value) == nil {
			return RuleResult{}
		}
		if _, ok := value.(string); !ok {
			return ruleMessage(message, fmt.Sprintf("%s必须是字符串", field))
		}
		return RuleResult{}
	}
}

func Range(min, max *float64, message string) Rule {
	return func(value any, field string) RuleResult {
		if emptyToNil(value) == nil {
			return RuleResult{}
		}
		num, ok := toFloat64(value)
		if !ok {
			return ruleMessage(message, fmt.Sprintf("%s必须是数字", field))
		}
		if min != nil && num < *min {
			return ruleMessage(message, fmt.Sprintf("%s不能小于%g", field, *min))
		}
		if max != nil && num > *max {
			return ruleMessage(message, fmt.Sprintf("%s不能大于%g", field, *max))
		}
		return RuleResult{}
	}
}

func InList(values []any, message string) Rule {
	return func(value any, field string) RuleResult {
		if emptyToNil(value) == nil {
			return RuleResult{}
		}
		for _, item := range values {
			if reflect.DeepEqual(item, value) {
				return RuleResult{}
			}
		}
		return ruleMessage(message, fmt.Sprintf("%s必须是以下值之一", field))
	}
}

func File(options FileOptions) Rule {
	return func(value any, field string) RuleResult {
		if emptyToNil(value) == nil {
			return RuleResult{}
		}
		file, ok := value.(*multipart.FileHeader)
		if !ok || file == nil || file.Filename == "" {
			return ruleMessage(options.Message, fmt.Sprintf("%s必须是有效文件", field))
		}
		if err := ValidateFile(file, FileValidateOptions{
			MaxSize:     options.MaxSize,
			AllowedExts: options.AllowedExts,
		}); err != nil {
			return ruleMessage(options.Message, err.Error())
		}
		return RuleResult{}
	}
}

func Files(options FileOptions) Rule {
	return func(value any, field string) RuleResult {
		if emptyToNil(value) == nil {
			return RuleResult{}
		}
		files := normalizeFileHeaders(value)
		if len(files) == 0 {
			return ruleMessage(options.Message, fmt.Sprintf("%s必须是文件列表", field))
		}
		fileRule := File(options)
		for _, file := range files {
			result := fileRule(file, field)
			if result.Message != "" || result.Skip {
				return result
			}
		}
		return RuleResult{}
	}
}

func ruleMessage(message, fallback string) RuleResult {
	if message != "" {
		return RuleResult{Message: message}
	}
	return RuleResult{Message: fallback}
}

func emptyToNil(value any) any {
	if value == nil {
		return nil
	}
	if text, ok := value.(string); ok && text == "" {
		return nil
	}
	return value
}

func isIntegerValue(value any) bool {
	switch typed := value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return true
	case float32:
		return typed == float32(int64(typed))
	case float64:
		return typed == float64(int64(typed))
	case string:
		_, err := strconv.ParseInt(strings.TrimSpace(typed), 10, 64)
		return err == nil
	default:
		return false
	}
}

func toFloat64(value any) (float64, bool) {
	switch typed := value.(type) {
	case int:
		return float64(typed), true
	case int8:
		return float64(typed), true
	case int16:
		return float64(typed), true
	case int32:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case uint:
		return float64(typed), true
	case uint8:
		return float64(typed), true
	case uint16:
		return float64(typed), true
	case uint32:
		return float64(typed), true
	case uint64:
		return float64(typed), true
	case float32:
		return float64(typed), true
	case float64:
		return typed, true
	case string:
		num, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		return num, err == nil
	default:
		return 0, false
	}
}

func normalizeFileHeaders(value any) []*multipart.FileHeader {
	switch typed := value.(type) {
	case []*multipart.FileHeader:
		return typed
	case []multipart.FileHeader:
		files := make([]*multipart.FileHeader, 0, len(typed))
		for i := range typed {
			files = append(files, &typed[i])
		}
		return files
	case []any:
		files := make([]*multipart.FileHeader, 0, len(typed))
		for _, item := range typed {
			if file, ok := item.(*multipart.FileHeader); ok && file != nil {
				files = append(files, file)
			}
		}
		return files
	}
	return nil
}
