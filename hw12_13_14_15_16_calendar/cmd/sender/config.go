package main

import (
	"fmt"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/config"
)

type Config struct {
	Logger config.LoggerConf `yaml:"logger"`
	Rabbit config.RabbitConf `yaml:"rabbit"`
}

func NewConfig(path string) (Config, error) {
	var cfg Config
	if err := config.Load(path, &cfg); err != nil {
		return Config{}, err
	}
	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("validate config: %w", err)
	}
	return cfg, nil
}

func (c Config) validate() error {
	if err := c.Logger.Validate(); err != nil {
		return err
	}
	return c.Rabbit.Validate()
}
