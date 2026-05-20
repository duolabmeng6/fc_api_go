package core

const (
	ContextRequestID   = "request_id"
	ContextFCRequestID = "fc_request_id"
	ContextFCContext   = "fc_context"
	ContextStartTime   = "start_time"
	ContextRawBody     = "raw_body"
	ContextFormBody    = "form_body"
	ContextFilesInfo   = "files_info"
	ContextParamsCache = "params_cache"
	ContextLogResponse = "log_response"
)

type FCContext map[string]any

type UploadedFileInfo struct {
	FieldName   string `json:"field_name"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}
