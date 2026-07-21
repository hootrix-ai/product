package httpv1

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIError §9.1 统一错误体：`{ "error": { "code", "message", "details" } }`。
type APIError struct {
	Code       string
	HTTPStatus int
	MessageEN  string
	MessageZH  string
	Details    map[string]interface{}
}

func (e *APIError) Error() string {
	return e.Code
}

// WriteError 写入稳定 `error.code` 与按 Locale 选择的人类可读 `message`。
func WriteError(c *gin.Context, err *APIError) {
	if err.Details == nil {
		err.Details = map[string]interface{}{}
	}
	msg := err.MessageEN
	if Locale(c) == "zh-CN" && err.MessageZH != "" {
		msg = err.MessageZH
	}
	c.JSON(err.HTTPStatus, gin.H{
		"error": gin.H{
			"code":    err.Code,
			"message": msg,
			"details": err.Details,
		},
	})
}

// WriteJSON 成功响应（无 envelope 强制；与设计 OpenAPI 展开后再统一亦可）。
func WriteJSON(c *gin.Context, status int, body interface{}) {
	c.JSON(status, body)
}

// ErrInvalidJSONBody 当 body 为空或非 JSON 时由 handler 使用。
func ErrInvalidJSONBody() *APIError {
	return &APIError{
		Code:       "invalid_request",
		HTTPStatus: http.StatusBadRequest,
		MessageEN:  "Request body must be valid JSON.",
		MessageZH:  "请求体必须为合法 JSON。",
	}
}
