package provider

import (
	"context"
)

// PriceInfo represents price information for a product
type PriceInfo struct {
	ProductKey string
	Price      float64
	Title      string
	Available  bool
}

// PriceProvider is the interface for fetching product prices
type PriceProvider interface {
	GetPrice(ctx context.Context, productKey string) (*PriceInfo, error)
}
