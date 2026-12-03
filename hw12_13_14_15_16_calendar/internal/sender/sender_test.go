package sender

import (
	"context"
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

type recordingLogger struct{ lines []string }

func (l *recordingLogger) Info(msg string) { l.lines = append(l.lines, msg) }
func (l *recordingLogger) Error(string)    {}

func TestSenderRunLogsNotification(t *testing.T) {
	logger := &recordingLogger{}
	consumer := fakeConsumer{fn: func(ctx context.Context, handler queue.Handler) error {
		return handler(ctx, queue.Notification{
			EventID:  "e1",
			Title:    "Standup",
			StartsAt: time.Date(2026, time.November, 15, 12, 0, 0, 0, time.UTC),
			UserID:   "user-1",
		})
	}}

	require.NoError(t, New(consumer, logger).Run(context.Background()))
	require.Len(t, logger.lines, 1)
	require.Contains(t, logger.lines[0], "user-1")
	require.Contains(t, logger.lines[0], "e1")
	require.Contains(t, logger.lines[0], "Standup")
}
