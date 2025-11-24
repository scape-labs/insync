package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/scape-labs/insync/internal/config"
	"github.com/scape-labs/insync/internal/linear"
	"github.com/scape-labs/insync/internal/jira"
)

func main() {
	fmt.Println("Starting Insync - Linear to Jira Sync Service")

	// Load configuration
	cfg := config.Load()

	// Initialize Linear client
	linearClient := linear.NewClient(cfg.LinearAPIKey)

	// Initialize Jira client
	jiraClient := jira.NewClient(cfg.JiraURL, cfg.JiraAPIKey)

	// Set up webhook handlers
	http.HandleFunc("/webhooks/linear", linearClient.HandleWebhook)
	http.HandleFunc("/webhooks/jira", jiraClient.HandleWebhook)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}