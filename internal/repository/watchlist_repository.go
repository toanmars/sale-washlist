package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/yourusername/salebuddy/internal/models"
)

// WatchlistRepository handles watchlist data operations
type WatchlistRepository struct {
	db *sql.DB
}

// NewWatchlistRepository creates a new watchlist repository
func NewWatchlistRepository(db *sql.DB) *WatchlistRepository {
	return &WatchlistRepository{db: db}
}

// Create adds a new item to the watchlist
func (r *WatchlistRepository) Create(ctx context.Context, item *models.WatchlistItem) (*models.WatchlistItem, error) {
	query := `
		INSERT INTO watchlist_items (user_id, product_key, title, url, current_price)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, product_key, title, url, last_price, current_price, last_checked_at, created_at, updated_at
	`

	result := &models.WatchlistItem{}
	err := r.db.QueryRowContext(ctx, query,
		item.UserID,
		item.ProductKey,
		item.Title,
		item.URL,
		item.CurrentPrice,
	).Scan(
		&result.ID,
		&result.UserID,
		&result.ProductKey,
		&result.Title,
		&result.URL,
		&result.LastPrice,
		&result.CurrentPrice,
		&result.LastCheckedAt,
		&result.CreatedAt,
		&result.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create watchlist item: %w", err)
	}

	return result, nil
}

// GetByUserID retrieves all watchlist items for a user
func (r *WatchlistRepository) GetByUserID(ctx context.Context, userID int) ([]*models.WatchlistItem, error) {
	query := `
		SELECT id, user_id, product_key, title, url, last_price, current_price, last_checked_at, created_at, updated_at
		FROM watchlist_items
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get watchlist items: %w", err)
	}
	defer rows.Close()

	var items []*models.WatchlistItem
	for rows.Next() {
		item := &models.WatchlistItem{}
		err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.ProductKey,
			&item.Title,
			&item.URL,
			&item.LastPrice,
			&item.CurrentPrice,
			&item.LastCheckedAt,
			&item.CreatedAt,
			&item.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan watchlist item: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}

// GetByID retrieves a watchlist item by ID
func (r *WatchlistRepository) GetByID(ctx context.Context, id int) (*models.WatchlistItem, error) {
	query := `
		SELECT id, user_id, product_key, title, url, last_price, current_price, last_checked_at, created_at, updated_at
		FROM watchlist_items
		WHERE id = $1
	`

	item := &models.WatchlistItem{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.UserID,
		&item.ProductKey,
		&item.Title,
		&item.URL,
		&item.LastPrice,
		&item.CurrentPrice,
		&item.LastCheckedAt,
		&item.CreatedAt,
		&item.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("watchlist item not found")
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get watchlist item: %w", err)
	}

	return item, nil
}

// Delete removes a watchlist item
func (r *WatchlistRepository) Delete(ctx context.Context, id, userID int) error {
	query := `DELETE FROM watchlist_items WHERE id = $1 AND user_id = $2`

	result, err := r.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("failed to delete watchlist item: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("watchlist item not found")
	}

	return nil
}

// UpdatePrice updates the price of a watchlist item
func (r *WatchlistRepository) UpdatePrice(ctx context.Context, id int, newPrice float64) error {
	query := `
		UPDATE watchlist_items
		SET last_price = current_price,
		    current_price = $1,
		    last_checked_at = $2,
		    updated_at = $2
		WHERE id = $3
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query, newPrice, now, id)
	if err != nil {
		return fmt.Errorf("failed to update price: %w", err)
	}

	return nil
}

// GetItemsForPriceCheck retrieves items that need price checking
func (r *WatchlistRepository) GetItemsForPriceCheck(ctx context.Context, limit int) ([]*models.WatchlistItem, error) {
	query := `
		SELECT id, user_id, product_key, title, url, last_price, current_price, last_checked_at, created_at, updated_at
		FROM watchlist_items
		WHERE last_checked_at IS NULL OR last_checked_at < NOW() - INTERVAL '10 minutes'
		ORDER BY last_checked_at ASC NULLS FIRST
		LIMIT $1
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get items for price check: %w", err)
	}
	defer rows.Close()

	var items []*models.WatchlistItem
	for rows.Next() {
		item := &models.WatchlistItem{}
		err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.ProductKey,
			&item.Title,
			&item.URL,
			&item.LastPrice,
			&item.CurrentPrice,
			&item.LastCheckedAt,
			&item.CreatedAt,
			&item.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan watchlist item: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}
