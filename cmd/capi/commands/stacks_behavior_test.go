//nolint:testpackage // RunE behavior tests need the unexported newClientFunc seam and command constructors
package commands

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// recordingStacksClient records the update request.
type recordingStacksClient struct {
	capi.StacksClient

	request *capi.StackUpdateRequest
}

func (s *recordingStacksClient) Update(_ context.Context, guid string, request *capi.StackUpdateRequest) (*capi.Stack, error) {
	s.request = request

	return &capi.Stack{
		Resource:    capi.Resource{GUID: guid},
		Name:        "my-stack",
		Description: "new text",
		State:       "DEPRECATED",
	}, nil
}

func TestStacksUpdate(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	tests := map[string]struct {
		args []string
		want string
	}{
		"description only":    {[]string{"--description", "new text"}, `{"description":"new text"}`},
		"description emptied": {[]string{"--description", ""}, `{"description":""}`},
		"state only":          {[]string{"--state", "DEPRECATED"}, `{"state":"DEPRECATED"}`},
		"state with reason": {
			[]string{"--state", "DISABLED", "--state-reason", "end of life"},
			`{"state":"DISABLED","state_reason":"end of life"}`,
		},
	}

	for name, test := range tests { //nolint:paralleltest // serial: shares process-global state
		t.Run(name, func(t *testing.T) {
			stacks := &recordingStacksClient{}
			withStubClient(t, &fakeClient{stacks: stacks})
			withOutputFormat(t, "table")

			out, err := runCommand(t, newStacksUpdateCommand(), append([]string{"stack-guid"}, test.args...)...)
			require.NoError(t, err)
			assert.Contains(t, out, "Updated stack: stack-guid")
			assert.Contains(t, out, "new text")
			assert.Contains(t, out, "DEPRECATED")

			body, err := json.Marshal(stacks.request)
			require.NoError(t, err)
			assert.JSONEq(t, test.want, string(body))
		})
	}
}

func TestStacksUpdate_NeedsAChange(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	stacks := &recordingStacksClient{}
	withStubClient(t, &fakeClient{stacks: stacks})

	_, err := runCommand(t, newStacksUpdateCommand(), "stack-guid")
	require.ErrorContains(t, err, "at least one of the flags in the group [description state state-reason] is required")
	assert.Nil(t, stacks.request)
}
