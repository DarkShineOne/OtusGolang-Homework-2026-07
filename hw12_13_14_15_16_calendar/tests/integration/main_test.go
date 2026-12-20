package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	readinessTimeout = 60 * time.Second
	requestTimeout   = 10 * time.Second
)

type envConfig struct {
	httpURL        string
	rabbitURL      string
	statusExchange string
	statusQueue    string
	statusRouting  string
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func configFromEnv(t *testing.T) envConfig {
	t.Helper()

	cfg := envConfig{
		httpURL:        os.Getenv("CALENDAR_HTTP_URL"),
		rabbitURL:      os.Getenv("CALENDAR_RABBIT_URL"),
		statusExchange: envOr("CALENDAR_STATUS_EXCHANGE", "calendar"),
		statusQueue:    envOr("CALENDAR_STATUS_QUEUE", "calendar_notification_statuses"),
		statusRouting:  envOr("CALENDAR_STATUS_ROUTING_KEY", "notify.status"),
	}
	if cfg.httpURL == "" {
		t.Skip("CALENDAR_HTTP_URL is not set")
	}
	return cfg
}

var readyOnce sync.Once

func ensureReady(t *testing.T, cfg envConfig) {
	t.Helper()

	readyOnce.Do(func() {
		client := &http.Client{Timeout: 2 * time.Second}
		deadline := time.Now().Add(readinessTimeout)
		for time.Now().Before(deadline) {
			requestCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			request, err := http.NewRequestWithContext(
				requestCtx, http.MethodGet, cfg.httpURL+"/hello", nil,
			)
			if err != nil {
				cancel()
				require.NoError(t, err)
			}

			response, err := client.Do(request)
			if err == nil {
				_ = response.Body.Close()
			}
			cancel()
			if err == nil && response.StatusCode == http.StatusOK {
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
		t.Fatal("calendar HTTP API is not ready within " + readinessTimeout.String())
	})
}

var suffixSeq atomic.Int64

func randomSuffix() string {
	return strconv.FormatInt(time.Now().UnixNano(), 36) + "-" +
		strconv.FormatInt(suffixSeq.Add(1), 10)
}

type eventPayload struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	StartsAt     string `json:"starts_at"`
	Duration     string `json:"duration"`
	Description  string `json:"description"`
	UserID       string `json:"user_id"`
	NotifyBefore string `json:"notify_before,omitempty"`
	Notify       bool   `json:"notify"`
}

type eventResponse struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	StartsAt     string `json:"starts_at"`
	Duration     string `json:"duration"`
	Description  string `json:"description"`
	UserID       string `json:"user_id"`
	NotifyBefore string `json:"notify_before"`
	Notify       bool   `json:"notify"`
}

type listEventsResponse struct {
	Events []eventResponse `json:"events"`
}

func httpClient() *http.Client {
	return &http.Client{Timeout: requestTimeout}
}

func doRequest(t *testing.T, method, target string, body any) (int, []byte) {
	t.Helper()

	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(data)
	}

	requestCtx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(requestCtx, method, target, reader)
	require.NoError(t, err)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := httpClient().Do(request)
	require.NoError(t, err)
	defer response.Body.Close()

	raw, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	return response.StatusCode, raw
}

func createEvent(t *testing.T, baseURL string, payload eventPayload) (int, eventResponse) {
	t.Helper()

	statusCode, raw := doRequest(t, http.MethodPost, baseURL+"/events", payload)
	var parsed eventResponse
	if len(raw) > 0 {
		require.NoError(t, json.Unmarshal(raw, &parsed))
	}
	return statusCode, parsed
}

func updateEvent(t *testing.T, baseURL, id string, payload eventPayload) (int, eventResponse) {
	t.Helper()

	statusCode, raw := doRequest(t, http.MethodPut, baseURL+"/events/"+id, payload)
	var parsed eventResponse
	if len(raw) > 0 {
		require.NoError(t, json.Unmarshal(raw, &parsed))
	}
	return statusCode, parsed
}

func deleteEvent(t *testing.T, baseURL, id string) int {
	t.Helper()

	statusCode, _ := doRequest(t, http.MethodDelete, baseURL+"/events/"+id, nil)
	return statusCode
}

func listEvents(t *testing.T, baseURL, period, date string) (int, []eventResponse) {
	t.Helper()

	target := baseURL + "/events/" + period + "?date=" + url.QueryEscape(date)
	statusCode, raw := doRequest(t, http.MethodGet, target, nil)
	var parsed listEventsResponse
	if len(raw) > 0 {
		require.NoError(t, json.Unmarshal(raw, &parsed))
	}
	return statusCode, parsed.Events
}
