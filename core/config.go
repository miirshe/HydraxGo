package core

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	Targets struct {
		SSH  []string `yaml:"ssh"`
		FTP  []string `yaml:"ftp"`
		HTTP []string `yaml:"http"`
	} `yaml:"targets"`

	Credentials struct {
		UsernameFile string `yaml:"username_file"`
		PasswordFile string `yaml:"password_file"`
	} `yaml:"credentials"`

	Engine struct {
		Workers    int           `yaml:"workers"`
		Timeout    time.Duration `yaml:"timeout"`
		RetryCount int           `yaml:"retry_count"`
		RetryDelay time.Duration `yaml:"retry_delay"`
	} `yaml:"engine"`

	Logging struct {
		Level      string `yaml:"level"`
		ResultFile string `yaml:"result_file"`
	} `yaml:"logging"`
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(filename string) (*Config, error) {
	config := &Config{}

	// Set default values
	config.Engine.Workers = 10
	config.Engine.Timeout = 30 * time.Second
	config.Engine.RetryCount = 3
	config.Engine.RetryDelay = 1 * time.Second
	config.Logging.Level = "info"
	config.Logging.ResultFile = "results.txt"

	// Read configuration file
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", filename, err)
	}

	// Parse YAML
	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", filename, err)
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return config, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	// Check if at least one target is specified
	totalTargets := len(c.Targets.SSH) + len(c.Targets.FTP) + len(c.Targets.HTTP)
	if totalTargets == 0 {
		return fmt.Errorf("no targets specified in configuration")
	}

	// Check credential files
	if c.Credentials.UsernameFile == "" {
		return fmt.Errorf("username_file is required")
	}
	if c.Credentials.PasswordFile == "" {
		return fmt.Errorf("password_file is required")
	}

	// Check if credential files exist
	if _, err := os.Stat(c.Credentials.UsernameFile); os.IsNotExist(err) {
		return fmt.Errorf("username file does not exist: %s", c.Credentials.UsernameFile)
	}
	if _, err := os.Stat(c.Credentials.PasswordFile); os.IsNotExist(err) {
		return fmt.Errorf("password file does not exist: %s", c.Credentials.PasswordFile)
	}

	// Validate engine settings
	if c.Engine.Workers <= 0 {
		return fmt.Errorf("workers must be greater than 0")
	}
	if c.Engine.Timeout <= 0 {
		return fmt.Errorf("timeout must be greater than 0")
	}
	if c.Engine.RetryCount < 0 {
		return fmt.Errorf("retry_count cannot be negative")
	}

	// Validate logging level
	validLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}
	if !validLevels[c.Logging.Level] {
		return fmt.Errorf("invalid log level: %s (must be debug, info, warn, or error)", c.Logging.Level)
	}

	return nil
}

// GetAllTargets returns all targets with their associated protocols
func (c *Config) GetAllTargets() []struct {
	Target   string
	Protocol string
} {
	var targets []struct {
		Target   string
		Protocol string
	}

	for _, target := range c.Targets.SSH {
		targets = append(targets, struct {
			Target   string
			Protocol string
		}{Target: target, Protocol: "ssh"})
	}

	for _, target := range c.Targets.FTP {
		targets = append(targets, struct {
			Target   string
			Protocol string
		}{Target: target, Protocol: "ftp"})
	}

	for _, target := range c.Targets.HTTP {
		targets = append(targets, struct {
			Target   string
			Protocol string
		}{Target: target, Protocol: "http_basic"})
	}

	return targets
}
