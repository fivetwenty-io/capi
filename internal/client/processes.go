package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/fivetwenty-io/capi/v3/internal/http"
	"github.com/fivetwenty-io/capi/v3/pkg/capi"
)

// ProcessesClient implements the capi.ProcessesClient interface.
type ProcessesClient struct {
	httpClient *http.Client
}

// processPath is the path of a process addressed by its GUID.
func processPath(guid string) string {
	return "/v3/processes/" + guid
}

// appProcessPath is the path of a process addressed by its app and type.
func appProcessPath(appGUID, processType string) string {
	return fmt.Sprintf("/v3/apps/%s/processes/%s", appGUID, processType)
}

// NewProcessesClient creates a new processes client.
func NewProcessesClient(httpClient *http.Client) *ProcessesClient {
	return &ProcessesClient{
		httpClient: httpClient,
	}
}

// Get retrieves a specific process by GUID.
func (c *ProcessesClient) Get(ctx context.Context, guid string, opts ...capi.ProcessGetOption) (*capi.Process, error) {
	return c.get(ctx, processPath(guid), opts)
}

// GetForApp retrieves an app's process by its type.
func (c *ProcessesClient) GetForApp(ctx context.Context, appGUID string, processType string, opts ...capi.ProcessGetOption) (*capi.Process, error) {
	return c.get(ctx, appProcessPath(appGUID, processType), opts)
}

// List retrieves all processes with optional filtering.
func (c *ProcessesClient) List(ctx context.Context, params *capi.QueryParams, opts ...capi.ProcessListOption) (*capi.ListResponse[capi.Process], error) {
	return c.list(ctx, "/v3/processes", params, opts)
}

// ListForApp retrieves the processes of an app.
func (c *ProcessesClient) ListForApp(ctx context.Context, appGUID string, params *capi.QueryParams, opts ...capi.ProcessListOption) (*capi.ListResponse[capi.Process], error) {
	return c.list(ctx, fmt.Sprintf("/v3/apps/%s/processes", appGUID), params, opts)
}

// Update modifies a process.
func (c *ProcessesClient) Update(ctx context.Context, guid string, request *capi.ProcessUpdateRequest) (*capi.Process, error) {
	return c.update(ctx, processPath(guid), request)
}

// UpdateForApp modifies an app's process, addressed by its type.
func (c *ProcessesClient) UpdateForApp(ctx context.Context, appGUID string, processType string, request *capi.ProcessUpdateRequest) (*capi.Process, error) {
	return c.update(ctx, appProcessPath(appGUID, processType), request)
}

// Scale adjusts the instances, memory, disk, or log rate limit of a process.
//
// POST /v3/processes/{guid}/actions/scale is async on modern CF v3
// (202 + Location → /v3/jobs/{jobGuid}) and was synchronous on older
// versions (200 + updated Process body). We support both for forward-
// and backward-compatibility, matching AppsClient.postActionJob:
// Location header present → return *Job with extracted GUID; absent →
// return (nil, nil) signaling "action complete, no job to poll".
func (c *ProcessesClient) Scale(ctx context.Context, guid string, request *capi.ProcessScaleRequest) (*capi.Job, error) {
	path := fmt.Sprintf("/v3/processes/%s/actions/scale", guid)

	resp, err := c.httpClient.Post(ctx, path, request)
	if err != nil {
		return nil, fmt.Errorf("scaling process: %w", err)
	}

	return jobFromOptionalLocation(resp, "scaling process")
}

// ScaleForApp scales an app's process, addressed by its type, and returns
// the updated process.
func (c *ProcessesClient) ScaleForApp(ctx context.Context, appGUID string, processType string, request *capi.ProcessScaleRequest) (*capi.Process, error) {
	resp, err := c.httpClient.Post(ctx, appProcessPath(appGUID, processType)+"/actions/scale", request)
	if err != nil {
		return nil, fmt.Errorf("scaling process: %w", err)
	}

	return decodeProcess(resp)
}

// GetStats retrieves runtime statistics for all instances of a process.
func (c *ProcessesClient) GetStats(ctx context.Context, guid string) (*capi.ProcessStats, error) {
	return c.getStats(ctx, processPath(guid))
}

// GetStatsForApp retrieves runtime statistics for all instances of an app's
// process, addressed by its type.
func (c *ProcessesClient) GetStatsForApp(ctx context.Context, appGUID string, processType string) (*capi.ProcessStats, error) {
	return c.getStats(ctx, appProcessPath(appGUID, processType))
}

// ListInstances retrieves the instances for a process.
func (c *ProcessesClient) ListInstances(ctx context.Context, guid string) (*capi.ListResponse[capi.ProcessInstance], error) {
	path := fmt.Sprintf("/v3/processes/%s/process_instances", guid)

	resp, err := c.httpClient.Get(ctx, path, nil)
	if err != nil {
		return nil, fmt.Errorf("listing process instances: %w", err)
	}

	var result capi.ListResponse[capi.ProcessInstance]

	err = json.Unmarshal(resp.Body, &result)
	if err != nil {
		return nil, fmt.Errorf("parsing process instances response: %w", err)
	}

	return &result, nil
}

// TerminateInstance terminates a specific instance of a process.
func (c *ProcessesClient) TerminateInstance(ctx context.Context, guid string, index int) error {
	return c.terminateInstance(ctx, processPath(guid), index)
}

// TerminateInstanceForApp terminates a specific instance of an app's process,
// addressed by its type.
func (c *ProcessesClient) TerminateInstanceForApp(ctx context.Context, appGUID string, processType string, index int) error {
	return c.terminateInstance(ctx, appProcessPath(appGUID, processType), index)
}

func (c *ProcessesClient) get(ctx context.Context, path string, opts []capi.ProcessGetOption) (*capi.Process, error) {
	resp, err := c.httpClient.Get(ctx, path, capi.ApplyQueryOptions(nil, opts))
	if err != nil {
		return nil, fmt.Errorf("getting process: %w", err)
	}

	return decodeProcess(resp)
}

func (c *ProcessesClient) list(ctx context.Context, path string, params *capi.QueryParams, opts []capi.ProcessListOption) (*capi.ListResponse[capi.Process], error) {
	var query url.Values
	if params != nil {
		query = params.ToValues()
	}

	query = capi.ApplyQueryOptions(query, opts)

	resp, err := c.httpClient.Get(ctx, path, query)
	if err != nil {
		return nil, fmt.Errorf("listing processes: %w", err)
	}

	var result capi.ListResponse[capi.Process]

	err = json.Unmarshal(resp.Body, &result)
	if err != nil {
		return nil, fmt.Errorf("parsing processes list response: %w", err)
	}

	return &result, nil
}

func (c *ProcessesClient) update(ctx context.Context, path string, request *capi.ProcessUpdateRequest) (*capi.Process, error) {
	resp, err := c.httpClient.Patch(ctx, path, request)
	if err != nil {
		return nil, fmt.Errorf("updating process: %w", err)
	}

	return decodeProcess(resp)
}

func (c *ProcessesClient) getStats(ctx context.Context, path string) (*capi.ProcessStats, error) {
	resp, err := c.httpClient.Get(ctx, path+"/stats", nil)
	if err != nil {
		return nil, fmt.Errorf("getting process stats: %w", err)
	}

	var stats capi.ProcessStats

	err = json.Unmarshal(resp.Body, &stats)
	if err != nil {
		return nil, fmt.Errorf("parsing process stats response: %w", err)
	}

	return &stats, nil
}

func (c *ProcessesClient) terminateInstance(ctx context.Context, path string, index int) error {
	_, err := c.httpClient.Delete(ctx, fmt.Sprintf("%s/instances/%d", path, index))
	if err != nil {
		return fmt.Errorf("terminating process instance: %w", err)
	}

	return nil
}

func decodeProcess(resp *http.Response) (*capi.Process, error) {
	var process capi.Process

	err := json.Unmarshal(resp.Body, &process)
	if err != nil {
		return nil, fmt.Errorf("parsing process response: %w", err)
	}

	return &process, nil
}
