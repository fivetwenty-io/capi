//nolint:testpackage // uses the RunE harness in rune_harness_test.go, which needs package commands
package commands

import (
	"context"
	"testing"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	stubAppGUID     = "events-app-guid"
	stubAppName     = "events-app"
	stubProcessType = "clock"
)

type stubAppsClient struct {
	capi.AppsClient
}

func (stubAppsClient) Get(context.Context, string, ...capi.AppGetOption) (*capi.App, error) {
	return &capi.App{Resource: capi.Resource{GUID: stubAppGUID}, Name: stubAppName}, nil
}

type stubActionAppsClient struct {
	stubAppsClient

	called string
}

func (c *stubActionAppsClient) Start(context.Context, string) (*capi.App, error) {
	return c.act("start")
}

func (c *stubActionAppsClient) Stop(context.Context, string) (*capi.App, error) {
	return c.act("stop")
}

func (c *stubActionAppsClient) Restart(context.Context, string) (*capi.App, error) {
	return c.act("restart")
}

func (c *stubActionAppsClient) act(action string) (*capi.App, error) {
	c.called = action

	return &capi.App{Name: stubAppName}, nil
}

type stubScaleProcessesClient struct {
	capi.ProcessesClient
}

func (stubScaleProcessesClient) List(context.Context, *capi.QueryParams, ...capi.ProcessListOption) (*capi.ListResponse[capi.Process], error) {
	return &capi.ListResponse[capi.Process]{Resources: []capi.Process{{Type: stubProcessType, Instances: 1, MemoryInMB: 256}}}, nil
}

func (stubScaleProcessesClient) Scale(_ context.Context, _ string, request *capi.ProcessScaleRequest) (*capi.Process, error) {
	return &capi.Process{Type: stubProcessType, Instances: *request.Instances, MemoryInMB: 777}, nil
}

func TestAppsActions_ReportTheResult(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	for command, want := range map[*cobra.Command]string{
		newAppsStartCommand():   "Started application 'events-app'",
		newAppsStopCommand():    "Stopped application 'events-app'",
		newAppsRestartCommand(): "Restarted application 'events-app'",
	} {
		apps := &stubActionAppsClient{}
		withStubClient(t, &fakeClient{apps: apps})

		out, err := runCommand(t, command, stubAppName)
		require.NoError(t, err)
		assert.Equal(t, command.Name(), apps.called)
		assert.Contains(t, out, want)
	}
}

func TestAppsScale_ShowsTheReturnedProcess(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	withStubClient(t, &fakeClient{apps: stubAppsClient{}, processes: stubScaleProcessesClient{}})
	withOutputFormat(t, OutputFormatJSON)

	out, err := runCommand(t, newAppsScaleCommand(), stubAppName, "--instances", "4")
	require.NoError(t, err)
	assert.Contains(t, out, `"instances": 4`)
	assert.Contains(t, out, "777", "the server's values are shown, not the old ones")
}
