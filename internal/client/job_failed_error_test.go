package client_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// failedJobError polls a job that failed with the given errors.
func failedJobError(t *testing.T, jobErrors string) error {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{"guid":"job-guid","state":"FAILED","errors":` + jobErrors + `}`))
	}))
	t.Cleanup(server.Close)

	_, err := newRawClient(t, server.URL).Jobs().PollUntilComplete(context.Background(), testJobGUID)
	require.Error(t, err)

	return err //nolint:wrapcheck // the tests look at the error as callers get it
}

func TestFailedJobErrorCarriesCFErrors(t *testing.T) {
	t.Parallel()

	err := failedJobError(t, `[{"code":10010,"title":"CF-ResourceNotFound","detail":"Broker is gone"}]`)

	require.ErrorIs(t, err, capi.ErrJobFailed)

	var failed *capi.JobFailedError
	require.ErrorAs(t, err, &failed)
	assert.Equal(t, []capi.APIError{{Code: 10010, Title: "CF-ResourceNotFound", Detail: "Broker is gone"}}, failed.Errors)

	assert.Equal(t, "job failed: Broker is gone", err.Error())
	assert.False(t, capi.IsNotFound(err), "a failed job is not a missing resource")
}

func TestFailedJobErrorMessages(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "job failed: no error details available", failedJobError(t, `[]`).Error())
	assert.Equal(t, "job failed: multiple errors:\n  1. one\n  2. two",
		failedJobError(t, `[{"detail":"one"},{"detail":"two"}]`).Error())
}
