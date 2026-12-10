package main

import (
	"fmt"
	"os"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/config"
	"gopkg.in/yaml.v3"
)

const (
	storageTypeMemory = "memory"
	storageTypeSQL    = "sql"
)

type Config struct {
	Logger  LoggerConf  `yaml:"logger"`
	HTTP    HTTPConf    `yaml:"http"`
	GRPC    GRPCConf    `yaml:"grpc"`
	Storage StorageConf `yaml:"storage"`
}

type LoggerConf struct {
	Level string `yaml:"level"`
	File  string `yaml:"file"`
}

type HTTPConf struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type GRPCConf struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type StorageConf struct {
	Type string `yaml:"type"`
	DSN  string `yaml:"dsn"`
}

func NewConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}

	if err := config.applyEnv(); err != nil {
		return Config{}, fmt.Errorf("apply env: %w", err)
	}

	if err := config.validate(); err != nil {
		return Config{}, fmt.Errorf("validate config: %w", err)
	}

	return config, nil
}

func (c *Config) applyEnv() error {
	c.Logger.Level = config.EnvString("CALENDAR_LOGGER_LEVEL", c.Logger.Level)
	c.Logger.File = config.EnvString("CALENDAR_LOG_FILE", c.Logger.File)
	c.HTTP.Host = config.EnvString("CALENDAR_HTTP_HOST", c.HTTP.Host)
	c.GRPC.Host = config.EnvString("CALENDAR_GRPC_HOST", c.GRPC.Host)
	c.Storage.Type = config.EnvString("CALENDAR_STORAGE_TYPE", c.Storage.Type)
	c.Storage.DSN = config.EnvString("CALENDAR_STORAGE_DSN", c.Storage.DSN)

	httpPort, err := config.EnvInt("CALENDAR_HTTP_PORT", c.HTTP.Port)
	if err != nil {
		return err
	}
	c.HTTP.Port = httpPort

	grpcPort, err := config.EnvInt("CALENDAR_GRPC_PORT", c.GRPC.Port)
	if err != nil {
		return err
	}
	c.GRPC.Port = grpcPort

	return nil
}

func (c Config) validate() error {
	switch c.Logger.Level {
	case "error", "warn", "info", "debug":
	default:
		return fmt.Errorf("unsupported logger level %q", c.Logger.Level)
	}

	if err := validateEndpoint("http", c.HTTP.Host, c.HTTP.Port); err != nil {
		return err
	}

	if err := validateEndpoint("grpc", c.GRPC.Host, c.GRPC.Port); err != nil {
		return err
	}

	switch c.Storage.Type {
	case storageTypeMemory:
	case storageTypeSQL:
		if c.Storage.DSN == "" {
			return fmt.Errorf("storage dsn is required for sql storage")
		}
	default:
		return fmt.Errorf("unsupported storage type %q", c.Storage.Type)
	}

	return nil
}

func validateEndpoint(name, host string, port int) error {
	if host == "" {
		return fmt.Errorf("%s host is required", name)
	}
	if port < 1 || port > 65535 {
		return fmt.Errorf("%s port must be between 1 and 65535", name)
	}
	return nil
}
