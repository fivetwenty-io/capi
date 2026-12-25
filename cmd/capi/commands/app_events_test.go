//nolint:testpackage // uses the RunE harness in rune_harness_test.go, which needs package commands
package commands

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const maxEventsFlag = "--max"

var errEventsBoom = errors.New("audit events unavailable")

// pagedAuditEventsClient serves total events, newest first, in pages.
type pagedAuditEventsClient struct {
	capi.AuditEventsClient

	total  int
	event  capi.AuditEvent
	err    error
	params []capi.QueryParams
}

func (c *pagedAuditEventsClient) List(_ context.Context, params *capi.QueryParams, _ ...capi.AuditEventListOption) (*capi.ListResponse[capi.AuditEvent], error) {
	c.params = append(c.params, *params)

	if c.err != nil {
		return nil, c.err
	}

	page := max(params.Page, 1)
	list := &capi.ListResponse[capi.AuditEvent]{}
	list.Pagination.TotalResults = c.total
	list.Pagination.TotalPages = (c.total + params.PerPage - 1) / params.PerPage

	for i := (page - 1) * params.PerPage; i < min(page*params.PerPage, c.total); i++ {
		event := c.event
		event.GUID = "event-" + strconv.Itoa(i)
		list.Resources = append(list.Resources, event)
	}

	return list, nil
}

func runAppEvents(t *testing.T, events *pagedAuditEventsClient, format string, args ...string) (string, error) {
	t.Helper()

	withStubClient(t, &fakeClient{apps: stubAppsClient{}, auditEvents: events})
	withOutputFormat(t, format)

	return runCommand(t, newAppsEventsCommand(), append([]string{stubAppName}, args...)...)
}

func TestAppsEvents_ShowsAuditEvents(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	stub := &pagedAuditEventsClient{total: 1, event: capi.AuditEvent{
		Resource: capi.Resource{CreatedAt: time.Date(2026, 12, 1, 10, 30, 0, 0, time.UTC)},
		Type:     "audit.app.process.scale",
		Actor:    capi.AuditEventActor{Name: "operator", Type: "user"},
		Data: map[string]any{
			"process_type": stubProcessType,
			"request":      map[string]any{"instances": float64(3), "memory_in_mb": float64(1024)},
		},
	}}

	out, err := runAppEvents(t, stub, "table")
	require.NoError(t, err)

	assert.Contains(t, out, "audit.app.process.scale")
	assert.Contains(t, out, "operator")
	assert.Contains(t, out, "2026-12-01 10:30:00")
	assert.Contains(t, out, "instances: 3, memory_in_mb: 1024, process_type: clock")
	assert.NotContains(t, out, "simulated")

	require.Len(t, stub.params, 1)
	assert.Equal(t, []string{stubAppGUID}, stub.params[0].Filters["target_guids"])
	assert.Equal(t, "-created_at", stub.params[0].OrderBy)
	assert.Equal(t, defaultMaxEvents, stub.params[0].PerPage)
}

func TestAppsEvents_Max(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	tests := map[string]struct {
		total, want, requests int
		args                  []string
	}{
		"stops at the default":      {total: 60, want: defaultMaxEvents, requests: 1},
		"stops at the given count":  {total: 60, want: 2, requests: 1, args: []string{maxEventsFlag, "2"}},
		"reads further pages":       {total: 6000, want: 5500, requests: 2, args: []string{maxEventsFlag, "5500"}},
		"reads everything for zero": {total: 5001, want: 5001, requests: 2, args: []string{maxEventsFlag, "0"}},
		"prints an empty list":      {},
	}

	for name, testCase := range tests { //nolint:paralleltest // serial: see above
		t.Run(name, func(t *testing.T) {
			stub := &pagedAuditEventsClient{total: testCase.total}

			out, err := runAppEvents(t, stub, OutputFormatJSON, testCase.args...)
			require.NoError(t, err)

			var events []capi.AuditEvent

			require.NoError(t, json.Unmarshal([]byte(out), &events))
			assert.NotNil(t, events)
			assert.Len(t, events, testCase.want)

			if testCase.requests > 0 {
				assert.Len(t, stub.params, testCase.requests)
			}
		})
	}
}

func TestAppsEvents_Failures(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	_, err := runAppEvents(t, &pagedAuditEventsClient{err: errEventsBoom}, "table")
	require.ErrorIs(t, err, errEventsBoom)

	_, err = runAppEvents(t, &pagedAuditEventsClient{}, "table", maxEventsFlag, "-1")
	require.ErrorIs(t, err, errNegativeMaxEvents)

	out, err := runAppEvents(t, &pagedAuditEventsClient{}, "table")
	require.NoError(t, err)
	assert.Contains(t, out, "No events found for application 'events-app'")
}

func TestDescribeAuditEvent(t *testing.T) {
	t.Parallel()

	assert.Empty(t, describeAuditEvent(nil))
	assert.Equal(t, "index: 0, reason: CRASHED", describeAuditEvent(map[string]any{
		"reason": "CRASHED", "index": float64(0), "exit_status": nil, "links": []any{"skipped"},
	}))

	manifest := describeAuditEvent(map[string]any{
		"request": map[string]any{"manifest": "applications:\n- name: é" + "\n  command: " + "éééééééééééééééééééééééééééééééééééééééééééééééééé"},
	})
	assert.NotContains(t, manifest, "\n")
	assert.Contains(t, manifest, "manifest: applications: - name: é command: é")
	assert.Len(t, []rune(manifest), len("manifest: ")+descriptionTruncateLength)
}
