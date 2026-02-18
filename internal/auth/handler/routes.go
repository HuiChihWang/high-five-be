package handler

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *AuthHandler) {
	rg.POST("/register", h.Register)
	rg.POST("/login", h.Login)
}
