package service

import (
	"context"
	"fmt"

	"github.com/yourusername/salebuddy/internal/models"
	"github.com/yourusername/salebuddy/internal/repository"
)

// WatchlistService handles watchlist business logic
type WatchlistService struct {
	watchlistRepo *repository.WatchlistRepository
}

// NewWatchlistService creates a new watchlist service
func NewWatchlistService(watchlistRepo *repository.WatchlistRepository) *WatchlistService {
	return &WatchlistService{
		watchlistRepo: watchlistRepo,
	}
}

// AddItem adds a new item to the user's watchlist
func (s *WatchlistService) AddItem(ctx context.Context, userID int, productKey, title, url string, currentPrice *float64) (*models.WatchlistItem, error) {
	item := &models.WatchlistItem{
		UserID:       userID,
		ProductKey:   productKey,
		Title:        title,
		URL:          url,
		CurrentPrice: currentPrice,
	}

	result, err := s.watchlistRepo.Create(ctx, item)
	if err != nil {
		return nil, fmt.Errorf("failed to add item to watchlist: %w", err)
	}

	return result, nil
}

// GetUserWatchlist retrieves all items in a user's watchlist
func (s *WatchlistService) GetUserWatchlist(ctx context.Context, userID int) ([]*models.WatchlistItem, error) {
	items, err := s.watchlistRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get watchlist: %w", err)
	}

	return items, nil
}

// RemoveItem removes an item from the user's watchlist
func (s *WatchlistService) RemoveItem(ctx context.Context, itemID, userID int) error {
	err := s.watchlistRepo.Delete(ctx, itemID, userID)
	if err != nil {
		return fmt.Errorf("failed to remove item from watchlist: %w", err)
	}

	return nil
}
