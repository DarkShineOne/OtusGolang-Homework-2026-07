package logger

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoggerFiltersLevels(t *testing.T) {
	var output bytes.Buffer
	logg, err := New("warn", &output)
	require.NoError(t, err)

	logg.Debug("debug message")
	logg.Info("info message")
	logg.Warn("warn message")
	logg.Error("error message")

	result := output.String()
	require.NotContains(t, result, "debug message")
	require.NotContains(t, result, "info message")
	require.Contains(t, result, "WARN")
	require.Contains(t, result, "ERROR")
}

func TestLoggerDebugLevel(t *testing.T) {
	var output bytes.Buffer
	logg, err := New("DEBUG", &output)
	require.NoError(t, err)
	logg.Debug("visible")
	require.Contains(t, output.String(), "DEBUG visible")
}

func TestLoggerInvalidLevel(t *testing.T) {
	_, err := New("verbose", &bytes.Buffer{})
	require.Error(t, err)
}

func TestOutputStdoutWhenEmpty(t *testing.T) {
	w, closeFn, err := Output("")
	require.NoError(t, err)
	require.Equal(t, os.Stdout, w)
	require.NoError(t, closeFn())
}

func TestOutputCreatesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "out.log")
	w, closeFn, err := Output(path)
	require.NoError(t, err)
	_, err = w.Write([]byte("hello\n"))
	require.NoError(t, err)
	require.NoError(t, closeFn())

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "hello\n", string(data))
}
