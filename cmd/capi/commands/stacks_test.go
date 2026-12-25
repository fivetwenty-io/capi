package commands_test

import (
	"testing"

	"github.com/fivetwenty-io/capi/v3/cmd/capi/commands"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The API ignores rootfs images when it creates a stack, so the command does
// not offer to set them.
func TestStacksCreateCommand_HasNoRootfsImageFlags(t *testing.T) {
	t.Parallel()

	create, _, err := commands.NewStacksCommand().Find([]string{"create"})
	require.NoError(t, err)
	assert.Equal(t, "create", create.Name())
	assert.Nil(t, create.Flags().Lookup("build-image"))
	assert.Nil(t, create.Flags().Lookup("run-image"))
}
