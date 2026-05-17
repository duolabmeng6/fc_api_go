package services

import (
	"mime/multipart"
	"strings"
	"time"

	"fc_api_go/internal/config"
	"fc_api_go/internal/core"
)

type FileService struct {
	Config config.FileUploadConfig
}

func NewFileService(uploadConfig config.FileUploadConfig) *FileService {
	return &FileService{Config: uploadConfig}
}

func (s *FileService) SaveUploads(files []*multipart.FileHeader) ([]core.SaveFileResult, error) {
	if len(files) == 0 {
		return nil, core.NewValidationMessage("files", "请选择要上传的文件")
	}

	logger := core.GetLogger("file")
	start := time.Now()
	fileSummaries := make([]map[string]any, 0, len(files))
	for _, file := range files {
		fileSummaries = append(fileSummaries, map[string]any{
			"filename":     file.Filename,
			"extension":    core.SanitizeExtension(file.Filename),
			"content_type": file.Header.Get("Content-Type"),
			"size":         file.Size,
		})
	}

	logger.Info("开始保存上传文件", map[string]any{
		"type":        "file_upload",
		"files_count": len(files),
		"files":       fileSummaries,
	})

	results, err := core.SaveFiles(files, s.Config.StoragePattern)
	if err != nil {
		logger.Error("上传文件保存失败", map[string]any{
			"type":        "file_upload",
			"files_count": len(files),
			"files":       fileSummaries,
			"results":     results,
			"duration_ms": coreDurationMS(time.Since(start)),
		})
		return nil, core.NewServiceError(firstSaveError(results, err))
	}

	logger.Info("上传文件保存完成", map[string]any{
		"type":        "file_upload",
		"files_count": len(files),
		"files":       fileSummaries,
		"results":     results,
		"duration_ms": coreDurationMS(time.Since(start)),
	})
	return results, nil
}

func firstSaveError(results []core.SaveFileResult, fallback error) string {
	for _, result := range results {
		if result.Error != nil {
			return strings.TrimSpace(result.Error.(string))
		}
	}
	if fallback != nil {
		return fallback.Error()
	}
	return "保存文件失败"
}

func coreDurationMS(duration time.Duration) float64 {
	return float64(duration.Microseconds()/10) / 100
}
