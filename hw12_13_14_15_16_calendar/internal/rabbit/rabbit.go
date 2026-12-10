package rabbit

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/queue"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	publishConfirmTimeout = 5 * time.Second
	maxPublishAttempts    = 3
	initialReconnectDelay = 500 * time.Millisecond
	maxReconnectDelay     = 5 * time.Second
)

var publishRetryDelays = [...]time.Duration{500 * time.Millisecond, time.Second}

type Config struct {
	URL        string `yaml:"url"`
	Exchange   string `yaml:"exchange"`
	Queue      string `yaml:"queue"`
	RoutingKey string `yaml:"routing_key"`
	Prefetch   int    `yaml:"prefetch"`
}

type AMQP struct {
	cfg Config

	mu      sync.Mutex
	conn    *amqp.Connection
	channel *amqp.Channel
	closed  bool
	done    chan struct{}
}

func New(cfg Config) (*AMQP, error) {
	if cfg.Exchange == "" || cfg.Queue == "" {
		return nil, fmt.Errorf("rabbit: exchange and queue are required")
	}

	client := &AMQP{cfg: cfg, done: make(chan struct{})}
	if _, err := client.getChannel(context.Background()); err != nil {
		return nil, err
	}
	return client, nil
}

func (a *AMQP) getChannel(ctx context.Context) (*amqp.Channel, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if a.closed {
		return nil, amqp.ErrClosed
	}
	if a.conn != nil && !a.conn.IsClosed() && a.channel != nil && !a.channel.IsClosed() {
		return a.channel, nil
	}
	return a.connectLocked()
}

func (a *AMQP) connectLocked() (*amqp.Channel, error) {
	_ = a.closeResourcesLocked()

	conn, err := amqp.Dial(a.cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("rabbit: dial: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("rabbit: open channel: %w", err)
	}

	if a.cfg.Prefetch > 0 {
		if err := channel.Qos(a.cfg.Prefetch, 0, false); err != nil {
			_ = closeAMQP(conn, channel)
			return nil, fmt.Errorf("rabbit: qos: %w", err)
		}
	}

	if err := declareTopology(channel, a.cfg); err != nil {
		_ = closeAMQP(conn, channel)
		return nil, err
	}
	if err := channel.Confirm(false); err != nil {
		_ = closeAMQP(conn, channel)
		return nil, fmt.Errorf("rabbit: enable publisher confirms: %w", err)
	}

	a.conn = conn
	a.channel = channel
	return channel, nil
}

func declareTopology(channel *amqp.Channel, cfg Config) error {
	if err := channel.ExchangeDeclare(
		cfg.Exchange, amqp.ExchangeDirect, true, false, false, false, nil,
	); err != nil {
		return fmt.Errorf("rabbit: declare exchange: %w", err)
	}

	if _, err := channel.QueueDeclare(
		cfg.Queue, true, false, false, false, nil,
	); err != nil {
		return fmt.Errorf("rabbit: declare queue: %w", err)
	}

	if err := channel.QueueBind(cfg.Queue, cfg.RoutingKey, cfg.Exchange, false, nil); err != nil {
		return fmt.Errorf("rabbit: bind queue: %w", err)
	}

	return nil
}

func (a *AMQP) Publish(ctx context.Context, notification queue.Notification) error {
	body, err := queue.Marshal(notification)
	if err != nil {
		return fmt.Errorf("rabbit: marshal notification: %w", err)
	}
	return a.publish(ctx, body)
}

func (a *AMQP) PublishStatus(ctx context.Context, status queue.NotificationStatus) error {
	body, err := queue.MarshalStatus(status)
	if err != nil {
		return fmt.Errorf("rabbit: marshal notification status: %w", err)
	}
	return a.publish(ctx, body)
}

func (a *AMQP) publish(ctx context.Context, body []byte) error {
	var lastErr error

	for attempt := 0; attempt < maxPublishAttempts; attempt++ {
		if attempt > 0 {
			if err := waitForRetry(ctx, a.done, publishRetryDelays[attempt-1]); err != nil {
				return fmt.Errorf("rabbit: publish: %w", err)
			}
		}

		channel, publishErr := a.getChannel(ctx)
		if publishErr == nil {
			publishErr = publishConfirmed(ctx, channel, a.cfg, body)
		}
		if publishErr == nil {
			return nil
		}
		if ctx.Err() != nil {
			return fmt.Errorf("rabbit: publish: %w", ctx.Err())
		}
		if a.isClosed() {
			return fmt.Errorf("rabbit: publish: %w", amqp.ErrClosed)
		}
		if channel != nil {
			a.invalidate(channel)
		}
		lastErr = publishErr
	}

	return fmt.Errorf("rabbit: publish: %w", lastErr)
}

func publishConfirmed(ctx context.Context, channel *amqp.Channel, cfg Config, body []byte) error {
	confirmCtx, cancel := context.WithTimeout(ctx, publishConfirmTimeout)
	defer cancel()

	confirmation, err := channel.PublishWithDeferredConfirmWithContext(
		confirmCtx, cfg.Exchange, cfg.RoutingKey, false, false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		},
	)
	if err != nil {
		return fmt.Errorf("rabbit: publish: %w", err)
	}
	if confirmation == nil {
		return errors.New("rabbit: publisher confirms are not enabled")
	}

	confirmed, err := confirmation.WaitContext(confirmCtx)
	if err != nil {
		return fmt.Errorf("rabbit: wait for publish confirmation: %w", err)
	}
	if !confirmed {
		return errors.New("rabbit: publish was negatively acknowledged")
	}
	return nil
}

func (a *AMQP) Consume(ctx context.Context, handler queue.Handler) error {
	return consume(a, ctx, queue.Unmarshal, handler)
}

func (a *AMQP) ConsumeStatuses(ctx context.Context, handler queue.StatusHandler) error {
	return consume(a, ctx, queue.UnmarshalStatus, handler)
}

func consume[T any](
	client *AMQP,
	ctx context.Context,
	decode func([]byte) (T, error),
	handler func(context.Context, T) error,
) error {
	reconnectDelay := initialReconnectDelay

	for ctx.Err() == nil {
		channel, err := client.getChannel(ctx)
		if err == nil {
			var deliveries <-chan amqp.Delivery
			deliveries, err = channel.Consume(
				client.cfg.Queue, "", false, false, false, false, nil,
			)
			if err == nil {
				reconnectDelay = initialReconnectDelay
				err = consumeDeliveries(ctx, deliveries, decode, handler)
			}
		}

		if err == nil {
			return nil
		}
		if client.isClosed() {
			return fmt.Errorf("rabbit: consume: %w", amqp.ErrClosed)
		}
		if channel != nil {
			client.invalidate(channel)
		}
		if err := waitForRetry(ctx, client.done, reconnectDelay); err != nil {
			if ctx.Err() == nil {
				return fmt.Errorf("rabbit: consume: %w", err)
			}
			break
		}
		reconnectDelay = min(reconnectDelay*2, maxReconnectDelay)
	}
	return nil
}

func consumeDeliveries[T any](
	ctx context.Context,
	deliveries <-chan amqp.Delivery,
	decode func([]byte) (T, error),
	handler func(context.Context, T) error,
) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case delivery, ok := <-deliveries:
			if !ok {
				return errors.New("rabbit: delivery channel closed")
			}

			message, err := decode(delivery.Body)
			if err != nil {
				_ = delivery.Nack(false, false)
				continue
			}

			if err := handler(ctx, message); err != nil {
				_ = delivery.Nack(false, true)
				continue
			}

			if err := delivery.Ack(false); err != nil {
				return fmt.Errorf("rabbit: ack: %w", err)
			}
		}
	}
}

func waitForRetry(ctx context.Context, done <-chan struct{}, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return amqp.ErrClosed
	case <-timer.C:
		return nil
	}
}

func (a *AMQP) invalidate(channel *amqp.Channel) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.channel == channel {
		_ = a.closeResourcesLocked()
	}
}

func (a *AMQP) isClosed() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.closed
}

func (a *AMQP) closeResourcesLocked() error {
	err := closeAMQP(a.conn, a.channel)
	a.conn = nil
	a.channel = nil
	return err
}

func closeAMQP(conn *amqp.Connection, channel *amqp.Channel) error {
	var channelErr error
	if channel != nil && !channel.IsClosed() {
		if err := channel.Close(); err != nil {
			channelErr = fmt.Errorf("rabbit: close channel: %w", err)
		}
	}

	var connErr error
	if conn != nil && !conn.IsClosed() {
		if err := conn.Close(); err != nil {
			connErr = fmt.Errorf("rabbit: close connection: %w", err)
		}
	}
	return errors.Join(channelErr, connErr)
}

func (a *AMQP) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.closed {
		return nil
	}
	a.closed = true
	close(a.done)
	return a.closeResourcesLocked()
}
