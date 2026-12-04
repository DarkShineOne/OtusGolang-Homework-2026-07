package queue

import (
	"context"
	"encoding/json"
	"time"
)

type Notification struct {
	EventID  string    `json:"event_id"`
	Title    string    `json:"title"`
	StartsAt time.Time `json:"starts_at"`
	UserID   string    `json:"user_id"`
}

type Producer interface {
	Publish(ctx context.Context, notification Notification) error
	Close() error
}

type Handler func(ctx context.Context, notification Notification) error

type Consumer interface {
	Consume(ctx context.Context, handler Handler) error
	Close() error
}

func Marshal(notification Notification) ([]byte, error) {
	data, err := json.Marshal(notification)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func Unmarshal(data []byte) (Notification, error) {
	var notification Notification
	if err := json.Unmarshal(data, &notification); err != nil {
		return Notification{}, err
	}
	return notification, nil
}
