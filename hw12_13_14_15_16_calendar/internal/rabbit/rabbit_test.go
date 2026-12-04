package rabbit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewValidatesTopology(t *testing.T) {
	_, err := New(Config{URL: "amqp://localhost:5672/", Queue: "q"})
	require.ErrorContains(t, err, "exchange and queue are required")

	_, err = New(Config{URL: "amqp://localhost:5672/", Exchange: "ex"})
	require.ErrorContains(t, err, "exchange and queue are required")
}
