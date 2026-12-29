package client_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/require"
)

// recentLogsError reads an app's logs from a Log Cache that gives every read
// the same status, or closes the connection for dropRequest.
func recentLogsError(t *testing.T, status int) error {
	t.Helper()

	logCache, _ := countingServer(t, status)

	api := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{"links":{"log_cache":{"href":"` + logCache + `"}}}`))
	}))
	t.Cleanup(api.Close)

	_, err := newRawClient(t, api.URL).Apps().GetRecentLogs(context.Background(), testAppGUID, 10)

	return err //nolint:wrapcheck // the tests look at the error as callers get it
}

func TestGetRecentLogsReportsTheCause(t *testing.T) {
	t.Parallel()

	require.ErrorIs(t, recentLogsError(t, http.StatusUnauthorized), capi.ErrUnauthorized)
	require.ErrorIs(t, recentLogsError(t, http.StatusNotFound), capi.ErrNotFound)
	require.ErrorIs(t, recentLogsError(t, http.StatusServiceUnavailable), capi.ErrServerError)
	require.ErrorContains(t, recentLogsError(t, dropRequest), "fetching logs from log cache: executing request")
}
