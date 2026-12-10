package integration

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/queue"
	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/rabbit"
	"github.com/stretchr/testify/require"
)

func TestNotificationDeliveryStatus(t *testing.T) {
	cfg := configFromEnv(t)
	ensureReady(t, cfg)
	if cfg.rabbitURL == "" {
		t.Skip("CALENDAR_RABBIT_URL is not set")
	}

	statusClient, err := rabbit.New(rabbit.Config{
		URL:        cfg.rabbitURL,
		Exchange:   cfg.statusExchange,
		Queue:      cfg.statusQueue,
		RoutingKey: cfg.statusRouting,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = statusClient.Close() })

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	statuses := make(chan queue.NotificationStatus, 16)
	consumeErrors := make(chan error, 1)
	go func() {
		consumeErrors <- statusClient.ConsumeStatuses(ctx, func(_ context.Context, status queue.NotificationStatus) error {
			statuses <- status
			return nil
		})
	}()

	suffix := randomSuffix()
	eventID := "ev-notify-" + suffix
	userID := "notify-" + suffix
	startsAt := time.Now().UTC().Add(3 * time.Second)

	code, created := createEvent(t, cfg.httpURL, eventPayload{
		ID:       eventID,
		Title:    "Wake up",
		StartsAt: startsAt.Format(time.RFC3339),
		Duration: "30m",
		UserID:   userID,
		Notify:   true,
	})
	require.Equal(t, http.StatusCreated, code)
	require.True(t, created.Notify)

	deadline := time.After(40 * time.Second)
	for {
		select {
		case status := <-statuses:
			if status.EventID != eventID {
				continue
			}
			require.Equal(t, queue.NotificationStatusSent, status.Status)
			require.Equal(t, userID, status.UserID)
			require.Equal(t, "Wake up", status.Title)
			require.WithinDuration(t, time.Now(), status.SentAt, 5*time.Minute)
			return
		case err := <-consumeErrors:
			t.Fatalf("status consumer stopped: %v", err)
		case <-deadline:
			t.Fatal("notification status was not received within 40s")
		}
	}
}
