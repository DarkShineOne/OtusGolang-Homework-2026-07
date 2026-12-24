package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const schedulerConfigYAML = `
logger:
  level: info
  file:

storage:
  type: sql
  dsn: postgres://local:local@127.0.0.1:5432/calendar?sslmode=disable

rabbit:
  url: amqp://rabbit:password@localhost:5672/
  exchange: calendar
  queue: calendar_notifications
  routing_key: notify
  prefetch: 10

interval: 15s
retention_days: 365
`

func writeSchedulerConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "scheduler_config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func TestSchedulerConfig(t *testing.T) {
	cfg, err := NewConfig(writeSchedulerConfig(t, schedulerConfigYAML))
	require.NoError(t, err)
	require.Equal(t, 15*time.Second, cfg.Interval.Duration)
	require.Equal(t, 365*24*time.Hour, cfg.Retention())
}

func TestSchedulerConfigEnvOverrides(t *testing.T) {
	t.Setenv("SCHEDULER_LOG_FILE", "logs/scheduler.log")
	t.Setenv("SCHEDULER_STORAGE_DSN",
		"postgres://calendar:calendar@postgres:5432/calendar?sslmode=disable")
	t.Setenv("SCHEDULER_RABBIT_URL", "amqp://rabbit:password@rabbitmq:5672/")
	t.Setenv("SCHEDULER_INTERVAL", "1s")

	cfg, err := NewConfig(writeSchedulerConfig(t, schedulerConfigYAML))
	require.NoError(t, err)
	require.Equal(t, "logs/scheduler.log", cfg.Logger.File)
	require.Equal(t,
		"postgres://calendar:calendar@postgres:5432/calendar?sslmode=disable",
		cfg.Storage.DSN)
	require.Equal(t, "amqp://rabbit:password@rabbitmq:5672/", cfg.Rabbit.URL)
	require.Equal(t, time.Second, cfg.Interval.Duration)
}

func TestSchedulerConfigEnvInvalid(t *testing.T) {
	t.Setenv("SCHEDULER_INTERVAL", "soon")

	_, err := NewConfig(writeSchedulerConfig(t, schedulerConfigYAML))
	require.ErrorContains(t, err, "SCHEDULER_INTERVAL")
}
