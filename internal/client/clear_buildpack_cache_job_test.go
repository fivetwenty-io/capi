package client_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppsClient_ClearBuildpackCacheJob(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, http.MethodPost, request.Method)
		assert.Equal(t, "/v3/apps/app-guid/actions/clear_buildpack_cache", request.URL.Path)

		writer.Header().Set("Location", "https://api.example.org"+testJobPath)
		writer.WriteHeader(http.StatusAccepted)
	}))
	t.Cleanup(server.Close)

	job, err := newRawClient(t, server.URL).Apps().ClearBuildpackCacheJob(context.Background(), testAppGUID)
	require.NoError(t, err)
	assert.Equal(t, testJobGUID, job.GUID)
}
