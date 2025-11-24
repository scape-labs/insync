package jira

import (
	"net/http"
)

// Client represents a Jira API client
type Client struct {
	BaseURL string
	APIKey  string
}

// NewClient creates a new Jira client
func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
	}
}

// HandleWebhook processes incoming Jira webhooks
func (c *Client) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement Jira webhook handling
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Jira webhook received"))
}