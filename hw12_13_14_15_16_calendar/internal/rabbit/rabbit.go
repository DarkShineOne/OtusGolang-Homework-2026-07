package rabbit

import (
	"context"
	"fmt"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/queue"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Config struct {
	URL        string `yaml:"url"`
	Exchange   string `yaml:"exchange"`
	Queue      string `yaml:"queue"`
	RoutingKey string `yaml:"routing_key"`
	Prefetch   int    `yaml:"prefetch"`
}

type AMQP struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	cfg     Config
}

func New(cfg Config) (*AMQP, error) {
	if cfg.Exchange == "" || cfg.Queue == "" {
		return nil, fmt.Errorf("rabbit: exchange and queue are required")
	}

	conn, err := amqp.Dial(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("rabbit: dial: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("rabbit: open channel: %w", err)
	}

	if cfg.Prefetch > 0 {
		if err := channel.Qos(cfg.Prefetch, 0, false); err != nil {
			_ = channel.Close()
			_ = conn.Close()
			return nil, fmt.Errorf("rabbit: qos: %w", err)
		}
	}

	if err := declareTopology(channel, cfg); err != nil {
		_ = channel.Close()
		_ = conn.Close()
		return nil, err
	}

	return &AMQP{conn: conn, channel: channel, cfg: cfg}, nil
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

	return a.channel.PublishWithContext(ctx,
		a.cfg.Exchange, a.cfg.RoutingKey, false, false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		},
	)
}

func (a *AMQP) Consume(ctx context.Context, handler queue.Handler) error {
	deliveries, err := a.channel.Consume(
		a.cfg.Queue, "", false, false, false, false, nil,
	)
	if err != nil {
		return fmt.Errorf("rabbit: start consume: %w", err)
	}

	cancel := make(chan struct{})
	go func() {
		<-ctx.Done()
		close(cancel)
	}()

	for {
		select {
		case <-ctx.Done():
			return nil
		case delivery, ok := <-deliveries:
			if !ok {
				return fmt.Errorf("rabbit: delivery channel closed")
			}

			notification, err := queue.Unmarshal(delivery.Body)
			if err != nil {
				_ = delivery.Nack(false, false)
				continue
			}

			if err := handler(ctx, notification); err != nil {
				_ = delivery.Nack(false, true)
				continue
			}

			if err := delivery.Ack(false); err != nil {
				return fmt.Errorf("rabbit: ack: %w", err)
			}
		}
	}
}

func (a *AMQP) Close() error {
	if a.channel != nil {
		if err := a.channel.Close(); err != nil {
			return fmt.Errorf("rabbit: close channel: %w", err)
		}
	}
	if a.conn != nil {
		if err := a.conn.Close(); err != nil {
			return fmt.Errorf("rabbit: close connection: %w", err)
		}
	}
	return nil
}
