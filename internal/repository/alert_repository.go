package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/yourusername/salebuddy/internal/models"
)

// AlertRepository handles alert data operations
type AlertRepository struct {
	db *sql.DB
}

// NewAlertRepository creates a new alert repository
func NewAlertRepository(db *sql.DB) *AlertRepository {
	return &AlertRepository{db: db}
}

// Create creates a new alert
func (r *AlertRepository) Create(ctx context.Context, alert *models.Alert) (*models.Alert, error) {
	query := `
		INSERT INTO alerts (user_id, watchlist_item_id, old_price, new_price, percent_drop)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, watchlist_item_id, old_price, new_price, percent_drop, triggered_at, notified
	`

	result := &models.Alert{}
	err := r.db.QueryRowContext(ctx, query,
		alert.UserID,
		alert.WatchlistItemID,
		alert.OldPrice,
		alert.NewPrice,
		alert.PercentDrop,
	).Scan(
		&result.ID,
		&result.UserID,
		&result.WatchlistItemID,
		&result.OldPrice,
		&result.NewPrice,
		&result.PercentDrop,
		&result.TriggeredAt,
		&result.Notified,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create alert: %w", err)
	}

	return result, nil
}

// GetByUserID retrieves all alerts for a user
func (r *AlertRepository) GetByUserID(ctx context.Context, userID int) ([]*models.AlertWithItem, error) {
	query := `
		SELECT 
			a.id, a.user_id, a.watchlist_item_id, a.old_price, a.new_price, 
			a.percent_drop, a.triggered_at, a.notified,
			w.title as product_title, w.url as product_url
		FROM alerts a
		JOIN watchlist_items w ON a.watchlist_item_id = w.id
		WHERE a.user_id = $1
		ORDER BY a.triggered_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get alerts: %w", err)
	}
	defer rows.Close()

	var alerts []*models.AlertWithItem
	for rows.Next() {
		alert := &models.AlertWithItem{}
		err := rows.Scan(
			&alert.ID,
			&alert.UserID,
			&alert.WatchlistItemID,
			&alert.OldPrice,
			&alert.NewPrice,
			&alert.PercentDrop,
			&alert.TriggeredAt,
			&alert.Notified,
			&alert.ProductTitle,
			&alert.ProductURL,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert: %w", err)
		}
		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// GetUnnotified retrieves all unnotified alerts
func (r *AlertRepository) GetUnnotified(ctx context.Context) ([]*models.AlertWithItem, error) {
	query := `
		SELECT 
			a.id, a.user_id, a.watchlist_item_id, a.old_price, a.new_price, 
			a.percent_drop, a.triggered_at, a.notified,
			w.title as product_title, w.url as product_url
		FROM alerts a
		JOIN watchlist_items w ON a.watchlist_item_id = w.id
		WHERE a.notified = false
		ORDER BY a.triggered_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get unnotified alerts: %w", err)
	}
	defer rows.Close()

	var alerts []*models.AlertWithItem
	for rows.Next() {
		alert := &models.AlertWithItem{}
		err := rows.Scan(
			&alert.ID,
			&alert.UserID,
			&alert.WatchlistItemID,
			&alert.OldPrice,
			&alert.NewPrice,
			&alert.PercentDrop,
			&alert.TriggeredAt,
			&alert.Notified,
			&alert.ProductTitle,
			&alert.ProductURL,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert: %w", err)
		}
		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// MarkAsNotified marks an alert as notified
func (r *AlertRepository) MarkAsNotified(ctx context.Context, id int) error {
	query := `UPDATE alerts SET notified = true WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to mark alert as notified: %w", err)
	}

	return nil
}
