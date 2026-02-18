package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, status int, data interface{}) {
	c.JSON(status, Response{
		Success: true,
		Data:    data,
	})
}

func OK(c *gin.Context, data interface{}) {
	Success(c, http.StatusOK, data)
}

func Created(c *gin.Context, data interface{}) {
	Success(c, http.StatusCreated, data)
}

func errorWithStatus(c *gin.Context, status int, message string) {
	c.JSON(status, Response{
		Success: false,
		Message: message,
	})
}

func BadRequest(c *gin.Context, message string) {
	errorWithStatus(c, http.StatusBadRequest, message)
}

func Unauthorized(c *gin.Context, message string) {
	errorWithStatus(c, http.StatusUnauthorized, message)
}

func Forbidden(c *gin.Context, message string) {
	errorWithStatus(c, http.StatusForbidden, message)
}

func NotFound(c *gin.Context, message string) {
	errorWithStatus(c, http.StatusNotFound, message)
}

func InternalError(c *gin.Context, message string) {
	errorWithStatus(c, http.StatusInternalServerError, message)
}
