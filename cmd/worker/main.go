package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"

	"github.com/yourusername/salebuddy/internal/config"
	"github.com/yourusername/salebuddy/internal/database"
	"github.com/yourusername/salebuddy/internal/jobs"
	"github.com/yourusername/salebuddy/internal/notification"
	"github.com/yourusername/salebuddy/internal/provider"
	"github.com/yourusername/salebuddy/internal/queue"
	"github.com/yourusername/salebuddy/internal/repository"
)

func main() {
	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		panic(fmt.Sprintf("failed to initialize logger: %v", err))
	}
	defer logger.Sync()

	logger.Info("Starting SaleBuddy worker")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("Failed to load configuration", zap.Error(err))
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
	watchlistRepo := repository.NewWatchlistRepository(db.DB)
	alertRepo := repository.NewAlertRepository(db.DB)

	// Initialize price provider (using mock for MVP)
	priceProvider := provider.NewMockShopeeProvider()

	// Initialize queue
	jobQueue := queue.NewQueue(redisClient, cfg.Worker.QueueName)

	// Initialize price check job
	priceCheckJob := jobs.NewPriceCheckJob(
		watchlistRepo,
		alertRepo,
		priceProvider,
		jobQueue,
		logger,
		cfg.Tracking.PriceDropPercent,
	)

	// Initialize Discord notifier
	discordNotifier := notification.NewDiscordNotifier(cfg.Discord.WebhookURL, logger)

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start worker pool
	go func() {
		logger.Info("Starting worker pool", zap.Int("concurrency", cfg.Worker.Concurrency))
		priceCheckJob.StartWorkers(ctx, cfg.Worker.Concurrency)
	}()

	// Start cron scheduler for periodic price checks
	c := cron.New()
	_, err = c.AddFunc(fmt.Sprintf("@every %s", cfg.Tracking.CheckInterval), func() {
		logger.Info("Running scheduled price check")
		if err := priceCheckJob.Run(); err != nil {
			logger.Error("Failed to run scheduled price check", zap.Error(err))
		}
	})
	if err != nil {
		logger.Fatal("Failed to add cron job", zap.Error(err))
	}
	c.Start()
	defer c.Stop()

	// Start notification worker
	go func() {
		logger.Info("Starting notification worker")
		for {
			select {
			case <-ctx.Done():
				return
			default:
				// Get unnotified alerts
				alerts, err := alertRepo.GetUnnotified(context.Background())
				if err != nil {
					logger.Error("Failed to get unnotified alerts", zap.Error(err))
					continue
				}

				// Send notifications
				for _, alert := range alerts {
					if err := discordNotifier.SendPriceDropAlert(context.Background(), alert); err != nil {
						logger.Error("Failed to send notification",
							zap.Int("alert_id", alert.ID),
							zap.Error(err),
						)
					} else {
						// Mark as notified
						if err := alertRepo.MarkAsNotified(context.Background(), alert.ID); err != nil {
							logger.Error("Failed to mark alert as notified",
								zap.Int("alert_id", alert.ID),
								zap.Error(err),
							)
						}
					}
				}

				// Sleep for a bit before checking again
				select {
				case <-ctx.Done():
					return
				case <-time.After(30 * time.Second):
				}
			}
		}
	}()

	logger.Info("Worker is running. Press Ctrl+C to stop.")

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down worker...")
	cancel()

	logger.Info("Worker exited")
}
