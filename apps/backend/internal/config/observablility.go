package config

import (
	"fmt"
	"time"
)

type ObeservabilityConfig struct {
	ServiceName  string             `koanf:"serviceName" validate:"required"`
	Enviroment   string             `koanf:"enviroment" validate:"required"`
	Logging      LoggingConfig      `koanf:"logging" validate:"required"`
	NewRelic     NewRelicConfig     `koanf:"newRelic" validate:"required"`
	HealthChecks HealthChecksConfig `koanf:"healthChecks" validate:"required"`
}

// obervability Logging configuration
type LoggingConfig struct {
	Level             string        `koanf:"level" validate:"required"`
	Format            string        `koanf:"format" validate:"required"`
	SlowQueyThreshold time.Duration `koanf:"slowQueryThreshold" validate:"required"`
}

// NewRelic Configuaration -> optional we can add other also
type NewRelicConfig struct {
	LicenseKey                string `koanf:"licenseKey" validate:"required"`
	AppLogForwardingEnabled   bool   `koanf:"appLogForwardingEnabled" validate:"required"`
	DistributedTracingEnabled bool   `koanf:"distributedTracingEnabled" validate:"required"`
	DebugLogging              bool   `koanf:"debugLogging" validate:"required"`
}

type HealthChecksConfig struct {
	Enabled  bool          `koanf:"enabled" validate:"required"`
	Interval time.Duration `koanf:"interval" validate:"required"`
	Timeout  time.Duration `koanf:"timeout" validate:"required"`
	Checks   []string      `koanf:"checks" validate:"required"`
}

// if obervability config is not provided then switch to default one
func DefaultObervabilityConfig() *ObeservabilityConfig {
	return &ObeservabilityConfig{
		ServiceName: "go-template",
		Enviroment:  "development",
		Logging: LoggingConfig{
			Level:             "info",
			Format:            "json",
			SlowQueyThreshold: 100 * time.Millisecond,
		},

		NewRelic: NewRelicConfig{
			LicenseKey:                "",
			AppLogForwardingEnabled:   true,
			DistributedTracingEnabled: true,
			DebugLogging:              false,
		},

		HealthChecks: HealthChecksConfig{
			Enabled:  true,
			Interval: 30 * time.Second,
			Timeout:  5 * time.Second,
			Checks:   []string{"database", "redis", "server"},
		},
	}
}

// validating the obervability config

func (c *ObeservabilityConfig) Validate() error {
	// validate name
	if c.ServiceName == "" {
		return fmt.Errorf("Service Name is required")
	}

	// validating log levels
	validLogLevels := map[string]bool{
		"debug": true, "info": true, "warn": true, "error": true,
	}

	if !validLogLevels[c.Logging.Level] {
		return fmt.Errorf("invalid logging level: %s (must be one of: info, warn, debug, eror)", c.Logging.Level)
	}

	// validating slow query threshold
	if c.Logging.SlowQueyThreshold < 0 {
		return fmt.Errorf("logging slowQueryThreshold must be non-negative")
	}

	return nil
}

// getting log level
func (c *ObeservabilityConfig) GetLogLevel() string {
	switch c.Enviroment {
	case "production":
		if c.Logging.Level == "" {
			c.Logging.Level = "info"
		}
	case "development":
		if c.Logging.Level == "" {
			c.Logging.Level = "debug"
		}
	}
	return c.Logging.Level
}

func (c *ObeservabilityConfig) IsProduction() bool {
	return c.Enviroment == "production"
}
