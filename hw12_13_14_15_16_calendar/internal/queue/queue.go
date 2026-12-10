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

// NotificationStatusSent reports that a notification was handed to the user.
const NotificationStatusSent = "sent"

// NotificationStatus is a delivery report published by the sender once a
// notification has been processed.
type NotificationStatus struct {
	EventID string    `json:"event_id"`
	UserID  string    `json:"user_id"`
	Title   string    `json:"title"`
	Status  string    `json:"status"`
	SentAt  time.Time `json:"sent_at"`
}

type StatusHandler func(ctx context.Context, status NotificationStatus) error

type StatusProducer interface {
	PublishStatus(ctx context.Context, status NotificationStatus) error
	Close() error
}

type StatusConsumer interface {
	ConsumeStatuses(ctx context.Context, handler StatusHandler) error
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

func MarshalStatus(status NotificationStatus) ([]byte, error) {
	data, err := json.Marshal(status)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func UnmarshalStatus(data []byte) (NotificationStatus, error) {
	var status NotificationStatus
	if err := json.Unmarshal(data, &status); err != nil {
		return NotificationStatus{}, err
	}
	return status, nil
}
