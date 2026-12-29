package client_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rateLimitedOnce refuses the first request with the given Retry-After and
// answers every later one.
func rateLimitedOnce(t *testing.T, retryAfter string) (string, *atomic.Int32) {
	t.Helper()

	var attempts atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		if attempts.Add(1) == 1 {
			writer.Header().Set("Retry-After", retryAfter)
			writer.WriteHeader(http.StatusTooManyRequests)

			return
		}

		_, _ = writer.Write([]byte(`{"guid":"app-guid"}`))
	}))
	t.Cleanup(server.Close)

	return server.URL, &attempts
}

func TestMaxRateLimitWait(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		max        time.Duration
		retryAfter string
		attempts   int32
	}{
		{"unset waits as long as CF asks", 0, "1", 2},
		{"shorter wait is obeyed", time.Minute, "1", 2},
		{"longer wait returns the refusal", time.Minute, "3600", 1},
		{"no wait given uses the normal backoff", time.Nanosecond, "", 2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			url, attempts := rateLimitedOnce(t, test.retryAfter)
			c := newRawClient(t, url, fastRetries(false), func(cfg *capi.Config) { cfg.MaxRateLimitWait = test.max })

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			_, err := c.Apps().Get(ctx, testAppGUID)

			assert.Equal(t, test.attempts, attempts.Load())

			if test.attempts == 1 {
				require.ErrorIs(t, err, capi.ErrRateLimited)

				return
			}

			require.NoError(t, err)
		})
	}
}

func TestMaxRateLimitWaitInRaw(t *testing.T) {
	t.Parallel()

	url, attempts := rateLimitedOnce(t, "3600")
	c := newRawClient(t, url, func(cfg *capi.Config) { cfg.MaxRateLimitWait = time.Minute })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := c.Raw(ctx, capi.RawRequest{Method: http.MethodGet, Path: rawXPath})
	require.NoError(t, err)
	assert.Equal(t, http.StatusTooManyRequests, resp.Status)
	assert.Equal(t, int32(1), attempts.Load())
}
