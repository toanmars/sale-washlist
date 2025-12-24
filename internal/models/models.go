package models

import "time"

// User represents a user in the system
type User struct {
	ID           int       `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// WatchlistItem represents a product being watched
type WatchlistItem struct {
	ID            int        `json:"id" db:"id"`
	UserID        int        `json:"user_id" db:"user_id"`
	ProductKey    string     `json:"product_key" db:"product_key"`
	Title         string     `json:"title" db:"title"`
	URL           string     `json:"url" db:"url"`
	LastPrice     *float64   `json:"last_price" db:"last_price"`
	CurrentPrice  *float64   `json:"current_price" db:"current_price"`
	LastCheckedAt *time.Time `json:"last_checked_at" db:"last_checked_at"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}

// Alert represents a price drop alert
type Alert struct {
	ID              int       `json:"id" db:"id"`
	UserID          int       `json:"user_id" db:"user_id"`
	WatchlistItemID int       `json:"watchlist_item_id" db:"watchlist_item_id"`
	OldPrice        float64   `json:"old_price" db:"old_price"`
	NewPrice        float64   `json:"new_price" db:"new_price"`
	PercentDrop     float64   `json:"percent_drop" db:"percent_drop"`
	TriggeredAt     time.Time `json:"triggered_at" db:"triggered_at"`
	Notified        bool      `json:"notified" db:"notified"`
}

// AlertWithItem represents an alert with watchlist item details
type AlertWithItem struct {
	Alert
	ProductTitle string `json:"product_title" db:"product_title"`
	ProductURL   string `json:"product_url" db:"product_url"`
}
