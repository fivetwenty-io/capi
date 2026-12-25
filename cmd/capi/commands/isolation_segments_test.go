package commands_test

import (
	"testing"

	"github.com/fivetwenty-io/capi/v3/cmd/capi/commands"
	"github.com/stretchr/testify/assert"
)

func TestNewIsolationSegmentsCommand_HasListSpacesSubcommand(t *testing.T) {
	t.Parallel()

	cmd := commands.NewIsolationSegmentsCommand()
	assert.Equal(t, "isolation-segments", cmd.Use)

	var found bool

	for _, sub := range cmd.Commands() {
		if sub.Name() == "list-spaces" {
			found = true

			break
		}
	}

	assert.True(t, found, "list-spaces subcommand must be present")
}
