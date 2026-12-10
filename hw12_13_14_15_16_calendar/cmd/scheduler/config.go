package main

import (
	"fmt"
	"time"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/config"
	"gopkg.in/yaml.v3"
)

const defaultRetentionDays = 365

type Config struct {
	Logger        config.LoggerConf  `yaml:"logger"`
	Storage       config.StorageConf `yaml:"storage"`
	Rabbit        config.RabbitConf  `yaml:"rabbit"`
	Interval      Duration           `yaml:"interval"`
	RetentionDays int                `yaml:"retention_days"`
}

type Duration struct {
	time.Duration
}

func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	var raw string
	if err := value.Decode(&raw); err != nil {
		return err
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil {
		return fmt.Errorf("parse duration %q: %w", raw, err)
	}
	d.Duration = parsed
	return nil
}

func NewConfig(path string) (Config, error) {
	var cfg Config
	if err := config.Load(path, &cfg); err != nil {
		return Config{}, err
	}
	if err := cfg.applyEnv(); err != nil {
		return Config{}, fmt.Errorf("apply env: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("validate config: %w", err)
	}
	return cfg, nil
}

func (c *Config) applyEnv() error {
	c.Logger.Level = config.EnvString("SCHEDULER_LOGGER_LEVEL", c.Logger.Level)
	c.Logger.File = config.EnvString("SCHEDULER_LOG_FILE", c.Logger.File)
	c.Storage.Type = config.EnvString("SCHEDULER_STORAGE_TYPE", c.Storage.Type)
	c.Storage.DSN = config.EnvString("SCHEDULER_STORAGE_DSN", c.Storage.DSN)
	c.Rabbit.URL = config.EnvString("SCHEDULER_RABBIT_URL", c.Rabbit.URL)

	interval, err := config.EnvDuration("SCHEDULER_INTERVAL", c.Interval.Duration)
	if err != nil {
		return err
	}
	c.Interval.Duration = interval

	return nil
}

func (c Config) validate() error {
	if err := c.Logger.Validate(); err != nil {
		return err
	}
	if err := c.Storage.Validate(); err != nil {
		return err
	}
	if err := c.Rabbit.Validate(); err != nil {
		return err
	}
	if c.Interval.Duration <= 0 {
		return fmt.Errorf("interval must be positive")
	}
	return nil
}

func (c Config) Retention() time.Duration {
	days := c.RetentionDays
	if days <= 0 {
		days = defaultRetentionDays
	}
	return time.Duration(days) * 24 * time.Hour
}
