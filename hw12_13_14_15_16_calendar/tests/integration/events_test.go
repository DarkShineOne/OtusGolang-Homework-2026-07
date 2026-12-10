package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCreateEventAndBusinessErrors(t *testing.T) {
	cfg := configFromEnv(t)
	ensureReady(t, cfg)

	suffix := randomSuffix()
	userID := "biz-" + suffix
	startsAt := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)

	first := eventPayload{
		ID:       "ev-biz-1-" + suffix,
		Title:    "Business morning",
		StartsAt: startsAt.Format(time.RFC3339),
		Duration: "1h",
		UserID:   userID,
	}
	code, created := createEvent(t, cfg.httpURL, first)
	require.Equal(t, http.StatusCreated, code)
	require.Equal(t, first.ID, created.ID)
	require.Equal(t, first.Title, created.Title)
	require.Equal(t, userID, created.UserID)
	require.Equal(t, "1h0m0s", created.Duration)
	require.False(t, created.Notify)

	duplicate := first
	duplicate.Title = "Duplicate"
	duplicate.StartsAt = startsAt.Add(6 * time.Hour).Format(time.RFC3339)
	code, _ = createEvent(t, cfg.httpURL, duplicate)
	require.Equal(t, http.StatusConflict, code)

	busy := eventPayload{
		ID:       "ev-biz-2-" + suffix,
		Title:    "Overlapping",
		StartsAt: startsAt.Add(30 * time.Minute).Format(time.RFC3339),
		Duration: "1h",
		UserID:   userID,
	}
	code, _ = createEvent(t, cfg.httpURL, busy)
	require.Equal(t, http.StatusConflict, code)

	otherUser := busy
	otherUser.ID = "ev-biz-3-" + suffix
	otherUser.UserID = userID + "-other"
	code, _ = createEvent(t, cfg.httpURL, otherUser)
	require.Equal(t, http.StatusCreated, code)

	invalid := first
	invalid.ID = "ev-biz-4-" + suffix
	invalid.Title = ""
	code, _ = createEvent(t, cfg.httpURL, invalid)
	require.Equal(t, http.StatusBadRequest, code)

	invalidDate := first
	invalidDate.ID = "ev-biz-5-" + suffix
	invalidDate.StartsAt = "tomorrow"
	code, _ = createEvent(t, cfg.httpURL, invalidDate)
	require.Equal(t, http.StatusBadRequest, code)
	missing := first
	missing.ID = "ev-biz-missing-" + suffix
	code, _ = updateEvent(t, cfg.httpURL, missing.ID, missing)
	require.Equal(t, http.StatusNotFound, code)
	require.Equal(t, http.StatusNotFound, deleteEvent(t, cfg.httpURL, missing.ID))

	updated := first
	updated.Title = "Business morning v2"
	code, updatedResponse := updateEvent(t, cfg.httpURL, first.ID, updated)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "Business morning v2", updatedResponse.Title)

	require.Equal(t, http.StatusNoContent, deleteEvent(t, cfg.httpURL, first.ID))
}

func TestListEventsForDayWeekMonth(t *testing.T) {
	cfg := configFromEnv(t)
	ensureReady(t, cfg)

	suffix := randomSuffix()
	userID := "list-" + suffix

	day := time.Now().UTC().AddDate(0, 0, 1)
	at := func(dayOffset, hour int) string {
		date := day.AddDate(0, 0, dayOffset)
		return time.Date(date.Year(), date.Month(), date.Day(), hour, 0, 0, 0, time.UTC).
			Format(time.RFC3339)
	}

	events := []eventPayload{
		{ID: "ev-list-1-" + suffix, Title: "Planning", StartsAt: at(0, 10), Duration: "1h", UserID: userID},
		{ID: "ev-list-2-" + suffix, Title: "Retro", StartsAt: at(0, 14), Duration: "1h", UserID: userID},
		{ID: "ev-list-3-" + suffix, Title: "Demo", StartsAt: at(2, 10), Duration: "1h", UserID: userID},
		{ID: "ev-list-4-" + suffix, Title: "Release", StartsAt: at(12, 10), Duration: "1h", UserID: userID},
	}
	for _, event := range events {
		code, _ := createEvent(t, cfg.httpURL, event)
		require.Equal(t, http.StatusCreated, code)
	}

	dayDate := day.Format("2006-01-02")

	code, listed := listEvents(t, cfg.httpURL, "day", dayDate)
	require.Equal(t, http.StatusOK, code)
	requireIDsForUser(t, listed, userID, events[0].ID, events[1].ID)

	code, listed = listEvents(t, cfg.httpURL, "day", day.AddDate(0, 0, 1).Format("2006-01-02"))
	require.Equal(t, http.StatusOK, code)
	requireIDsForUser(t, listed, userID)

	code, listed = listEvents(t, cfg.httpURL, "week", dayDate)
	require.Equal(t, http.StatusOK, code)
	requireIDsForUser(t, listed, userID, events[0].ID, events[1].ID, events[2].ID)

	code, listed = listEvents(t, cfg.httpURL, "month", dayDate)
	require.Equal(t, http.StatusOK, code)
	requireIDsForUser(t, listed, userID, events[0].ID, events[1].ID, events[2].ID, events[3].ID)
}

func requireIDsForUser(t *testing.T, events []eventResponse, userID string, want ...string) {
	t.Helper()

	ids := make([]string, 0, len(events))
	for _, event := range events {
		if event.UserID == userID {
			ids = append(ids, event.ID)
		}
	}
	require.ElementsMatch(t, want, ids)
}
