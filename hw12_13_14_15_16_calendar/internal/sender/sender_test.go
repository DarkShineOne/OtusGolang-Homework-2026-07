package sender

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/queue"
	"github.com/stretchr/testify/require"
)

type fakeConsumer struct {
	fn func(ctx context.Context, handler queue.Handler) error
}

func (c fakeConsumer) Consume(ctx context.Context, handler queue.Handler) error {
	return c.fn(ctx, handler)
}

func (c fakeConsumer) Close() error { return nil }

type fakeStatusProducer struct {
	published []queue.NotificationStatus
	err       error
}

func (p *fakeStatusProducer) PublishStatus(
	_ context.Context,
	status queue.NotificationStatus,
) error {
	if p.err != nil {
		return p.err
	}
	p.published = append(p.published, status)
	return nil
}

func (p *fakeStatusProducer) Close() error { return nil }

type recordingLogger struct{ lines []string }

func (l *recordingLogger) Info(msg string) { l.lines = append(l.lines, msg) }
func (l *recordingLogger) Error(string)    {}

func notification() queue.Notification {
	return queue.Notification{
		EventID:  "e1",
		Title:    "Standup",
		StartsAt: time.Date(2026, time.November, 15, 12, 0, 0, 0, time.UTC),
		UserID:   "user-1",
	}
}

func TestSenderRunLogsNotification(t *testing.T) {
	logger := &recordingLogger{}
	producer := &fakeStatusProducer{}
	consumer := fakeConsumer{fn: func(ctx context.Context, handler queue.Handler) error {
		return handler(ctx, notification())
	}}

	require.NoError(t, New(consumer, producer, logger).Run(context.Background()))
	require.Len(t, logger.lines, 1)
	require.Contains(t, logger.lines[0], "user-1")
	require.Contains(t, logger.lines[0], "e1")
	require.Contains(t, logger.lines[0], "Standup")
}

func TestSenderPublishesNotificationStatus(t *testing.T) {
	logger := &recordingLogger{}
	producer := &fakeStatusProducer{}
	consumer := fakeConsumer{fn: func(ctx context.Context, handler queue.Handler) error {
		return handler(ctx, notification())
	}}

	require.NoError(t, New(consumer, producer, logger).Run(context.Background()))
	require.Len(t, producer.published, 1)

	status := producer.published[0]
	require.Equal(t, "e1", status.EventID)
	require.Equal(t, "user-1", status.UserID)
	require.Equal(t, "Standup", status.Title)
	require.Equal(t, queue.NotificationStatusSent, status.Status)
	require.WithinDuration(t, time.Now(), status.SentAt, time.Minute)
}

func TestSenderStatusErrorPropagates(t *testing.T) {
	logger := &recordingLogger{}
	producer := &fakeStatusProducer{err: errors.New("publish failed")}
	consumer := fakeConsumer{fn: func(ctx context.Context, handler queue.Handler) error {
		return handler(ctx, notification())
	}}

	err := New(consumer, producer, logger).Run(context.Background())
	require.ErrorContains(t, err, "publish failed")
}
