package client_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/fivetwenty-io/capi/v3/internal/client"
	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// appUsageEventReply is an event as the Cloud Controller presents it.
const appUsageEventReply = `{
	"guid":"event-guid","created_at":"2026-01-02T03:04:05Z","updated_at":"2026-01-02T03:04:05Z",
	"state":{"current":"STARTED","previous":"STOPPED"},
	"app":{"guid":"app-guid","name":"my-app"},
	"process":{"guid":null,"type":"web"},
	"space":{"guid":"space-guid","name":"my-space"},
	"organization":{"guid":"org-guid"},
	"buildpack":{"guid":"buildpack-guid","name":"nodejs_buildpack"},
	"task":{"guid":null,"name":null},
	"memory_in_mb_per_instance":{"current":512,"previous":256},
	"instance_count":{"current":2,"previous":null},
	"links":{"self":{"href":"https://api.example.org/v3/app_usage_events/event-guid"}}
}`

func TestAppUsageEventsClient_Get(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodGet,
		uri:    "/v3/app_usage_events/event-guid",
		status: http.StatusOK,
		reply:  appUsageEventReply,
	})

	result, err := client.AppUsageEvents().Get(context.Background(), testEventGUID)
	require.NoError(t, err)
	assert.Equal(t, testEventGUID, result.GUID)
	assert.Equal(t, testStateStarted, result.State.Current)
	assert.Equal(t, testStateStopped, *result.State.Previous)
	assert.Equal(t, "my-app", *result.App.Name)
	assert.Nil(t, result.Process.GUID)
	assert.Equal(t, "web", *result.Process.Type)
	assert.Equal(t, "my-space", result.Space.Name)
	assert.Equal(t, "org-guid", result.Organization.GUID)
	assert.Equal(t, "nodejs_buildpack", *result.Buildpack.Name)
	assert.Nil(t, result.Task.GUID)
	assert.Equal(t, 512, result.MemoryInMBPerInstance.Current)
	assert.Equal(t, 256, *result.MemoryInMBPerInstance.Previous)
	assert.Equal(t, 2, result.InstanceCount.Current)
	assert.Nil(t, result.InstanceCount.Previous)
}

func TestAppUsageEventsClient_List(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, "/v3/app_usage_events", request.URL.Path)
		assert.Equal(t, http.MethodGet, request.Method)
		assert.Equal(t, "1", request.URL.Query().Get("page"))
		assert.Equal(t, "10", request.URL.Query().Get("per_page"))

		response := capi.ListResponse[capi.AppUsageEvent]{
			Pagination: capi.Pagination{
				TotalResults: 2,
				TotalPages:   1,
			},
			Resources: []capi.AppUsageEvent{
				{
					Resource: capi.Resource{GUID: "event-1"},
					State:    capi.UsageEventState{Current: testStateStarted},
				},
				{
					Resource: capi.Resource{GUID: "event-2"},
					State:    capi.UsageEventState{Current: testStateStopped},
				},
			},
		}

		assert.NoError(t, json.NewEncoder(writer).Encode(response))
	}))
	defer server.Close()

	client, err := New(context.Background(), &capi.Config{APIEndpoint: server.URL})
	require.NoError(t, err)

	params := capi.NewQueryParams().WithPage(1).WithPerPage(10)
	result, err := client.AppUsageEvents().List(context.Background(), params)

	require.NoError(t, err)
	assert.Len(t, result.Resources, 2)
	assert.Equal(t, "event-1", result.Resources[0].GUID)
	assert.Equal(t, "event-2", result.Resources[1].GUID)
	assert.Equal(t, testStateStarted, result.Resources[0].State.Current)
	assert.Equal(t, testStateStopped, result.Resources[1].State.Current)
}

func TestAppUsageEventsClient_PurgeAndReseed(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, "/v3/app_usage_events/actions/destructively_purge_all_and_reseed", request.URL.Path)
		assert.Equal(t, http.MethodPost, request.Method)

		writer.WriteHeader(http.StatusAccepted)
		_, _ = writer.Write([]byte("{}"))
	}))
	defer server.Close()

	client, err := New(context.Background(), &capi.Config{APIEndpoint: server.URL})
	require.NoError(t, err)

	err = client.AppUsageEvents().PurgeAndReseed(context.Background())
	require.NoError(t, err)
}
