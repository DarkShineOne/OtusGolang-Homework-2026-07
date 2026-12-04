package scheduler

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/queue"
	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/storage"
	"github.com/stretchr/testify/require"
)

type fakeStore struct {
	toNotify    []storage.Event
	notifyErr   error
	marked      []string
	markErr     error
	cutoff      time.Time
	deletedRet  int64
	deletedCall bool
}

func (f *fakeStore) ListEventsToNotify(context.Context, time.Time) ([]storage.Event, error) {
	return f.toNotify, f.notifyErr
}

func (f *fakeStore) MarkEventNotified(_ context.Context, id string) error {
	if f.markErr != nil {
		return f.markErr
	}
	f.marked = append(f.marked, id)
	return nil
}

func (f *fakeStore) DeleteEventsStartedBefore(_ context.Context, cutoff time.Time) (int64, error) {
	f.deletedCall = true
	f.cutoff = cutoff
	return f.deletedRet, nil
}

type fakeProducer struct {
	published []queue.Notification
	err       error
}

func (p *fakeProducer) Publish(_ context.Context, n queue.Notification) error {
	if p.err != nil {
		return p.err
	}
	p.published = append(p.published, n)
	return nil
}

func (p *fakeProducer) Close() error { return nil }

type discardLogger struct{}

func (discardLogger) Info(string)  {}
func (discardLogger) Warn(string)  {}
func (discardLogger) Error(string) {}

func TestPassQueuesAndMarks(t *testing.T) {
	now := time.Date(2026, time.November, 15, 12, 0, 0, 0, time.UTC)
	store := &fakeStore{
		toNotify:   []storage.Event{{ID: "e1", Title: "t", StartsAt: now, UserID: "u1"}},
		deletedRet: 2,
	}
	producer := &fakeProducer{}

	s := New(store, producer, discardLogger{}, time.Minute, 365*24*time.Hour)
	s.pass(context.Background(), now)

	require.Len(t, producer.published, 1)
	require.Equal(t, "e1", producer.published[0].EventID)
	require.Equal(t, []string{"e1"}, store.marked)
	require.True(t, store.deletedCall)
	require.True(t, store.cutoff.Equal(now.Add(-365*24*time.Hour)))
}

func TestPassSkipsMarkOnPublishError(t *testing.T) {
	store := &fakeStore{toNotify: []storage.Event{{ID: "e1"}}}
	producer := &fakeProducer{err: errors.New("boom")}

	s := New(store, producer, discardLogger{}, time.Minute, time.Hour)
	s.pass(context.Background(), time.Now())

	require.Empty(t, store.marked)
}

func TestRunStopsOnContextCancel(t *testing.T) {
	store := &fakeStore{}
	producer := &fakeProducer{}
	s := New(store, producer, discardLogger{}, 10*time.Millisecond, time.Hour)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()

	time.Sleep(30 * time.Millisecond)
	cancel()

	require.NoError(t, <-done)
}
