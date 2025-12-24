package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/salebuddy/internal/http/middleware"
	"github.com/yourusername/salebuddy/internal/service"
	"go.uber.org/zap"
)

// AlertHandler handles alert endpoints
type AlertHandler struct {
	alertService *service.AlertService
	logger       *zap.Logger
}

// NewAlertHandler creates a new alert handler
func NewAlertHandler(alertService *service.AlertService, logger *zap.Logger) *AlertHandler {
	return &AlertHandler{
		alertService: alertService,
		logger:       logger,
	}
}

// GetAlerts godoc
// @Summary Get user's alerts
// @Description Retrieve all price drop alerts for the user
// @Tags alerts
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.AlertWithItem
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /alerts [get]
func (h *AlertHandler) GetAlerts(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	alerts, err := h.alertService.GetUserAlerts(c.Request.Context(), userID)
	if err != nil {
		h.logger.Error("Failed to get alerts", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, alerts)
}
