package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	StorageTypeMemory = "memory"
	StorageTypeSQL    = "sql"
)

type LoggerConf struct {
	Level string `yaml:"level"`
	File  string `yaml:"file"`
}

type StorageConf struct {
	Type string `yaml:"type"`
	DSN  string `yaml:"dsn"`
}

type RabbitConf struct {
	URL        string `yaml:"url"`
	Exchange   string `yaml:"exchange"`
	Queue      string `yaml:"queue"`
	RoutingKey string `yaml:"routing_key"`
	Prefetch   int    `yaml:"prefetch"`
}

func Load(path string, out any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	if err := yaml.Unmarshal(data, out); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}
	return nil
}

// EnvString overrides value with the environment variable key when the
// variable is set (an empty value is a valid override, e.g. to reset a log
// file to stdout).
func EnvString(key, value string) string {
	if override, ok := os.LookupEnv(key); ok {
		return override
	}
	return value
}

// EnvInt overrides value with the environment variable key when the variable
// is set and parses as an integer.
func EnvInt(key string, value int) (int, error) {
	override, ok := os.LookupEnv(key)
	if !ok || override == "" {
		return value, nil
	}
	parsed, err := strconv.Atoi(override)
	if err != nil {
		return 0, fmt.Errorf("env %s: %w", key, err)
	}
	return parsed, nil
}

// EnvDuration overrides value with the environment variable key when the
// variable is set and parses as a duration (e.g. "15s").
func EnvDuration(key string, value time.Duration) (time.Duration, error) {
	override, ok := os.LookupEnv(key)
	if !ok || override == "" {
		return value, nil
	}
	parsed, err := time.ParseDuration(override)
	if err != nil {
		return 0, fmt.Errorf("env %s: %w", key, err)
	}
	return parsed, nil
}

func (c LoggerConf) Validate() error {
	switch c.Level {
	case "error", "warn", "info", "debug":
		return nil
	default:
		return fmt.Errorf("unsupported logger level %q", c.Level)
	}
}

func (c StorageConf) Validate() error {
	switch c.Type {
	case StorageTypeMemory:
		return nil
	case StorageTypeSQL:
		if c.DSN == "" {
			return fmt.Errorf("storage dsn is required for sql storage")
		}
		return nil
	default:
		return fmt.Errorf("unsupported storage type %q", c.Type)
	}
}

func (c RabbitConf) Validate() error {
	if c.URL == "" {
		return fmt.Errorf("rabbit url is required")
	}
	if c.Exchange == "" {
		return fmt.Errorf("rabbit exchange is required")
	}
	if c.Queue == "" {
		return fmt.Errorf("rabbit queue is required")
	}
	if c.Prefetch < 0 {
		return fmt.Errorf("rabbit prefetch must not be negative")
	}
	return nil
}
