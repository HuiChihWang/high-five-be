package main

import (
	"high-five-be/cmd/api/di"
	"high-five-be/foundation/config"
	"high-five-be/foundation/logger"
	"log"
)

// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter "Bearer {token}"
func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	logger.Init()
	defer logger.Sync()

	// Create DI container
	container, err := di.NewContainer(cfg)
	if err != nil {
		log.Fatalf("Failed to create DI container: %v", err)
	}

	// Start server
	port := container.Config.Port
	logger.Get().Infof("Server starting on port %s", port)
	if err := container.Router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
