package response

import (
	"iam-auth/internal/errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type BaseResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
	Code    string `json:"code,omitempty"`
	TraceID string `json:"traceId,omitempty"`
}

func Success(c *gin.Context, statusCode int, msg string, data any) {
	c.JSON(statusCode, BaseResponse{
		Success: true,
		Message: msg,
		Data:    data,
		TraceID: c.GetString("trace_id"),
	})
}

func Error(c *gin.Context, err error) {
	traceID := c.GetString("trace_id")
	log.Printf("[ERROR] Request %s failed: %v", traceID, err)

	if appErr, ok := errors.IsAppError(err); ok {
		c.JSON(appErr.StatusCode, BaseResponse{
			Success: false,
			Message: appErr.Message,
			Code:    appErr.Code,
			TraceID: traceID,
		})
		return
	}

	c.JSON(http.StatusInternalServerError, BaseResponse{
		Success: false,
		Message: "An unexpected error occurred",
		Code:    "INTERNAL_ERROR",
		TraceID: traceID,
	})
}
