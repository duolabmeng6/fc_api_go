package controllers

import (
	"mime/multipart"

	"fc_api_go/internal/config"
	"fc_api_go/internal/core"
	"fc_api_go/internal/services"

	"github.com/gin-gonic/gin"
)

func RegisterFileController(engine *gin.Engine) {
	engine.POST("/upload", func(c *gin.Context) {
		params := core.GetParamAll(c)
		uploadConfig := config.GetFileUploadConfig()
		result := core.Check(params, map[string][]core.Rule{
			"file": {
				core.Optional(),
				core.File(core.FileOptions{
					MaxSize:     uploadConfig.MaxFileSize,
					AllowedExts: uploadConfig.AllowedExtensions,
				}),
			},
			"files": {
				core.Optional(),
				core.Files(core.FileOptions{
					MaxSize:     uploadConfig.MaxFileSize,
					AllowedExts: uploadConfig.AllowedExtensions,
				}),
			},
		})
		if !result.OK {
			_ = c.Error(core.NewValidationError(normalizeUploadErrors(params, result.Errors)))
			c.Abort()
			return
		}

		files := normalizeUploadFiles(params)
		if len(files) == 0 {
			_ = c.Error(core.NewValidationMessage("files", "请选择要上传的文件"))
			c.Abort()
			return
		}

		savedFiles, err := services.NewFileService(uploadConfig).SaveUploads(files)
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}

		core.JSON(c, gin.H{
			"count": len(savedFiles),
			"files": savedFiles,
		}, core.JSONOptions{})
	})
}

func normalizeUploadFiles(params map[string]any) []*multipart.FileHeader {
	if files, ok := params["files"].([]*multipart.FileHeader); ok && len(files) > 0 {
		return files
	}
	if file, ok := params["file"].(*multipart.FileHeader); ok && file != nil {
		return []*multipart.FileHeader{file}
	}
	return nil
}

func normalizeUploadErrors(params map[string]any, errors core.ValidationErrors) core.ValidationErrors {
	normalized := core.ValidationErrors{}
	for key, value := range errors {
		normalized[key] = value
	}

	if messages, ok := normalized["file"]; ok {
		if file, ok := params["file"].(*multipart.FileHeader); ok && file != nil && file.Filename != "" {
			normalized[file.Filename] = messages
			delete(normalized, "file")
		}
	}
	if messages, ok := normalized["files"]; ok {
		if files, ok := params["files"].([]*multipart.FileHeader); ok && len(files) > 0 && files[0].Filename != "" {
			normalized[files[0].Filename] = messages
			delete(normalized, "files")
		}
	}
	return normalized
}
