package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Name           string                 `yaml:"name"`
	Plugin         string                 `yaml:"plugin"`
	Duration       time.Duration          `yaml:"duration"`
	Concurrency    int                    `yaml:"concurrency"`
	RequestsPerSec float64                `yaml:"requests_per_sec"`
	Data           DataConfig             `yaml:"data,omitempty"`
	PluginConfig   map[string]interface{} `yaml:"plugin_config,omitempty"`
	Metrics        MetricsConfig          `yaml:"metrics,omitempty"`
	Logging        LoggingConfig          `yaml:"logging,omitempty"`
}

type DataConfig struct {
	Format string `yaml:"format"`
	Source string `yaml:"source"`
}

type MetricsConfig struct {
	Interval time.Duration `yaml:"interval"`
	Reporter string        `yaml:"reporter,omitempty"`
}

type LoggingConfig struct {
	Format string `yaml:"format,omitempty"`
	Level  string `yaml:"level"`
}

func LoadFromFile(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", filename, err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", filename, err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	if config.RequestsPerSec > 0 {
		config.Concurrency = int(config.RequestsPerSec * 10)
	}

	if config.Metrics.Reporter == "" {
		config.Metrics.Reporter = "console"
	}

	config.ConfigureZerolog()

	return &config, nil
}

func (c *Config) GetPluginConfig(pluginName string) map[string]interface{} {
	if pluginConfig, exists := c.PluginConfig[pluginName]; exists {
		if configMap, ok := pluginConfig.(map[string]interface{}); ok {
			return configMap
		}
	}

	return make(map[string]interface{})
}

func (c *Config) Validate() error {
	hasConcurrency := c.Concurrency > 0
	hasRateLimit := c.RequestsPerSec > 0

	if !hasConcurrency && !hasRateLimit {
		return fmt.Errorf("must specify either 'concurrency' or 'requests_per_sec'")
	}

	if hasConcurrency && hasRateLimit {
		return fmt.Errorf("cannot specify both 'concurrency' and 'requests_per_sec' - choose one mode")
	}

	if hasRateLimit && c.RequestsPerSec <= 0 {
		return fmt.Errorf("requests_per_sec must be > 0")
	}

	if hasConcurrency && c.Concurrency <= 0 {
		return fmt.Errorf("concurrency must be > 0")
	}

	return nil

}
