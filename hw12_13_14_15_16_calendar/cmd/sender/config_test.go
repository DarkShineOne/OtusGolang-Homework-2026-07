package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const senderConfigYAML = `
logger:
  level: info
  file:

rabbit:
  url: amqp://rabbit:password@localhost:5672/
  exchange: calendar
  queue: calendar_notifications
  routing_key: notify
  prefetch: 10

status:
  exchange: calendar
  queue: calendar_notification_statuses
  routing_key: notify.status
`

func writeSenderConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sender_config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func TestSenderConfig(t *testing.T) {
	cfg, err := NewConfig(writeSenderConfig(t, senderConfigYAML))
	require.NoError(t, err)
	require.Equal(t, "calendar_notifications", cfg.Rabbit.Queue)
	require.Equal(t, "calendar_notification_statuses", cfg.Status.Queue)
	require.Equal(t, "notify.status", cfg.Status.RoutingKey)
}

func TestSenderConfigEnvOverrides(t *testing.T) {
	t.Setenv("SENDER_RABBIT_URL", "amqp://rabbit:password@rabbitmq:5672/")
	t.Setenv("SENDER_STATUS_QUEUE", "statuses_q")
	t.Setenv("SENDER_STATUS_ROUTING_KEY", "status.test")

	cfg, err := NewConfig(writeSenderConfig(t, senderConfigYAML))
	require.NoError(t, err)
	require.Equal(t, "amqp://rabbit:password@rabbitmq:5672/", cfg.Rabbit.URL)
	require.Equal(t, "statuses_q", cfg.Status.Queue)
	require.Equal(t, "status.test", cfg.Status.RoutingKey)
}

func TestSenderConfigValidation(t *testing.T) {
	tests := map[string]string{
		"missing status exchange": `
logger:
  level: info
rabbit:
  url: amqp://rabbit:password@localhost:5672/
  exchange: calendar
  queue: calendar_notifications
  routing_key: notify
status:
  queue: statuses_q
  routing_key: notify.status
`,
		"missing status queue": `
logger:
  level: info
rabbit:
  url: amqp://rabbit:password@localhost:5672/
  exchange: calendar
  queue: calendar_notifications
  routing_key: notify
status:
  exchange: calendar
  routing_key: notify.status
`,
		"missing status routing key": `
logger:
  level: info
rabbit:
  url: amqp://rabbit:password@localhost:5672/
  exchange: calendar
  queue: calendar_notifications
  routing_key: notify
status:
  exchange: calendar
  queue: statuses_q
`,
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := NewConfig(writeSenderConfig(t, content))
			require.Error(t, err)
		})
	}
}
