package sender

import (
	"context"
	"time"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/queue"
)

const publishStatusTimeout = 10 * time.Second

type Logger interface {
	Info(msg string)
	Error(msg string)
}

type Sender struct {
	consumer queue.Consumer
	status   queue.StatusProducer
	logger   Logger
}

func New(consumer queue.Consumer, status queue.StatusProducer, logger Logger) *Sender {
	return &Sender{consumer: consumer, status: status, logger: logger}
}

func (s *Sender) Run(ctx context.Context) error {
	return s.consumer.Consume(ctx, s.handle)
}

func (s *Sender) handle(ctx context.Context, n queue.Notification) error {
	s.logger.Info("sender: notify " + n.UserID + " about " +
		n.EventID + " (" + n.Title + ") at " +
		n.StartsAt.Format(time.RFC3339))

	publishCtx, cancel := context.WithTimeout(ctx, publishStatusTimeout)
	defer cancel()

	status := queue.NotificationStatus{
		EventID: n.EventID,
		UserID:  n.UserID,
		Title:   n.Title,
		Status:  queue.NotificationStatusSent,
		SentAt:  time.Now().UTC(),
	}
	if err := s.status.PublishStatus(publishCtx, status); err != nil {
		s.logger.Error("sender: publish notification status: " + err.Error())
		return err
	}
	return nil
}
