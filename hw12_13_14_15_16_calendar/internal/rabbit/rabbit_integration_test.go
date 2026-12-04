package rabbit

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/queue"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/require"
)

func TestRabbitIntegrationPublishConsume(t *testing.T) {
	cfg := integrationConfig(t)
	t.Cleanup(func() { cleanupTopology(t, cfg) })
	producer := newIntegrationClient(t, cfg)
	consumer := newIntegrationClient(t, cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	received := make(chan queue.Notification, 1)
	consumeErrors := make(chan error, 1)
	go func() {
		consumeErrors <- consumer.Consume(ctx, func(_ context.Context, notification queue.Notification) error {
			received <- notification
			return nil
		})
	}()

	expected := integrationNotification("first")
	require.NoError(t, producer.Publish(ctx, expected))
	require.Equal(t, expected, waitNotification(ctx, t, received))

	cancel()
	require.NoError(t, <-consumeErrors)
}

func TestRabbitIntegrationPublishReconnect(t *testing.T) {
	cfg := integrationConfig(t)
	t.Cleanup(func() { cleanupTopology(t, cfg) })
	client := newIntegrationClient(t, cfg)

	client.mu.Lock()
	channel := client.channel
	client.mu.Unlock()
	require.NoError(t, channel.Close())

	expected := integrationNotification("after-reconnect")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	require.NoError(t, client.Publish(ctx, expected))

	conn, err := amqp.Dial(cfg.URL)
	require.NoError(t, err)
	defer conn.Close()
	readChannel, err := conn.Channel()
	require.NoError(t, err)
	defer readChannel.Close()

	delivery, ok, err := readChannel.Get(cfg.Queue, false)
	require.NoError(t, err)
	require.True(t, ok)
	actual, err := queue.Unmarshal(delivery.Body)
	require.NoError(t, err)
	require.Equal(t, expected, actual)
	require.NoError(t, delivery.Ack(false))
}

func TestRabbitIntegrationConsumeReconnect(t *testing.T) {
	cfg := integrationConfig(t)
	t.Cleanup(func() { cleanupTopology(t, cfg) })
	producer := newIntegrationClient(t, cfg)
	consumer := newIntegrationClient(t, cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	received := make(chan queue.Notification, 2)
	consumeErrors := make(chan error, 1)
	go func() {
		consumeErrors <- consumer.Consume(ctx, func(_ context.Context, notification queue.Notification) error {
			received <- notification
			return nil
		})
	}()

	first := integrationNotification("before-reconnect")
	require.NoError(t, producer.Publish(ctx, first))
	require.Equal(t, first, waitNotification(ctx, t, received))

	consumer.mu.Lock()
	channel := consumer.channel
	consumer.mu.Unlock()
	require.NoError(t, channel.Close())

	second := integrationNotification("after-reconnect")
	require.NoError(t, producer.Publish(ctx, second))
	require.Equal(t, second, waitNotification(ctx, t, received))

	cancel()
	require.NoError(t, <-consumeErrors)
}

func integrationConfig(t *testing.T) Config {
	t.Helper()

	url := os.Getenv("CALENDAR_TEST_AMQP_URL")
	if url == "" {
		t.Skip("CALENDAR_TEST_AMQP_URL is not set")
	}

	suffix := time.Now().UnixNano()
	return Config{
		URL:        url,
		Exchange:   fmt.Sprintf("calendar_test_exchange_%d", suffix),
		Queue:      fmt.Sprintf("calendar_test_queue_%d", suffix),
		RoutingKey: "notify",
		Prefetch:   1,
	}
}

func newIntegrationClient(t *testing.T, cfg Config) *AMQP {
	t.Helper()

	client, err := New(cfg)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, client.Close()) })
	return client
}

func integrationNotification(id string) queue.Notification {
	return queue.Notification{
		EventID:  id,
		Title:    "integration",
		StartsAt: time.Date(2026, time.December, 3, 12, 0, 0, 0, time.UTC),
		UserID:   "integration-user",
	}
}

func waitNotification(
	ctx context.Context,
	t *testing.T,
	received <-chan queue.Notification,
) queue.Notification {
	t.Helper()

	select {
	case notification := <-received:
		return notification
	case <-ctx.Done():
		require.NoError(t, ctx.Err())
		return queue.Notification{}
	}
}

func cleanupTopology(t *testing.T, cfg Config) {
	t.Helper()

	conn, err := amqp.Dial(cfg.URL)
	require.NoError(t, err)
	defer conn.Close()
	channel, err := conn.Channel()
	require.NoError(t, err)
	defer channel.Close()

	_, err = channel.QueueDelete(cfg.Queue, false, false, false)
	require.NoError(t, err)
	require.NoError(t, channel.ExchangeDelete(cfg.Exchange, false, false))
}
