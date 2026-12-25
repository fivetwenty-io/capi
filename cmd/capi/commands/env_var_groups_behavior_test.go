//nolint:testpackage // RunE behavior tests need the unexported newClientFunc seam and command constructors
package commands

import (
	"context"
	"os"
	"testing"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// recordingEnvVarGroupsClient records the variables of an update.
type recordingEnvVarGroupsClient struct {
	capi.EnvironmentVariableGroupsClient

	changes map[string]any
}

func (s *recordingEnvVarGroupsClient) Get(_ context.Context, name string) (*capi.EnvironmentVariableGroup, error) {
	return &capi.EnvironmentVariableGroup{Name: name, Var: map[string]any{"B": "2", "A": "1"}}, nil
}

func (s *recordingEnvVarGroupsClient) Update(_ context.Context, name string, envVars map[string]any) (*capi.EnvironmentVariableGroup, error) {
	s.changes = envVars

	return &capi.EnvironmentVariableGroup{Name: name}, nil
}

func TestEnvVarGroupsUpdate(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	groups := &recordingEnvVarGroupsClient{}
	withStubClient(t, &fakeClient{envVarGroups: groups})

	out, err := runCommand(t, newEnvVarGroupsUpdateCommand(), "running", "--set", "TIMEOUT=60,VERSION=1.50", "--unset", "OLD")
	require.NoError(t, err)

	// The API accepts only strings, and null removes a variable.
	assert.Equal(t, map[string]any{"TIMEOUT": "60", "VERSION": "1.50", "OLD": nil}, groups.changes)
	assert.Contains(t, out, "Successfully updated environment variable group 'running'")
}

func TestEnvVarGroupsUpdate_FromFile(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	want := map[string]any{"ID": "12345678901", "RATIO": "1.50", "DEBUG": True, "NAME": "blue"}

	contents := map[string]string{
		"json": `{"ID": 12345678901, "RATIO": 1.50, "DEBUG": true, "NAME": "blue"}`,
		"yaml": "ID: 12345678901\nRATIO: 1.50\nDEBUG: true\nNAME: blue\n",
		"env":  "# comment\nID=12345678901\nRATIO=1.50\nDEBUG=true\nNAME=\"blue\"\n",
	}

	t.Chdir(t.TempDir())

	for name, content := range contents { //nolint:paralleltest // serial: shares process-global state
		t.Run(name, func(t *testing.T) {
			require.NoError(t, os.WriteFile(name, []byte(content), 0o600))

			groups := &recordingEnvVarGroupsClient{}
			withStubClient(t, &fakeClient{envVarGroups: groups})

			_, err := runCommand(t, newEnvVarGroupsUpdateCommand(), "staging", "--from-file", name)
			require.NoError(t, err)
			assert.Equal(t, want, groups.changes)
		})
	}
}

func TestParseEnvVarsFromData_RejectsNestedValues(t *testing.T) {
	t.Parallel()

	_, err := parseEnvVarsFromData([]byte(`{"NESTED": {"a": 1}}`))
	require.ErrorIs(t, err, ErrInvalidEnvFileFormat)
}

func TestRemoveQuotes_LoneQuote(t *testing.T) {
	t.Parallel()

	assert.Equal(t, `"`, removeQuotes(`"`))
	assert.Empty(t, removeQuotes(`""`))
}

func TestEnvVarGroupsGet_PrintsTheGroup(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	withStubClient(t, &fakeClient{envVarGroups: &recordingEnvVarGroupsClient{}})
	withOutputFormat(t, OutputFormatJSON)

	out, err := runCommand(t, newEnvVarGroupsGetCommand(), "running")
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"name": "running",
		"updated_at": null,
		"environment_variables": [{"name": "A", "value": "1"}, {"name": "B", "value": "2"}]
	}`, out)
}
