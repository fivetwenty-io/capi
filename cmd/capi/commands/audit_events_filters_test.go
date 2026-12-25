//nolint:testpackage // uses the RunE harness in rune_harness_test.go, which needs package commands
package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The API rejects any filter it does not know, so the command must offer
// only the ones the API accepts.
func TestAuditEventsList_Filters(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	stub := &pagedAuditEventsClient{total: 1}
	withStubClient(t, &fakeClient{auditEvents: stub})
	withOutputFormat(t, OutputFormatJSON)

	command := newAuditEventsListCommand()
	_, err := runCommand(t, command, "--target-guids", "one,two", "--event-types", "audit.app.start")
	require.NoError(t, err)
	require.Len(t, stub.params, 1)

	assert.Equal(t, map[string][]string{
		"target_guids": {"one,two"},
		"types":        {"audit.app.start"},
	}, stub.params[0].Filters)
	assert.Nil(t, command.Flags().Lookup("target-types"))
	assert.Nil(t, command.Flags().Lookup("actor-types"))
}
