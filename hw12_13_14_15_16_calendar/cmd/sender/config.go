package main

import (
	"fmt"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/config"
)

type Config struct {
	Logger config.LoggerConf `yaml:"logger"`
	Rabbit config.RabbitConf `yaml:"rabbit"`
	Status StatusConf        `yaml:"status"`
}

type StatusConf struct {
	Exchange   string `yaml:"exchange"`
	Queue      string `yaml:"queue"`
	RoutingKey string `yaml:"routing_key"`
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
	c.Logger.Level = config.EnvString("SENDER_LOGGER_LEVEL", c.Logger.Level)
	c.Logger.File = config.EnvString("SENDER_LOG_FILE", c.Logger.File)
	c.Rabbit.URL = config.EnvString("SENDER_RABBIT_URL", c.Rabbit.URL)
	c.Status.Exchange = config.EnvString("SENDER_STATUS_EXCHANGE", c.Status.Exchange)
	c.Status.Queue = config.EnvString("SENDER_STATUS_QUEUE", c.Status.Queue)
	c.Status.RoutingKey = config.EnvString("SENDER_STATUS_ROUTING_KEY", c.Status.RoutingKey)
	return nil
}

func (c Config) validate() error {
	if err := c.Logger.Validate(); err != nil {
		return err
	}
	if err := c.Rabbit.Validate(); err != nil {
		return err
	}
	switch {
	case c.Status.Exchange == "":
		return fmt.Errorf("status exchange is required")
	case c.Status.Queue == "":
		return fmt.Errorf("status queue is required")
	case c.Status.RoutingKey == "":
		return fmt.Errorf("status routing key is required")
	}
	return nil
}