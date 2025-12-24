package provider

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
)

// MockShopeeProvider simulates Shopee price fetching with deterministic price changes
type MockShopeeProvider struct{}

// NewMockShopeeProvider creates a new mock provider
func NewMockShopeeProvider() *MockShopeeProvider {
	return &MockShopeeProvider{}
}

// GetPrice returns a simulated price for a product
// The price changes deterministically based on the product key
func (p *MockShopeeProvider) GetPrice(ctx context.Context, productKey string) (*PriceInfo, error) {
	// Generate a deterministic "base price" from the product key
	basePrice := p.generateBasePrice(productKey)

	// Simulate price fluctuation (±20% from base price)
	// This creates a predictable pattern for demo purposes
	fluctuation := p.generateFluctuation(productKey)
	currentPrice := basePrice * (1 + fluctuation)

	// Round to 2 decimal places
	currentPrice = math.Round(currentPrice*100) / 100

	return &PriceInfo{
		ProductKey: productKey,
		Price:      currentPrice,
		Title:      fmt.Sprintf("Mock Product %s", productKey),
		Available:  true,
	}, nil
}

// generateBasePrice creates a deterministic base price from product key
func (p *MockShopeeProvider) generateBasePrice(productKey string) float64 {
	h := fnv.New32a()
	h.Write([]byte(productKey))
	hash := h.Sum32()

	// Generate price between $10 and $500
	basePrice := 10.0 + float64(hash%49000)/100.0
	return basePrice
}

// generateFluctuation creates a deterministic fluctuation pattern
func (p *MockShopeeProvider) generateFluctuation(productKey string) float64 {
	h := fnv.New32a()
	h.Write([]byte(productKey + "fluctuation"))
	hash := h.Sum32()

	// Create fluctuation between -0.20 and +0.20 (±20%)
	fluctuation := (float64(hash%4000) / 10000.0) - 0.20
	return fluctuation
}
