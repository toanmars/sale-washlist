package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"

	"github.com/yourusername/salebuddy/internal/auth"
	"github.com/yourusername/salebuddy/internal/config"
	"github.com/yourusername/salebuddy/internal/database"
	"github.com/yourusername/salebuddy/internal/http/handlers"
	"github.com/yourusername/salebuddy/internal/http/middleware"
	"github.com/yourusername/salebuddy/internal/jobs"
	"github.com/yourusername/salebuddy/internal/provider"
	"github.com/yourusername/salebuddy/internal/queue"
	"github.com/yourusername/salebuddy/internal/repository"
	"github.com/yourusername/salebuddy/internal/service"
)

// @title SaleBuddy API
// @version 1.0
// @description Shopee deal watcher API for tracking product prices and getting alerts on price drops
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@salebuddy.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		panic(fmt.Sprintf("failed to initialize logger: %v", err))
	}
	defer logger.Sync()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("Failed to load configuration", zap.Error(err))
	}

	// Set Gin mode
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize database
	db, err := database.New(cfg.Database.URL)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Initialize Redis
	redisOpt, err := redis.ParseURL(cfg.Redis.URL)
	if err != nil {
		logger.Fatal("Failed to parse Redis URL", zap.Error(err))
	}
	redisClient := redis.NewClient(redisOpt)
	defer redisClient.Close()

	// Test Redis connection
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db.DB)
	watchlistRepo := repository.NewWatchlistRepository(db.DB)
	alertRepo := repository.NewAlertRepository(db.DB)

	// Initialize JWT manager
	jwtManager := auth.NewJWTManager(cfg.JWT.Secret)

	// Initialize services
	authService := service.NewAuthService(userRepo, jwtManager)
	watchlistService := service.NewWatchlistService(watchlistRepo)
	alertService := service.NewAlertService(alertRepo)

	// Initialize price provider (using mock for MVP)
	priceProvider := provider.NewMockShopeeProvider()

	// Initialize queue and jobs
	jobQueue := queue.NewQueue(redisClient, cfg.Worker.QueueName)
	priceCheckJob := jobs.NewPriceCheckJob(
		watchlistRepo,
		alertRepo,
		priceProvider,
		jobQueue,
		logger,
		cfg.Tracking.PriceDropPercent,
	)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, logger)
	watchlistHandler := handlers.NewWatchlistHandler(watchlistService, logger)
	alertHandler := handlers.NewAlertHandler(alertService, logger)
	jobHandler := handlers.NewJobHandler(priceCheckJob, logger)
	healthHandler := handlers.NewHealthHandler(db.DB, redisClient)

	// Setup router
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.Logger(logger))

	// Health endpoints
	router.GET("/healthz", healthHandler.Healthz)
	router.GET("/readyz", healthHandler.Readyz)
	router.GET("/metrics", healthHandler.Metrics())

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API routes
	api := router.Group("/")
	{
		// Auth routes (public)
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
		}

		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(jwtManager))
		{
			// Watchlist routes
			protected.POST("/watchlist", watchlistHandler.AddItem)
			protected.GET("/watchlist", watchlistHandler.GetWatchlist)
			protected.DELETE("/watchlist/:id", watchlistHandler.DeleteItem)

			// Alert routes
			protected.GET("/alerts", alertHandler.GetAlerts)

			// Job routes
			protected.POST("/jobs/run-price-check", jobHandler.RunPriceCheck)
		}
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Starting API server", zap.String("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited")
}
