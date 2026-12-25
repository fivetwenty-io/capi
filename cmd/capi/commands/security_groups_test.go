//nolint:testpackage // needs access to unexported buildUpdateRequest
package commands

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildSecurityGroupUpdateRequest_SendsOnlySetFlags(t *testing.T) {
	t.Parallel()

	tests := []struct {
		args []string
		body string
	}{
		{args: []string{"--global-running"}, body: `{"globally_enabled":{"running":true}}`},
		{args: []string{"--global-staging=false"}, body: `{"globally_enabled":{"staging":false}}`},
		{args: nil, body: `{}`},
	}

	for _, test := range tests {
		cmd := newSecurityGroupsUpdateCommand()
		require.NoError(t, cmd.ParseFlags(test.args))

		running, err := cmd.Flags().GetBool("global-running")
		require.NoError(t, err)
		staging, err := cmd.Flags().GetBool("global-staging")
		require.NoError(t, err)

		request, err := buildUpdateRequest(cmd, "", "", running, staging)
		require.NoError(t, err)

		body, err := json.Marshal(request)
		require.NoError(t, err)
		assert.JSONEq(t, test.body, string(body))
	}
}
