package core

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

const beijingTimeZone = "Asia/Shanghai"

func BaseDir() string {
	if value := os.Getenv("FC_FUNC_CODE_PATH"); value != "" {
		if abs, err := filepath.Abs(value); err == nil {
			return abs
		}
		return value
	}
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	abs, err := filepath.Abs(wd)
	if err != nil {
		return wd
	}
	return abs
}

func Now(format ...string) string {
	layout := "YYYY-MM-DD HH:mm:ss"
	if len(format) > 0 && format[0] != "" {
		layout = format[0]
	}

	loc, err := time.LoadLocation(beijingTimeZone)
	if err != nil {
		loc = time.FixedZone("CST", 8*60*60)
	}
	now := time.Now().In(loc)

	replacements := map[string]string{
		"YYYY": now.Format("2006"),
		"MM":   now.Format("01"),
		"DD":   now.Format("02"),
		"HH":   now.Format("15"),
		"mm":   now.Format("04"),
		"ss":   now.Format("05"),
	}
	for key, value := range replacements {
		layout = strings.ReplaceAll(layout, key, value)
	}
	return layout
}

func IsSensitiveEnvKey(key string) bool {
	normalized := strings.ToLower(key)
	return strings.Contains(normalized, "secret") ||
		strings.Contains(normalized, "token") ||
		strings.Contains(normalized, "password") ||
		strings.Contains(normalized, "access_key")
}

func GetFCEnv() map[string]string {
	keys := []string{
		"FC_FUNC_CODE_PATH",
		"FC_ACCOUNT_ID",
		"FC_FUNCTION_HANDLER",
		"FC_FUNCTION_MEMORY_SIZE",
		"FC_FUNCTION_NAME",
		"FC_REGION",
		"FC_CUSTOM_LISTEN_PORT",
		"FC_INSTANCE_ID",
		"FC_VER_ID",
		"FC_FUNCTION_VERSION",
		"FC_QUALIFIER",
	}

	values := make(map[string]string)
	for _, key := range keys {
		if IsSensitiveEnvKey(key) {
			continue
		}
		if value := os.Getenv(key); value != "" {
			values[key] = value
		}
	}
	return values
}
