package linear

import (
	"net/http"
)

// Client represents a Linear API client
type Client struct {
	APIKey string
}

// NewClient creates a new Linear client
func NewClient(apiKey string) *Client {
	return &Client{
		APIKey: apiKey,
	}
}

// HandleWebhook processes incoming Linear webhooks
func (c *Client) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement Linear webhook handling
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Linear webhook received"))
}