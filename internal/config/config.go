package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Criteria struct {
	ForbiddenWords    []string `json:"forbidden_words"`
	ProfessionalCheck bool     `json:"professional_check"`
	Tone              string   `json:"tone"`
	ExcludePolitics   bool     `json:"exclude_politics"`
}

type Config struct {
	GeminiAPIKey string   `json:"gemini_api_key"`
	Criteria     Criteria `json:"criteria"`
}

// LoadConfig reads and parses the configuration from a JSON file
func LoadConfig(path string) (*Config, error) {
	// Read JSON file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Unmarshal into Config struct
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config JSON: %w", err)
	}

	// Validate (API key exists, etc.)
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &config, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	// Check if API key exists and is not empty
	if strings.TrimSpace(c.GeminiAPIKey) == "" {
		return fmt.Errorf("gemini_api_key is required")
	}

	// Validate tone if provided
	if c.Criteria.Tone != "" {
		validTones := []string{"professional", "casual", "friendly", "formal"}
		valid := false
		for _, tone := range validTones {
			if strings.EqualFold(c.Criteria.Tone, tone) {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("invalid tone '%s'. Must be one of: %v", c.Criteria.Tone, validTones)
		}
	}

	// Validate forbidden words (check for empty strings)
	for i, word := range c.Criteria.ForbiddenWords {
		if strings.TrimSpace(word) == "" {
			return fmt.Errorf("forbidden_words contains empty string at index %d", i)
		}
	}

	return nil
}

// Optional: Method to get forbidden words as lowercase for case-insensitive matching
func (c *Criteria) GetForbiddenWordsLower() []string {
	lowercaseWords := make([]string, len(c.ForbiddenWords))
	for i, word := range c.ForbiddenWords {
		lowercaseWords[i] = strings.ToLower(strings.TrimSpace(word))
	}
	return lowercaseWords
}

// Optional: Save config to file
func (c *Config) Save(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
