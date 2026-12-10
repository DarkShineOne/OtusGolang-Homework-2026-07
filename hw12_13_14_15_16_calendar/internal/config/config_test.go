package config

import (
	"testing"
	"time"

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

func TestEnvHelpers(t *testing.T) {
	t.Setenv("TEST_ENV_STRING", "override")
	t.Setenv("TEST_ENV_INT", "42")
	t.Setenv("TEST_ENV_DURATION", "15s")

	require.Equal(t, "fallback", EnvString("TEST_ENV_MISSING", "fallback"))
	require.Equal(t, "override", EnvString("TEST_ENV_STRING", "fallback"))

	value, err := EnvInt("TEST_ENV_INT", 1)
	require.NoError(t, err)
	require.Equal(t, 42, value)
	value, err = EnvInt("TEST_ENV_MISSING", 7)
	require.NoError(t, err)
	require.Equal(t, 7, value)

	duration, err := EnvDuration("TEST_ENV_DURATION", time.Second)
	require.NoError(t, err)
	require.Equal(t, 15*time.Second, duration)
	duration, err = EnvDuration("TEST_ENV_MISSING", time.Minute)
	require.NoError(t, err)
	require.Equal(t, time.Minute, duration)
}

func TestEnvHelpersInvalidValues(t *testing.T) {
	t.Setenv("TEST_ENV_INT", "not-a-number")
	t.Setenv("TEST_ENV_DURATION", "soon")

	_, err := EnvInt("TEST_ENV_INT", 1)
	require.ErrorContains(t, err, "TEST_ENV_INT")

	_, err = EnvDuration("TEST_ENV_DURATION", time.Second)
	require.ErrorContains(t, err, "TEST_ENV_DURATION")
}

func TestEnvStringEmptyOverride(t *testing.T) {
	t.Setenv("TEST_ENV_STRING", "")

	require.Equal(t, "", EnvString("TEST_ENV_STRING", "fallback"))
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
