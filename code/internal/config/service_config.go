package config

import (
	"os"
	"strconv"
	"strings"
)

const defaultMaxFileSize = 10 * 1024 * 1024

type FileUploadConfig struct {
	StoragePattern    string
	AllowedExtensions []string
	MaxFileSize       int64
}

func GetFileUploadConfig() FileUploadConfig {
	return FileUploadConfig{
		StoragePattern:    readString("FILE_UPLOAD_PATTERN", "storage/[md5].[ext]"),
		AllowedExtensions: readCSV("FILE_ALLOWED_EXTENSIONS", "jpg,jpeg,png,gif,webp"),
		MaxFileSize:       readPositiveInt64("FILE_MAX_SIZE", defaultMaxFileSize),
	}
}

func GetRequestBodyLimit() int64 {
	return GetFileUploadConfig().MaxFileSize + 1024*1024
}

func readString(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func readCSV(key, fallback string) []string {
	raw := readString(key, fallback)
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(strings.ToLower(part))
		if value != "" {
			values = append(values, value)
		}
	}
	return values
}

func readPositiveInt64(key string, fallback int64) int64 {
	value, err := strconv.ParseInt(os.Getenv(key), 10, 64)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
