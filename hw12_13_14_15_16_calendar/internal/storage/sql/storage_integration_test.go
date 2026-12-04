package sqlstorage

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestPostgresIntegration(t *testing.T) {
	dsn := os.Getenv("CALENDAR_TEST_DSN")
	if dsn == "" {
		t.Skip("CALENDAR_TEST_DSN is not set")
	}

	ctx := context.Background()
	store, err := New(dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = store.Close(context.Background())
	})
	require.NoError(t, store.Connect(ctx))
	applySchema(ctx, t, store.db)

	suffix := time.Now().UnixNano()
	start := time.Now().UTC().Truncate(time.Second).Add(24 * time.Hour)
	first := storage.Event{
		ID:           fmt.Sprintf("integration-%d-1", suffix),
		Title:        "first",
		StartsAt:     start,
		Duration:     time.Hour,
		Description:  "integration test",
		UserID:       fmt.Sprintf("integration-user-%d", suffix),
		NotifyBefore: 15 * time.Minute,
	}
	second := first
	second.ID = fmt.Sprintf("integration-%d-2", suffix)
	second.Title = "second"
	second.StartsAt = start.Add(time.Hour)
	t.Cleanup(func() {
		_ = store.DeleteEvent(context.Background(), first.ID)
		_ = store.DeleteEvent(context.Background(), second.ID)
	})

	require.NoError(t, store.CreateEvent(ctx, first))
	require.NoError(t, store.CreateEvent(ctx, second))
	conflicting := first
	conflicting.ID = fmt.Sprintf("integration-%d-3", suffix)
	conflicting.StartsAt = start.Add(30 * time.Minute)
	require.ErrorIs(t, store.CreateEvent(ctx, conflicting), storage.ErrDateBusy)

	first.Title = "updated"
	require.NoError(t, store.UpdateEvent(ctx, first))
	events, err := store.ListEvents(ctx, start, start.AddDate(0, 0, 1))
	require.NoError(t, err)
	require.Len(t, events, 2)
	require.Equal(t, "updated", events[0].Title)
	require.Equal(t, second.ID, events[1].ID)

	require.NoError(t, store.DeleteEvent(ctx, first.ID))
	require.ErrorIs(t, store.DeleteEvent(ctx, first.ID), storage.ErrEventNotFound)
}

func TestPostgresIntegrationNotifyAndCleanup(t *testing.T) {
	dsn := os.Getenv("CALENDAR_TEST_DSN")
	if dsn == "" {
		t.Skip("CALENDAR_TEST_DSN is not set")
	}

	ctx := context.Background()
	store, err := New(dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = store.Close(context.Background())
	})
	require.NoError(t, store.Connect(ctx))
	applySchema(ctx, t, store.db)

	suffix := time.Now().UnixNano()
	user := fmt.Sprintf("notify-user-%d", suffix)
	now := time.Now().UTC().Truncate(time.Second)
	start := now.Add(10 * time.Minute)

	due := storage.Event{
		ID:           fmt.Sprintf("notify-%d-due", suffix),
		Title:        "due",
		StartsAt:     start,
		Duration:     time.Hour,
		UserID:       user,
		NotifyBefore: 30 * time.Minute,
		Notify:       true,
	}
	overdue := due
	overdue.ID = fmt.Sprintf("notify-%d-overdue", suffix)
	overdue.StartsAt = now.Add(-time.Hour)
	overdue.NotifyBefore = 5 * time.Minute
	old := storage.Event{
		ID:       fmt.Sprintf("notify-%d-old", suffix),
		Title:    "old",
		StartsAt: now.AddDate(-2, 0, 0),
		Duration: time.Hour,
		UserID:   user,
	}
	t.Cleanup(func() {
		_ = store.DeleteEvent(context.Background(), due.ID)
		_ = store.DeleteEvent(context.Background(), overdue.ID)
		_ = store.DeleteEvent(context.Background(), old.ID)
	})

	require.NoError(t, store.CreateEvent(ctx, due))
	require.NoError(t, store.CreateEvent(ctx, overdue))
	require.NoError(t, store.CreateEvent(ctx, old))

	pending, err := store.ListEventsToNotify(ctx, now)
	require.NoError(t, err)
	require.Len(t, pending, 2)
	require.Equal(t, overdue.ID, pending[0].ID)
	require.Equal(t, due.ID, pending[1].ID)
	require.True(t, pending[0].Notify)
	require.True(t, pending[1].Notify)

	require.NoError(t, store.MarkEventNotified(ctx, due.ID))
	require.NoError(t, store.MarkEventNotified(ctx, overdue.ID))
	require.ErrorIs(t, store.MarkEventNotified(ctx, "missing"), storage.ErrEventNotFound)

	pending, err = store.ListEventsToNotify(ctx, now)
	require.NoError(t, err)
	require.Empty(t, pending)

	deleted, err := store.DeleteEventsStartedBefore(ctx, now.AddDate(-1, 0, 0))
	require.NoError(t, err)
	require.GreaterOrEqual(t, deleted, int64(1))
	require.ErrorIs(t, store.DeleteEvent(ctx, old.ID), storage.ErrEventNotFound)
}

// applySchema выполняет Up-секции всех файлов миграций в порядке возрастания,
// подменяя в тесте применение миграций из CLI.
func applySchema(ctx context.Context, t *testing.T, db *sql.DB) {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "migrations")
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	require.NoError(t, err)
	sort.Strings(files)

	for _, path := range files {
		data, err := os.ReadFile(path)
		require.NoError(t, err)

		upSection := strings.TrimPrefix(strings.Split(string(data), "-- +goose Down")[0], "-- +goose Up")
		for _, statement := range strings.Split(upSection, ";") {
			if strings.TrimSpace(statement) == "" {
				continue
			}
			_, err := db.ExecContext(ctx, statement)
			require.NoError(t, err)
		}
	}
}
