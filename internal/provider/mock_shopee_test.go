package provider

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMockShopeeProvider_GetPrice(t *testing.T) {
	provider := NewMockShopeeProvider()
	ctx := context.Background()

	productKey := "test-product-123"

	// First call
	price1, err := provider.GetPrice(ctx, productKey)
	assert.NoError(t, err)
	assert.NotNil(t, price1)
	assert.Equal(t, productKey, price1.ProductKey)
	assert.True(t, price1.Available)
	assert.Greater(t, price1.Price, 0.0)

	// Second call should return the same price (deterministic)
	price2, err := provider.GetPrice(ctx, productKey)
	assert.NoError(t, err)
	assert.Equal(t, price1.Price, price2.Price)

	// Different product should have different price
	price3, err := provider.GetPrice(ctx, "different-product")
	assert.NoError(t, err)
	assert.NotEqual(t, price1.Price, price3.Price)
}
