package client_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/fivetwenty-io/capi/v3/internal/client"
	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// expectedCall is one request a stub Cloud Controller should receive and the
// reply it gives.
type expectedCall struct {
	method string
	uri    string
	body   string // expected JSON request body; empty means no body
	status int
	reply  string
}

// newExpectedCallClient returns a client whose server accepts exactly the
// given call.
func newExpectedCallClient(t *testing.T, want expectedCall) capi.Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, want.method, request.Method)
		assert.Equal(t, want.uri, request.URL.RequestURI())

		body, err := io.ReadAll(request.Body)
		assert.NoError(t, err)

		if want.body == "" {
			assert.Empty(t, body)
		} else {
			assert.JSONEq(t, want.body, string(body))
		}

		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(want.status)

		_, err = writer.Write([]byte(want.reply))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	client, err := New(context.Background(), &capi.Config{APIEndpoint: server.URL})
	require.NoError(t, err)

	return client
}

func TestSidecarsClient_CreateForApp(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodPost,
		uri:    "/v3/apps/app-guid/sidecars",
		body:   `{"name":"auth","command":"rackup","process_types":["web","worker"],"memory_in_mb":300}`,
		status: http.StatusCreated,
		reply:  `{"guid":"sidecar-guid","name":"auth","command":"rackup","process_types":["web","worker"],"memory_in_mb":300,"origin":"user"}`,
	})

	memory := 300

	sidecar, err := client.Sidecars().CreateForApp(context.Background(), "app-guid", &capi.SidecarCreateRequest{
		Name:         "auth",
		Command:      "rackup",
		ProcessTypes: []string{"web", "worker"},
		MemoryInMB:   &memory,
	})
	require.NoError(t, err)
	assert.Equal(t, "sidecar-guid", sidecar.GUID)
	assert.Equal(t, "user", sidecar.Origin)
}

func TestSidecarsClient_ListForApp(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodGet,
		uri:    "/v3/apps/app-guid/sidecars?per_page=10",
		status: http.StatusOK,
		reply:  `{"pagination":{"total_results":1,"total_pages":1},"resources":[{"guid":"sidecar-guid"}]}`,
	})

	sidecars, err := client.Sidecars().ListForApp(context.Background(), "app-guid", capi.NewQueryParams().WithPerPage(10))
	require.NoError(t, err)
	require.Len(t, sidecars.Resources, 1)
	assert.Equal(t, "sidecar-guid", sidecars.Resources[0].GUID)
}

func TestPackagesClient_ListForApp(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodGet,
		uri:    "/v3/apps/app-guid/packages?states=READY",
		status: http.StatusOK,
		reply:  `{"pagination":{"total_results":1,"total_pages":1},"resources":[{"guid":"package-guid","state":"READY"}]}`,
	})

	packages, err := client.Packages().ListForApp(context.Background(), "app-guid", capi.NewQueryParams().WithFilter("states", "READY"))
	require.NoError(t, err)
	require.Len(t, packages.Resources, 1)
	assert.Equal(t, "package-guid", packages.Resources[0].GUID)
}

func TestProcessesClient_ListForApp(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodGet,
		uri:    "/v3/apps/app-guid/processes?embed=process_instances&types=web",
		status: http.StatusOK,
		reply:  `{"pagination":{"total_results":1,"total_pages":1},"resources":[{"guid":"process-guid","type":"web"}]}`,
	})

	processes, err := client.Processes().ListForApp(context.Background(), "app-guid",
		capi.NewQueryParams().WithFilter("types", "web"), capi.ProcessEmbedInstances)
	require.NoError(t, err)
	require.Len(t, processes.Resources, 1)
	assert.Equal(t, "process-guid", processes.Resources[0].GUID)
}

func TestProcessesClient_GetForApp(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodGet,
		uri:    "/v3/apps/app-guid/processes/web?embed=process_instances",
		status: http.StatusOK,
		reply:  `{"guid":"process-guid","type":"web","instances":3}`,
	})

	process, err := client.Processes().GetForApp(context.Background(), "app-guid", "web", capi.ProcessEmbedInstances)
	require.NoError(t, err)
	assert.Equal(t, "process-guid", process.GUID)
	assert.Equal(t, 3, process.Instances)
}

func TestProcessesClient_UpdateForApp(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodPatch,
		uri:    "/v3/apps/app-guid/processes/web",
		body:   `{"command":"rackup"}`,
		status: http.StatusOK,
		reply:  `{"guid":"process-guid","command":"rackup"}`,
	})

	command := "rackup"

	process, err := client.Processes().UpdateForApp(context.Background(), "app-guid", "web", &capi.ProcessUpdateRequest{Command: capi.NewNullable(command)})
	require.NoError(t, err)
	require.NotNil(t, process.Command)
	assert.Equal(t, command, *process.Command)
}

// Cloud Controller answers a scale with 202 and the updated process, and
// sends no job.
func TestProcessesClient_ScaleForApp(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodPost,
		uri:    "/v3/apps/app-guid/processes/web/actions/scale",
		body:   `{"instances":0}`,
		status: http.StatusAccepted,
		reply:  `{"guid":"process-guid","type":"web","instances":0,"memory_in_mb":256}`,
	})

	instances := 0

	process, err := client.Processes().ScaleForApp(context.Background(), "app-guid", "web", &capi.ProcessScaleRequest{Instances: &instances})
	require.NoError(t, err)
	assert.Equal(t, "process-guid", process.GUID)
	assert.Equal(t, 256, process.MemoryInMB)
}

func TestProcessesClient_GetStatsForApp(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodGet,
		uri:    "/v3/apps/app-guid/processes/web/stats",
		status: http.StatusOK,
		reply:  `{"resources":[{"type":"web","index":0,"state":"RUNNING"}]}`,
	})

	stats, err := client.Processes().GetStatsForApp(context.Background(), "app-guid", "web")
	require.NoError(t, err)
	require.Len(t, stats.Resources, 1)
	assert.Equal(t, "RUNNING", stats.Resources[0].State)
}

func TestProcessesClient_TerminateInstanceForApp(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodDelete,
		uri:    "/v3/apps/app-guid/processes/web/instances/2",
		status: http.StatusNoContent,
	})

	require.NoError(t, client.Processes().TerminateInstanceForApp(context.Background(), "app-guid", "web", 2))
}

func TestServiceInstancesClient_GetPermissions(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodGet,
		uri:    "/v3/service_instances/instance-guid/permissions",
		status: http.StatusOK,
		reply:  `{"read":true,"manage":false}`,
	})

	permissions, err := client.ServiceInstances().GetPermissions(context.Background(), "instance-guid")
	require.NoError(t, err)
	assert.Equal(t, &capi.ServiceInstancePermissions{Read: true, Manage: false}, permissions)
}

func TestServiceInstancesClient_GetSharedSpacesUsageSummary(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodGet,
		uri:    "/v3/service_instances/instance-guid/relationships/shared_spaces/usage_summary",
		status: http.StatusOK,
		reply: `{"usage_summary":[{"space":{"guid":"space-1"},"bound_app_count":2},{"space":{"guid":"space-2"},"bound_app_count":0}],
			"links":{"self":{"href":"https://api.example.org/self"}}}`,
	})

	summary, err := client.ServiceInstances().GetSharedSpacesUsageSummary(context.Background(), "instance-guid")
	require.NoError(t, err)
	assert.Equal(t, []capi.SharedSpaceUsage{
		{Space: capi.RelationshipData{GUID: "space-1"}, BoundAppCount: 2},
		{Space: capi.RelationshipData{GUID: "space-2"}, BoundAppCount: 0},
	}, summary.UsageSummary)
	assert.Equal(t, "https://api.example.org/self", summary.Links["self"].Href)
}

// PATCH /v3/routes/{guid} rejects a relationships key, so a transfer has to
// go to the space relationship, which takes the bare relationship as its body.
func TestRoutesClient_TransferOwnership(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodPatch,
		uri:    "/v3/routes/route-guid/relationships/space",
		body:   `{"data":{"guid":"space-guid"}}`,
		status: http.StatusOK,
		reply:  `{"status":"ok"}`,
	})

	require.NoError(t, client.Routes().TransferOwnership(context.Background(), "route-guid", "space-guid"))
}

func TestRoutesClient_ListSharedSpaces(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodGet,
		uri:    "/v3/routes/route-guid/relationships/shared_spaces",
		status: http.StatusOK,
		reply:  `{"data":[{"guid":"space-1"},{"guid":"space-2"}],"links":{"self":{"href":"https://api.example.org/self"}}}`,
	})

	spaces, err := client.Routes().ListSharedSpaces(context.Background(), "route-guid")
	require.NoError(t, err)
	assert.Equal(t, []capi.RelationshipData{{GUID: "space-1"}, {GUID: "space-2"}}, spaces.Data)
}
