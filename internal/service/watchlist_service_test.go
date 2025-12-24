package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/yourusername/salebuddy/internal/models"
)

// MockWatchlistRepository is a mock implementation of WatchlistRepository
type MockWatchlistRepository struct {
	mock.Mock
}

func (m *MockWatchlistRepository) Create(ctx context.Context, item *models.WatchlistItem) (*models.WatchlistItem, error) {
	args := m.Called(ctx, item)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.WatchlistItem), args.Error(1)
}

func (m *MockWatchlistRepository) GetByUserID(ctx context.Context, userID int) ([]*models.WatchlistItem, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.WatchlistItem), args.Error(1)
}

func (m *MockWatchlistRepository) Delete(ctx context.Context, id, userID int) error {
	args := m.Called(ctx, id, userID)
	return args.Error(0)
}

func TestWatchlistService_AddItem(t *testing.T) {
	mockRepo := new(MockWatchlistRepository)
	service := NewWatchlistService(mockRepo)

	ctx := context.Background()
	userID := 1
	productKey := "test-product-123"
	title := "Test Product"
	url := "https://shopee.com/test"
	price := 99.99

	expectedItem := &models.WatchlistItem{
		ID:           1,
		UserID:       userID,
		ProductKey:   productKey,
		Title:        title,
		URL:          url,
		CurrentPrice: &price,
	}

	mockRepo.On("Create", ctx, mock.AnythingOfType("*models.WatchlistItem")).Return(expectedItem, nil)

	result, err := service.AddItem(ctx, userID, productKey, title, url, &price)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, expectedItem.ID, result.ID)
	assert.Equal(t, expectedItem.Title, result.Title)
	mockRepo.AssertExpectations(t)
}

func TestWatchlistService_GetUserWatchlist(t *testing.T) {
	mockRepo := new(MockWatchlistRepository)
	service := NewWatchlistService(mockRepo)

	ctx := context.Background()
	userID := 1

	price := 99.99
	expectedItems := []*models.WatchlistItem{
		{
			ID:           1,
			UserID:       userID,
			ProductKey:   "product-1",
			Title:        "Product 1",
			URL:          "https://shopee.com/1",
			CurrentPrice: &price,
		},
	}

	mockRepo.On("GetByUserID", ctx, userID).Return(expectedItems, nil)

	result, err := service.GetUserWatchlist(ctx, userID)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Len(t, result, 1)
	mockRepo.AssertExpectations(t)
}
