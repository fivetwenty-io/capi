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

// serviceUsageEventReply is an event as the Cloud Controller presents it.
const serviceUsageEventReply = `{
	"guid":"event-guid","created_at":"2026-01-02T03:04:05Z","updated_at":"2026-01-02T03:04:05Z",
	"state":"CREATED",
	"space":{"guid":"space-guid","name":"my-space"},
	"organization":{"guid":"org-guid"},
	"service_instance":{"guid":"instance-guid","name":"my-db","type":"user_provided_service_instance"},
	"service_plan":{"guid":null,"name":null},
	"service_offering":{"guid":"offering-guid","name":"postgres"},
	"service_broker":{"guid":"broker-guid","name":"postgres-broker"},
	"links":{"self":{"href":"https://api.example.org/v3/service_usage_events/event-guid"}}
}`

func TestServiceUsageEventsClient_Get(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodGet,
		uri:    "/v3/service_usage_events/event-guid",
		status: http.StatusOK,
		reply:  serviceUsageEventReply,
	})

	event, err := client.ServiceUsageEvents().Get(context.Background(), testEventGUID)
	require.NoError(t, err)
	assert.Equal(t, testEventGUID, event.GUID)
	assert.Equal(t, "CREATED", event.State)
	assert.Equal(t, "my-space", event.Space.Name)
	assert.Equal(t, "org-guid", event.Organization.GUID)
	assert.Equal(t, "my-db", event.ServiceInstance.Name)
	assert.Equal(t, "user_provided_service_instance", event.ServiceInstance.Type)
	assert.Nil(t, event.ServicePlan.GUID)
	assert.Equal(t, "postgres", *event.ServiceOffering.Name)
	assert.Equal(t, "postgres-broker", *event.ServiceBroker.Name)
}

func TestServiceUsageEventsClient_List(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, "/v3/service_usage_events", request.URL.Path)
		assert.Equal(t, "GET", request.Method)
		assert.Equal(t, "1", request.URL.Query().Get("page"))
		assert.Equal(t, "10", request.URL.Query().Get("per_page"))

		response := capi.ListResponse[capi.ServiceUsageEvent]{
			Pagination: capi.Pagination{
				TotalResults: 2,
				TotalPages:   1,
			},
			Resources: []capi.ServiceUsageEvent{
				{Resource: capi.Resource{GUID: "event-1"}, State: "CREATED"},
				{Resource: capi.Resource{GUID: "event-2"}, State: "DELETED"},
			},
		}

		assert.NoError(t, json.NewEncoder(writer).Encode(response))
	}))
	defer server.Close()

	client, err := New(context.Background(), &capi.Config{APIEndpoint: server.URL})
	require.NoError(t, err)

	params := capi.NewQueryParams().WithPage(1).WithPerPage(10)
	result, err := client.ServiceUsageEvents().List(context.Background(), params)

	require.NoError(t, err)
	assert.Len(t, result.Resources, 2)
	assert.Equal(t, "event-1", result.Resources[0].GUID)
	assert.Equal(t, "event-2", result.Resources[1].GUID)
	assert.Equal(t, "CREATED", result.Resources[0].State)
	assert.Equal(t, "DELETED", result.Resources[1].State)
}

func TestServiceUsageEventsClient_PurgeAndReseed(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, "/v3/service_usage_events/actions/destructively_purge_all_and_reseed", request.URL.Path)
		assert.Equal(t, http.MethodPost, request.Method)

		writer.WriteHeader(http.StatusAccepted)
		_, _ = writer.Write([]byte("{}"))
	}))
	defer server.Close()

	client, err := New(context.Background(), &capi.Config{APIEndpoint: server.URL})
	require.NoError(t, err)

	err = client.ServiceUsageEvents().PurgeAndReseed(context.Background())
	require.NoError(t, err)
}
