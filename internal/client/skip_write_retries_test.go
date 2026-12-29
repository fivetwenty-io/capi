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

const (
	writeRetryMax = 2
	writeRetryAll = writeRetryMax + 1
	dropRequest   = 0 // status that makes the test server close the connection
)

// countingServer gives every request the same answer and counts them.
func countingServer(t *testing.T, status int) (string, *atomic.Int32) {
	t.Helper()

	var attempts atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)

		if status == dropRequest {
			panic(http.ErrAbortHandler)
		}

		writer.WriteHeader(status)
	}))
	t.Cleanup(server.Close)

	return server.URL, &attempts
}

func fastRetries(skipWrites bool) func(*capi.Config) {
	return func(cfg *capi.Config) {
		cfg.RetryMax = writeRetryMax
		cfg.RetryWaitMin = time.Millisecond
		cfg.RetryWaitMax = 2 * time.Millisecond
		cfg.SkipWriteRetries = skipWrites
	}
}

func TestSkipWriteRetries(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		skip   bool
		method string
		status int
		want   int32
	}{
		{"default resends POST after 503", false, http.MethodPost, http.StatusServiceUnavailable, writeRetryAll},
		{"default resends PATCH after 503", false, http.MethodPatch, http.StatusServiceUnavailable, writeRetryAll},
		{"default resends POST after dropped connection", false, http.MethodPost, dropRequest, writeRetryAll},
		{"POST after 503", true, http.MethodPost, http.StatusServiceUnavailable, 1},
		{"PATCH after 503", true, http.MethodPatch, http.StatusServiceUnavailable, 1},
		{"POST after dropped connection", true, http.MethodPost, dropRequest, 1},
		{"PATCH after dropped connection", true, http.MethodPatch, dropRequest, 1},
		{"POST after 429", true, http.MethodPost, http.StatusTooManyRequests, writeRetryAll},
		{"GET after 503", true, http.MethodGet, http.StatusServiceUnavailable, writeRetryAll},
		{"PUT after 503", true, http.MethodPut, http.StatusServiceUnavailable, writeRetryAll},
		{"DELETE after 503", true, http.MethodDelete, http.StatusServiceUnavailable, writeRetryAll},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			url, attempts := countingServer(t, test.status)
			c := newRawClient(t, url, fastRetries(test.skip))

			resp, err := c.Raw(context.Background(), capi.RawRequest{Method: test.method, Path: rawXPath})
			assert.Equal(t, test.want, attempts.Load())

			if test.status == dropRequest {
				require.Error(t, err)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.status, resp.Status)
		})
	}
}

// Typed calls send JSON or raw bodies on two other paths that share the setting.
func TestSkipWriteRetriesInTypedCalls(t *testing.T) {
	t.Parallel()

	t.Run("JSON body", func(t *testing.T) {
		t.Parallel()

		url, attempts := countingServer(t, http.StatusServiceUnavailable)
		c := newRawClient(t, url, fastRetries(true))

		_, err := c.Apps().Create(context.Background(), &capi.AppCreateRequest{Name: testAppNameFixture})
		require.ErrorIs(t, err, capi.ErrServerError)
		assert.Equal(t, int32(1), attempts.Load())
	})

	t.Run("raw body", func(t *testing.T) {
		t.Parallel()

		url, attempts := countingServer(t, http.StatusServiceUnavailable)
		c := newRawClient(t, url, fastRetries(true))

		_, err := c.Spaces().ApplyManifest(context.Background(), testSpaceGUID, "applications: []")
		require.ErrorIs(t, err, capi.ErrServerError)
		assert.Equal(t, int32(1), attempts.Load())
	})
}

// A redirect turns a POST into a GET. The request to send again is still the
// POST, so a failure behind the redirect must not resend it.
func TestSkipWriteRetriesAfterRedirect(t *testing.T) {
	t.Parallel()

	var posts atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodPost {
			posts.Add(1)
			http.Redirect(writer, request, "/elsewhere", http.StatusFound)

			return
		}

		writer.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(server.Close)

	c := newRawClient(t, server.URL, fastRetries(true))

	_, err := c.Apps().Create(context.Background(), &capi.AppCreateRequest{Name: testAppNameFixture})
	require.ErrorIs(t, err, capi.ErrServerError)
	assert.Equal(t, int32(1), posts.Load())
}
