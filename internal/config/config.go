package config

import (
	"os"
)

// Config holds the application configuration
type Config struct {
	LinearAPIKey string
	JiraURL      string
	JiraAPIKey   string
}

// Load loads the configuration from environment variables
func Load() *Config {
	return &Config{
		LinearAPIKey: os.Getenv("LINEAR_API_KEY"),
		JiraURL:      os.Getenv("JIRA_URL"),
		JiraAPIKey:   os.Getenv("JIRA_API_KEY"),
	}
}