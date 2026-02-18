package di

import (
	"high-five-be/foundation/config"
	"high-five-be/foundation/database"
	google2 "high-five-be/foundation/google"
	"high-five-be/foundation/http/middleware"
	"high-five-be/internal/auth/domain/service"
	auth_handler "high-five-be/internal/auth/handler"
	auth_middleware "high-five-be/internal/auth/handler/middleware"
	auth_usecase "high-five-be/internal/auth/usecase"
	merchant_handler "high-five-be/internal/merchant/handler"
	merchant_repo "high-five-be/internal/merchant/repository"
	"high-five-be/internal/merchant/repository/orm"
	merchant_usecase "high-five-be/internal/merchant/usecase"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

type Container struct {
	Config *config.Config
	DB     *gorm.DB
	Router *gin.Engine
}

func NewContainer(cfg *config.Config) (*Container, error) {
	db, err := database.New(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := database.AutoMigrate(db,
		&orm.Merchant{},
		&orm.GoogleConnection{},
		&orm.Store{},
	); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	passwordHasher := service.NewBcryptHasher()
	tokenGenerator := service.NewJWTGenerator(cfg.JWTSecret, cfg.JWTExpiryHours)
	aesCipher, err := service.NewAESCipher(cfg.AESKey)
	if err != nil {
		log.Fatalf("Failed to init AES cipher: %v", err)
	}

	oauthClient := google2.NewOAuthClient(
		cfg.GoogleClientID, cfg.GoogleSecret, cfg.GoogleRedirectURL, cfg.JWTSecret,
	)
	placesClient := google2.NewPlacesClient()

	merchantRepo := merchant_repo.NewMerchantRepoImpl(db)
	googleConnRepo := merchant_repo.NewGoogleConnectionRepoImpl(db, aesCipher)
	storeRepo := merchant_repo.NewStoreRepoImpl(db)

	authUseCase := auth_usecase.NewAuthUseCase(merchantRepo, passwordHasher, tokenGenerator)
	googleUseCase := merchant_usecase.NewGoogleUseCase(googleConnRepo, oauthClient)
	storeUseCase := merchant_usecase.NewStoreUseCase(storeRepo, googleConnRepo, oauthClient, placesClient)
	profileUseCase := merchant_usecase.NewProfileUseCase(merchantRepo)

	authHandler := auth_handler.NewAuthHandler(authUseCase)
	googleHandler := merchant_handler.NewGoogleHandler(googleUseCase, cfg.FrontendURL)
	storeHandler := merchant_handler.NewStoreHandler(storeUseCase)
	profileHandler := merchant_handler.NewProfileHandler(profileUseCase)

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.StaticFile("/docs/swagger.yaml", "./docs/swagger.yaml")
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/docs/swagger.yaml")))

	v1 := router.Group("/api/v1")

	authGroup := v1.Group("/auth")
	auth_handler.RegisterRoutes(authGroup, authHandler)

	v1.GET("/google/callback", googleHandler.Callback)

	protected := v1.Group("")
	protected.Use(auth_middleware.AuthMiddleware(tokenGenerator))
	{
		googleGroup := protected.Group("/google")
		merchant_handler.RegisterGoogleRoutes(googleGroup, googleHandler)

		profileGroup := protected.Group("/merchant/profile")
		merchant_handler.RegisterProfileRoutes(profileGroup, profileHandler)

		storesGroup := protected.Group("/stores")
		merchant_handler.RegisterStoreRoutes(storesGroup, storeHandler)
	}

	return &Container{
		Config: cfg,
		DB:     db,
		Router: router,
	}, nil
}
