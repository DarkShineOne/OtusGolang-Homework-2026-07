package sender

import (
	"context"
	"time"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/queue"
)

type Logger interface {
	Info(msg string)
	Error(msg string)
}

type Sender struct {
	consumer queue.Consumer
	logger   Logger
}

func New(consumer queue.Consumer, logger Logger) *Sender {
	return &Sender{consumer: consumer, logger: logger}
}

func (s *Sender) Run(ctx context.Context) error {
	return s.consumer.Consume(ctx, s.handle)
}

func (s *Sender) handle(_ context.Context, n queue.Notification) error {
	s.logger.Info("sender: notify " + n.UserID + " about " +
		n.EventID + " (" + n.Title + ") at " +
		n.StartsAt.Format(time.RFC3339))
	return nil
}
