package scheduler

import (
	"context"
	"strconv"
	"time"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/queue"
	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/storage"
)

type EventStore interface {
	ListEventsToNotify(ctx context.Context, now time.Time) ([]storage.Event, error)
	MarkEventNotified(ctx context.Context, id string) error
	DeleteEventsStartedBefore(ctx context.Context, cutoff time.Time) (int64, error)
}

type Logger interface {
	Info(msg string)
	Warn(msg string)
	Error(msg string)
}

type Scheduler struct {
	store     EventStore
	producer  queue.Producer
	logger    Logger
	interval  time.Duration
	retention time.Duration
}

func New(
	store EventStore,
	producer queue.Producer,
	logger Logger,
	interval, retention time.Duration,
) *Scheduler {
	return &Scheduler{
		store:     store,
		producer:  producer,
		logger:    logger,
		interval:  interval,
		retention: retention,
	}
}

func (s *Scheduler) Run(ctx context.Context) error {
	s.pass(ctx, time.Now())

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			s.pass(ctx, time.Now())
		}
	}
}

func (s *Scheduler) pass(ctx context.Context, now time.Time) {
	s.notify(ctx, now)
	s.cleanup(ctx, now)
}

func (s *Scheduler) notify(ctx context.Context, now time.Time) {
	events, err := s.store.ListEventsToNotify(ctx, now)
	if err != nil {
		s.logger.Error("scheduler: list events to notify: " + err.Error())
		return
	}

	for _, event := range events {
		notification := queue.Notification{
			EventID:  event.ID,
			Title:    event.Title,
			StartsAt: event.StartsAt,
			UserID:   event.UserID,
		}

		if err := s.producer.Publish(ctx, notification); err != nil {
			s.logger.Error("scheduler: publish notification for " + event.ID + ": " + err.Error())
			continue
		}

		if err := s.store.MarkEventNotified(ctx, event.ID); err != nil {
			s.logger.Error("scheduler: mark notified " + event.ID + ": " + err.Error())
			continue
		}

		s.logger.Info("scheduler: queued notification for event " + event.ID)
	}
}

func (s *Scheduler) cleanup(ctx context.Context, now time.Time) {
	deleted, err := s.store.DeleteEventsStartedBefore(ctx, now.Add(-s.retention))
	if err != nil {
		s.logger.Error("scheduler: cleanup old events: " + err.Error())
		return
	}
	if deleted > 0 {
		s.logger.Info("scheduler: deleted " + strconv.FormatInt(deleted, 10) + " stale events")
	}
}
