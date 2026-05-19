package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/xinchao/server-go/internal/auth"
	"github.com/xinchao/server-go/internal/config"
	"github.com/xinchao/server-go/internal/middleware"
	"github.com/xinchao/server-go/internal/user"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := gorm.Open(gormpostgres.Open(cfg.Database.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	_ = rdb

	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()
	r.Use(middleware.CORS())

	// Repositories
	userRepo := user.NewRepository(db)

	// Services
	authService := auth.NewService(userRepo, cfg.JWT.Secret, cfg.Google.ClientID)

	// Handlers
	authHandler := auth.NewHandler(authService, cfg.Google.ClientID)
	userHandler := user.NewHandler(userRepo)

	// Public routes
	authGroup := r.Group("/api/auth")
	{
		authGroup.POST("/login", authHandler.LoginByEmail)
		authGroup.POST("/google", authHandler.LoginByGoogle)
	}

	// Protected routes
	api := r.Group("/api")
	api.Use(middleware.Auth(cfg.JWT.Secret))
	{
		api.GET("/user/profile", userHandler.GetProfile)
		api.PUT("/user/profile", userHandler.UpdateProfile)
	}

	// Rate limited auth routes
	authLimiter := middleware.NewRateLimiter(10, time.Minute)
	r.Use(authLimiter.Middleware())

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("start server: %v", err)
	}
}