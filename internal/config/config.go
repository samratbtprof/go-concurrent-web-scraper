// Package config loads, provides defaults for, and validates application configuration.
// It keeps configuration concerns separate from application startup and scraper components.

package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// Config holds the settings that control the web scraper application.
type Config struct {
	WorkerCount                   int    `json:"worker_count"`
	RequestTimeoutSeconds         int    `json:"request_timeout_seconds"`
	MaxRetries                    int    `json:"max_retries"`
	PerHostRequestIntervalSeconds int    `json:"per_host_request_interval_seconds"`
	UserAgent                     string `json:"user_agent"`
	OutputFormat                  string `json:"output_format"`
	OutputDestination             string `json:"output_destination"`
}

// Default returns a Config populated with the application's default settings.
func Default() Config {
	return Config{
		WorkerCount:                   5,
		RequestTimeoutSeconds:         15,
		MaxRetries:                    3,
		PerHostRequestIntervalSeconds: 1,
		UserAgent:                     "GoConcurrentWebScraper/1.0",
		OutputFormat:                  "json",
		OutputDestination:             "stdout",
	}
}

// Validate checks whether all configuration values satisfy the application's requirements.
// It returns an error describing the first invalid setting.
func (c Config) Validate() error {
	if c.WorkerCount <= 0 {
		return fmt.Errorf("worker_count must be greater than 0")
	}

	if c.RequestTimeoutSeconds <= 0 {
		return fmt.Errorf("request_timeout_seconds must be greater than 0")
	}

	if c.MaxRetries < 0 {
		return fmt.Errorf("max_retries cannot be negative")
	}

	if c.PerHostRequestIntervalSeconds <= 0 {
		return fmt.Errorf("per_host_request_interval_seconds must be greater than 0")
	}

	if strings.TrimSpace(c.UserAgent) == "" {
		return fmt.Errorf("user_agent cannot be empty")
	}

	if c.OutputFormat != "json" {
		return fmt.Errorf("unsupported output_format %q; supported format: json", c.OutputFormat)
	}

	if strings.TrimSpace(c.OutputDestination) == "" {
		return fmt.Errorf("output_destination cannot be empty")
	}

	return nil
}

// Load reads configuration from the JSON file at path and validates the result.
// Unspecified fields retain their default values. Unknown fields and additional
// JSON documents are rejected.
func Load(path string) (Config, error) {
	if strings.TrimSpace(path) == "" {
		return Config{}, fmt.Errorf("configuration file path cannot be empty")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read configuration file: %w", err)
	}

	trimmedData := bytes.TrimSpace(data)

	if len(trimmedData) == 0 {
		return Config{}, fmt.Errorf("configuration file is empty")
	}

	if trimmedData[0] != '{' {
		return Config{}, fmt.Errorf("configuration must be a JSON object")
	}

	cfg := Default()

	decoder := json.NewDecoder(bytes.NewReader(trimmedData))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode configuration: %w", err)
	}

	// Ensure that the file contains exactly one JSON document.
	var extra any

	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return Config{}, fmt.Errorf("configuration file must contain exactly one JSON document")
		}

		return Config{}, fmt.Errorf("decode trailing configuration data: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}
