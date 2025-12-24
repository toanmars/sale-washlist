package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/yourusername/salebuddy/internal/models"
	"go.uber.org/zap"
)

// DiscordNotifier sends notifications to Discord
type DiscordNotifier struct {
	webhookURL string
	logger     *zap.Logger
}

// NewDiscordNotifier creates a new Discord notifier
func NewDiscordNotifier(webhookURL string, logger *zap.Logger) *DiscordNotifier {
	return &DiscordNotifier{
		webhookURL: webhookURL,
		logger:     logger,
	}
}

// DiscordMessage represents a Discord webhook message
type DiscordMessage struct {
	Content string  `json:"content"`
	Embeds  []Embed `json:"embeds,omitempty"`
}

// Embed represents a Discord embed
type Embed struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Color       int     `json:"color"`
	Fields      []Field `json:"fields,omitempty"`
}

// Field represents a Discord embed field
type Field struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

// SendPriceDropAlert sends a price drop alert to Discord
func (n *DiscordNotifier) SendPriceDropAlert(ctx context.Context, alert *models.AlertWithItem) error {
	if n.webhookURL == "" {
		n.logger.Debug("Discord webhook URL not configured, skipping notification")
		return nil
	}

	message := DiscordMessage{
		Embeds: []Embed{
			{
				Title:       "🎉 Price Drop Alert!",
				Description: fmt.Sprintf("**%s** is now on sale!", alert.ProductTitle),
				Color:       0x00ff00, // Green
				Fields: []Field{
					{
						Name:   "Old Price",
						Value:  fmt.Sprintf("$%.2f", alert.OldPrice),
						Inline: true,
					},
					{
						Name:   "New Price",
						Value:  fmt.Sprintf("$%.2f", alert.NewPrice),
						Inline: true,
					},
					{
						Name:   "Discount",
						Value:  fmt.Sprintf("%.1f%%", alert.PercentDrop),
						Inline: true,
					},
					{
						Name:   "Product Link",
						Value:  alert.ProductURL,
						Inline: false,
					},
				},
			},
		},
	}

	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal Discord message: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", n.webhookURL, bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send Discord notification: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Discord API returned status %d", resp.StatusCode)
	}

	n.logger.Info("Discord notification sent",
		zap.Int("alert_id", alert.ID),
		zap.String("product", alert.ProductTitle),
	)

	return nil
}
