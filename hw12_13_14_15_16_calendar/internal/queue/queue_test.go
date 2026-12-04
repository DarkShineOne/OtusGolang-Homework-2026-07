package queue

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestMarshalUnmarshalRoundTrip(t *testing.T) {
	startsAt := time.Date(2026, time.November, 15, 12, 0, 0, 0, time.UTC)
	in := Notification{
		EventID:  "event-1",
		Title:    "Standup",
		StartsAt: startsAt,
		UserID:   "user-1",
	}

	data, err := Marshal(in)
	require.NoError(t, err)

	out, err := Unmarshal(data)
	require.NoError(t, err)
	require.Equal(t, in.EventID, out.EventID)
	require.Equal(t, in.Title, out.Title)
	require.Equal(t, in.UserID, out.UserID)
	require.True(t, startsAt.Equal(out.StartsAt.Truncate(time.Second)))
}

func TestUnmarshalInvalid(t *testing.T) {
	_, err := Unmarshal([]byte("not json"))
	require.Error(t, err)
}
