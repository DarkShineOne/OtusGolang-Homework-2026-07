package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoggerValidate(t *testing.T) {
	require.NoError(t, LoggerConf{Level: "info"}.Validate())
	require.NoError(t, LoggerConf{Level: "debug", File: "logs/x.log"}.Validate())
	require.ErrorContains(t, LoggerConf{Level: "trace"}.Validate(), "unsupported logger level")
}

func TestStorageValidate(t *testing.T) {
	require.NoError(t, StorageConf{Type: StorageTypeMemory}.Validate())
	require.NoError(t, StorageConf{Type: StorageTypeSQL, DSN: "postgres://x"}.Validate())
	require.ErrorContains(t, StorageConf{Type: StorageTypeSQL}.Validate(), "dsn is required")
	require.ErrorContains(t, StorageConf{Type: "mongo"}.Validate(), "unsupported storage type")
}

func TestRabbitValidate(t *testing.T) {
	ok := RabbitConf{URL: "amqp://localhost", Exchange: "ex", Queue: "q"}
	require.NoError(t, ok.Validate())
	require.ErrorContains(t, RabbitConf{Exchange: "ex", Queue: "q"}.Validate(), "url is required")
	require.ErrorContains(t, RabbitConf{URL: "amqp://localhost", Queue: "q"}.Validate(), "exchange is required")
	require.ErrorContains(t, RabbitConf{URL: "amqp://localhost", Exchange: "ex"}.Validate(), "queue is required")
	invalidPrefetch := RabbitConf{
		URL: "amqp://localhost", Exchange: "ex", Queue: "q", Prefetch: -1,
	}
	require.ErrorContains(t, invalidPrefetch.Validate(), "prefetch")
}
