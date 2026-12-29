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

// CF answers a metadata-only broker update without a job. Callers that wait
// for the job Update returns must see it as complete.
func TestServiceBrokerUpdateWithoutJobCanBePolled(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPatch {
			writer.WriteHeader(http.StatusNotFound)

			return
		}

		_, _ = writer.Write([]byte(`{"guid":"broker-guid"}`))
	}))
	t.Cleanup(server.Close)

	cfClient := newRawClient(t, server.URL)

	updated, err := cfClient.ServiceBrokers().Update(context.Background(), testBrokerGUIDFixture, &capi.ServiceBrokerUpdateRequest{})
	require.NoError(t, err)

	got, err := cfClient.Jobs().Get(context.Background(), updated.GUID)
	require.NoError(t, err)
	assert.Equal(t, updated.GUID, got.GUID)
	assert.Equal(t, updated.Operation, got.Operation)
	assert.Equal(t, updated.State, got.State)

	_, err = cfClient.Jobs().PollUntilComplete(context.Background(), updated.GUID)
	require.NoError(t, err)

	_, err = cfClient.Jobs().Get(context.Background(), testJobGUID)
	require.ErrorIs(t, err, capi.ErrNotFound, "real job GUIDs still go to CF")
}
