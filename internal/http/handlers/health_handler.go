package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

var (
	healthCheckCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "health_check_total",
			Help: "Total number of health checks",
		},
		[]string{"status"},
	)
)

func init() {
	prometheus.MustRegister(healthCheckCounter)
}

// HealthHandler handles health check endpoints
type HealthHandler struct {
	db    *sql.DB
	redis *redis.Client
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(db *sql.DB, redis *redis.Client) *HealthHandler {
	return &HealthHandler{
		db:    db,
		redis: redis,
	}
}

// Healthz godoc
// @Summary Health check
// @Description Check if the service is alive
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /healthz [get]
func (h *HealthHandler) Healthz(c *gin.Context) {
	healthCheckCounter.WithLabelValues("ok").Inc()
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Readyz godoc
// @Summary Readiness check
// @Description Check if the service is ready to accept traffic
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 503 {object} map[string]string
// @Router /readyz [get]
func (h *HealthHandler) Readyz(c *gin.Context) {
	// Check database
	if err := h.db.Ping(); err != nil {
		healthCheckCounter.WithLabelValues("error").Inc()
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "error",
			"error":  "database unavailable",
		})
		return
	}

	// Check Redis
	if err := h.redis.Ping(c.Request.Context()).Err(); err != nil {
		healthCheckCounter.WithLabelValues("error").Inc()
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "error",
			"error":  "redis unavailable",
		})
		return
	}

	healthCheckCounter.WithLabelValues("ok").Inc()
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}

// Metrics returns Prometheus metrics handler
func (h *HealthHandler) Metrics() gin.HandlerFunc {
	handler := promhttp.Handler()
	return func(c *gin.Context) {
		handler.ServeHTTP(c.Writer, c.Request)
	}
}
