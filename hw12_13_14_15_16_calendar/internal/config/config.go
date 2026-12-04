package config

import (
	"fmt"
	"os"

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
