package service

import (
	"context"
	"fmt"

	"github.com/yourusername/salebuddy/internal/models"
	"github.com/yourusername/salebuddy/internal/repository"
)

// AlertService handles alert business logic
type AlertService struct {
	alertRepo *repository.AlertRepository
}

// NewAlertService creates a new alert service
func NewAlertService(alertRepo *repository.AlertRepository) *AlertService {
	return &AlertService{
		alertRepo: alertRepo,
	}
}

// GetUserAlerts retrieves all alerts for a user
func (s *AlertService) GetUserAlerts(ctx context.Context, userID int) ([]*models.AlertWithItem, error) {
	alerts, err := s.alertRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get alerts: %w", err)
	}

	return alerts, nil
}

// CreateAlert creates a new price drop alert
func (s *AlertService) CreateAlert(ctx context.Context, alert *models.Alert) (*models.Alert, error) {
	result, err := s.alertRepo.Create(ctx, alert)
	if err != nil {
		return nil, fmt.Errorf("failed to create alert: %w", err)
	}

	return result, nil
}
