package client_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUsageSummaries_DecodeAllFields(t *testing.T) {
	t.Parallel()

	const usage = `"usage_summary":{"started_instances":1,"memory_in_mb":2,"routes":3,"service_instances":4,` +
		`"reserved_ports":5,"domains":6,"per_app_tasks":7,"service_keys":8}`

	want := capi.UsageSummary{
		StartedInstances: 1,
		MemoryInMB:       2,
		Routes:           3,
		ServiceInstances: 4,
		ReservedPorts:    5,
		Domains:          6,
		PerAppTasks:      7,
		ServiceKeys:      8,
	}

	links := capi.Links{"self": {Href: "https://api.example.org/self"}}
	reply := `{` + usage + `,"links":{"self":{"href":"https://api.example.org/self"}}}`

	tests := []struct {
		name string
		uri  string
		get  func(capi.Client) (capi.UsageSummary, capi.Links, error)
	}{
		{
			name: "organization summary",
			uri:  "/v3/organizations/org-guid/usage_summary",
			get: func(c capi.Client) (capi.UsageSummary, capi.Links, error) {
				summary, err := c.Organizations().GetUsageSummary(context.Background(), "org-guid")
				require.NoError(t, err)

				return summary.UsageSummary, summary.Links, nil
			},
		},
		{
			name: "space summary",
			uri:  "/v3/spaces/space-guid/usage_summary",
			get: func(c capi.Client) (capi.UsageSummary, capi.Links, error) {
				summary, err := c.Spaces().GetUsageSummary(context.Background(), "space-guid")
				require.NoError(t, err)

				return summary.UsageSummary, summary.Links, nil
			},
		},
		{
			name: "platform summary",
			uri:  "/v3/info/usage_summary",
			get: func(c capi.Client) (capi.UsageSummary, capi.Links, error) {
				summary, err := c.GetUsageSummary(context.Background())
				require.NoError(t, err)

				return summary.UsageSummary, summary.Links, nil
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			client := newExpectedCallClient(t, expectedCall{
				method: http.MethodGet,
				uri:    test.uri,
				status: http.StatusOK,
				reply:  reply,
			})

			summary, gotLinks, err := test.get(client)
			require.NoError(t, err)
			assert.Equal(t, want, summary)
			assert.Equal(t, links, gotLinks)
		})
	}
}
