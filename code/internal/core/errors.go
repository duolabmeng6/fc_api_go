package core

type ValidationErrors map[string][]string

type AppError struct {
	Msg        string
	Code       int
	StatusCode int
	Data       any
	LogMessage string
}

func (e *AppError) Error() string {
	return e.Msg
}

func NewAppError(msg string, code, statusCode int, data any, logMessage string) *AppError {
	if logMessage == "" {
		logMessage = msg
	}
	return &AppError{
		Msg:        msg,
		Code:       code,
		StatusCode: statusCode,
		Data:       data,
		LogMessage: logMessage,
	}
}

func NewValidationError(errors ValidationErrors) *AppError {
	return NewAppError("参数验证失败", 400, 400, map[string]any{
		"errors": normalizeValidationErrors(errors),
	}, "")
}

func NewValidationMessage(field, message string) *AppError {
	return NewValidationError(ValidationErrors{field: {message}})
}

func NewServiceError(msg string) *AppError {
	if msg == "" {
		msg = "服务处理失败"
	}
	return NewAppError(msg, 500, 500, nil, msg)
}

func normalizeValidationErrors(errors ValidationErrors) ValidationErrors {
	normalized := make(ValidationErrors, len(errors))
	for field, messages := range errors {
		if len(messages) == 0 {
			continue
		}
		normalized[field] = messages
	}
	return normalized
}
