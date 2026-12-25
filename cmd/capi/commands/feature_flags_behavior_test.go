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

// recordingFeatureFlagsClient serves one flag per page and records updates.
type recordingFeatureFlagsClient struct {
	capi.FeatureFlagsClient

	pages   []capi.FeatureFlag
	request *capi.FeatureFlagUpdateRequest
}

func (s *recordingFeatureFlagsClient) Get(_ context.Context, name string) (*capi.FeatureFlag, error) {
	return &capi.FeatureFlag{Name: name, Enabled: true}, nil
}

func (s *recordingFeatureFlagsClient) List(_ context.Context, params *capi.QueryParams) (*capi.ListResponse[capi.FeatureFlag], error) {
	page := max(params.Page, 1)

	return &capi.ListResponse[capi.FeatureFlag]{
		Pagination: capi.Pagination{TotalPages: len(s.pages)},
		Resources:  s.pages[page-1 : page],
	}, nil
}

func (s *recordingFeatureFlagsClient) Update(_ context.Context, name string, request *capi.FeatureFlagUpdateRequest) (*capi.FeatureFlag, error) {
	s.request = request

	return &capi.FeatureFlag{Name: name}, nil
}

func TestFeatureFlagsList(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	message := "ask an admin"
	flags := &recordingFeatureFlagsClient{pages: []capi.FeatureFlag{
		{Name: "diego_docker", Enabled: true},
		{Name: "app_scaling", CustomErrorMessage: &message},
	}}

	withStubClient(t, &fakeClient{featureFlags: flags})
	withOutputFormat(t, "table")

	out, err := runCommand(t, newFeatureFlagsListCommand())
	require.NoError(t, err)
	assert.Contains(t, out, "diego_docker")
	assert.NotContains(t, out, "app_scaling")
	assert.Contains(t, out, "Showing page 1 of 2")

	out, err = runCommand(t, newFeatureFlagsListCommand(), "--all")
	require.NoError(t, err)
	assert.Contains(t, out, "diego_docker")
	assert.Contains(t, out, "app_scaling")
	assert.Contains(t, out, message)
}

func TestFeatureFlagsUpdate(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	tests := map[string]struct {
		args []string
		want string
	}{
		"state only":      {[]string{"--enabled", "false"}, `{"enabled":false}`},
		"message only":    {[]string{"--error-message", "no"}, `{"custom_error_message":"no"}`},
		"message removed": {[]string{"--error-message", ""}, `{"custom_error_message":null}`},
	}

	for name, test := range tests { //nolint:paralleltest // serial: shares process-global state
		t.Run(name, func(t *testing.T) {
			flags := &recordingFeatureFlagsClient{}
			withStubClient(t, &fakeClient{featureFlags: flags})

			out, err := runCommand(t, newFeatureFlagsUpdateCommand(), append([]string{"diego_docker"}, test.args...)...)
			require.NoError(t, err)
			assert.Contains(t, out, "Successfully updated feature flag 'diego_docker'")

			body, err := json.Marshal(flags.request)
			require.NoError(t, err)
			assert.JSONEq(t, test.want, string(body))
		})
	}
}

func TestFeatureFlagsUpdate_ShowsStateWithoutChanges(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	flags := &recordingFeatureFlagsClient{}
	withStubClient(t, &fakeClient{featureFlags: flags})

	out, err := runCommand(t, newFeatureFlagsUpdateCommand(), "diego_docker")
	require.NoError(t, err)
	assert.Nil(t, flags.request)
	assert.Contains(t, out, "Feature flag 'diego_docker' current state:\n  Enabled: true\n")
}
