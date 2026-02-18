package handler

import "github.com/gin-gonic/gin"

func RegisterGoogleRoutes(rg *gin.RouterGroup, h *GoogleHandler) {
	rg.GET("/connect", h.Connect)
	rg.GET("/accounts", h.ListAccounts)
	rg.DELETE("/accounts/:id", h.DeleteAccount)
}

func RegisterProfileRoutes(rg *gin.RouterGroup, h *ProfileHandler) {
	rg.GET("", h.GetProfile)
	rg.PUT("", h.UpdateProfile)
}

func RegisterStoreRoutes(rg *gin.RouterGroup, h *StoreHandler) {
	rg.GET("", h.ListStores)
	rg.POST("", h.AddStore)
	rg.DELETE("/:id", h.DeleteStore)
	rg.GET("/discover", h.DiscoverStores)
}
