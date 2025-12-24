package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/salebuddy/internal/jobs"
	"go.uber.org/zap"
)

// JobHandler handles job-related endpoints
type JobHandler struct {
	priceCheckJob *jobs.PriceCheckJob
	logger        *zap.Logger
}

// NewJobHandler creates a new job handler
func NewJobHandler(priceCheckJob *jobs.PriceCheckJob, logger *zap.Logger) *JobHandler {
	return &JobHandler{
		priceCheckJob: priceCheckJob,
		logger:        logger,
	}
}

// RunPriceCheck godoc
// @Summary Manually trigger price check
// @Description Trigger a manual price check for all watchlist items
// @Tags jobs
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /jobs/run-price-check [post]
func (h *JobHandler) RunPriceCheck(c *gin.Context) {
	go func() {
		if err := h.priceCheckJob.Run(); err != nil {
			h.logger.Error("Failed to run price check job", zap.Error(err))
		}
	}()

	c.JSON(http.StatusOK, gin.H{"message": "price check job triggered"})
}
