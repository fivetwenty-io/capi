package main

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
)

// Cobra panics when a command runs if one of its shorthands repeats a global
// one, so merge the flags of every command here.
func TestCommandFlagsDoNotCollideWithGlobalFlags(t *testing.T) {
	t.Parallel()

	var visit func(cmd *cobra.Command)

	visit = func(cmd *cobra.Command) {
		assert.NotPanics(t, func() { cmd.InheritedFlags() }, cmd.CommandPath())

		for _, child := range cmd.Commands() {
			visit(child)
		}
	}

	visit(newRootCommand())
}
