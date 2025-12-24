package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/salebuddy/internal/http/middleware"
	"github.com/yourusername/salebuddy/internal/service"
	"go.uber.org/zap"
)

// WatchlistHandler handles watchlist endpoints
type WatchlistHandler struct {
	watchlistService *service.WatchlistService
	logger           *zap.Logger
}

// NewWatchlistHandler creates a new watchlist handler
func NewWatchlistHandler(watchlistService *service.WatchlistService, logger *zap.Logger) *WatchlistHandler {
	return &WatchlistHandler{
		watchlistService: watchlistService,
		logger:           logger,
	}
}

// AddItemRequest represents a request to add an item to watchlist
type AddItemRequest struct {
	ProductKey   string   `json:"product_key" binding:"required"`
	Title        string   `json:"title" binding:"required"`
	URL          string   `json:"url" binding:"required,url"`
	CurrentPrice *float64 `json:"current_price"`
}

// AddItem godoc
// @Summary Add item to watchlist
// @Description Add a new product to the user's watchlist
// @Tags watchlist
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body AddItemRequest true "Watchlist item details"
// @Success 201 {object} models.WatchlistItem
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /watchlist [post]
func (h *WatchlistHandler) AddItem(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req AddItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item, err := h.watchlistService.AddItem(
		c.Request.Context(),
		userID,
		req.ProductKey,
		req.Title,
		req.URL,
		req.CurrentPrice,
	)

	if err != nil {
		h.logger.Error("Failed to add watchlist item", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, item)
}

// GetWatchlist godoc
// @Summary Get user's watchlist
// @Description Retrieve all items in the user's watchlist
// @Tags watchlist
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.WatchlistItem
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /watchlist [get]
func (h *WatchlistHandler) GetWatchlist(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	items, err := h.watchlistService.GetUserWatchlist(c.Request.Context(), userID)
	if err != nil {
		h.logger.Error("Failed to get watchlist", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, items)
}

// DeleteItem godoc
// @Summary Delete watchlist item
// @Description Remove an item from the user's watchlist
// @Tags watchlist
// @Produce json
// @Security BearerAuth
// @Param id path int true "Watchlist item ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /watchlist/{id} [delete]
func (h *WatchlistHandler) DeleteItem(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	itemID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item ID"})
		return
	}

	err = h.watchlistService.RemoveItem(c.Request.Context(), itemID, userID)
	if err != nil {
		h.logger.Error("Failed to delete watchlist item", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "item deleted successfully"})
}
