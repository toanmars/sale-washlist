package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/yourusername/salebuddy/internal/models"
	"github.com/yourusername/salebuddy/internal/provider"
	"github.com/yourusername/salebuddy/internal/queue"
	"github.com/yourusername/salebuddy/internal/repository"
	"go.uber.org/zap"
)

// PriceCheckJob represents a price checking job
type PriceCheckJob struct {
	watchlistRepo    *repository.WatchlistRepository
	alertRepo        *repository.AlertRepository
	priceProvider    provider.PriceProvider
	queue            *queue.Queue
	logger           *zap.Logger
	priceDropPercent float64
}

// PriceCheckTask represents a single price check task
type PriceCheckTask struct {
	WatchlistItemID int `json:"watchlist_item_id"`
}

// NewPriceCheckJob creates a new price check job
func NewPriceCheckJob(
	watchlistRepo *repository.WatchlistRepository,
	alertRepo *repository.AlertRepository,
	priceProvider provider.PriceProvider,
	queue *queue.Queue,
	logger *zap.Logger,
	priceDropPercent float64,
) *PriceCheckJob {
	return &PriceCheckJob{
		watchlistRepo:    watchlistRepo,
		alertRepo:        alertRepo,
		priceProvider:    priceProvider,
		queue:            queue,
		logger:           logger,
		priceDropPercent: priceDropPercent,
	}
}

// Run enqueues all watchlist items for price checking
func (j *PriceCheckJob) Run() error {
	ctx := context.Background()

	// Get items that need price checking
	items, err := j.watchlistRepo.GetItemsForPriceCheck(ctx, 1000)
	if err != nil {
		return fmt.Errorf("failed to get items for price check: %w", err)
	}

	j.logger.Info("Enqueuing price check tasks", zap.Int("count", len(items)))

	// Enqueue each item
	for _, item := range items {
		task := PriceCheckTask{
			WatchlistItemID: item.ID,
		}

		if err := j.queue.Enqueue(ctx, task); err != nil {
			j.logger.Error("Failed to enqueue task",
				zap.Int("item_id", item.ID),
				zap.Error(err),
			)
		}
	}

	return nil
}

// ProcessTask processes a single price check task
func (j *PriceCheckJob) ProcessTask(ctx context.Context, taskData []byte) error {
	var task PriceCheckTask
	if err := json.Unmarshal(taskData, &task); err != nil {
		return fmt.Errorf("failed to unmarshal task: %w", err)
	}

	// Get watchlist item
	item, err := j.watchlistRepo.GetByID(ctx, task.WatchlistItemID)
	if err != nil {
		return fmt.Errorf("failed to get watchlist item: %w", err)
	}

	j.logger.Debug("Processing price check",
		zap.Int("item_id", item.ID),
		zap.String("product_key", item.ProductKey),
	)

	// Fetch current price
	priceInfo, err := j.priceProvider.GetPrice(ctx, item.ProductKey)
	if err != nil {
		j.logger.Error("Failed to get price",
			zap.Int("item_id", item.ID),
			zap.Error(err),
		)
		return err
	}

	// Update price
	if err := j.watchlistRepo.UpdatePrice(ctx, item.ID, priceInfo.Price); err != nil {
		return fmt.Errorf("failed to update price: %w", err)
	}

	// Check for price drop
	if item.CurrentPrice != nil && *item.CurrentPrice > 0 {
		oldPrice := *item.CurrentPrice
		newPrice := priceInfo.Price
		percentDrop := ((oldPrice - newPrice) / oldPrice) * 100

		j.logger.Debug("Price comparison",
			zap.Int("item_id", item.ID),
			zap.Float64("old_price", oldPrice),
			zap.Float64("new_price", newPrice),
			zap.Float64("percent_drop", percentDrop),
		)

		// Create alert if price dropped significantly
		if percentDrop >= j.priceDropPercent {
			alert := &models.Alert{
				UserID:          item.UserID,
				WatchlistItemID: item.ID,
				OldPrice:        oldPrice,
				NewPrice:        newPrice,
				PercentDrop:     percentDrop,
			}

			_, err := j.alertRepo.Create(ctx, alert)
			if err != nil {
				j.logger.Error("Failed to create alert",
					zap.Int("item_id", item.ID),
					zap.Error(err),
				)
			} else {
				j.logger.Info("Price drop alert created",
					zap.Int("item_id", item.ID),
					zap.String("title", item.Title),
					zap.Float64("old_price", oldPrice),
					zap.Float64("new_price", newPrice),
					zap.Float64("percent_drop", percentDrop),
				)
			}
		}
	}

	return nil
}

// StartWorkers starts multiple worker goroutines to process tasks
func (j *PriceCheckJob) StartWorkers(ctx context.Context, concurrency int) {
	var wg sync.WaitGroup

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			j.worker(ctx, workerID)
		}(i)
	}

	wg.Wait()
}

// worker is a single worker that processes tasks from the queue
func (j *PriceCheckJob) worker(ctx context.Context, workerID int) {
	j.logger.Info("Worker started", zap.Int("worker_id", workerID))

	for {
		select {
		case <-ctx.Done():
			j.logger.Info("Worker stopping", zap.Int("worker_id", workerID))
			return
		default:
			// Dequeue task with timeout
			taskData, err := j.queue.Dequeue(ctx, 5*time.Second)
			if err != nil {
				j.logger.Error("Failed to dequeue task",
					zap.Int("worker_id", workerID),
					zap.Error(err),
				)
				continue
			}

			if taskData == nil {
				// No task available, continue
				continue
			}

			// Process task
			if err := j.ProcessTask(ctx, taskData); err != nil {
				j.logger.Error("Failed to process task",
					zap.Int("worker_id", workerID),
					zap.Error(err),
				)
			}
		}
	}
}
