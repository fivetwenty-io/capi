//nolint:testpackage // tests the unexported health check type validation
package commands

import (
	"testing"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/require"
)

func TestValidateHealthCheckType(t *testing.T) {
	t.Parallel()

	for _, accepted := range []string{"port", "process", "http"} {
		require.NoError(t, validateHealthCheckType(accepted))
	}

	// The API rejects "none", and leaving the check out changes nothing.
	for _, rejected := range []string{healthCheckTypeNone, "", "tcp"} {
		require.ErrorIs(t, validateHealthCheckType(rejected), capi.ErrInvalidHealthCheckType)
	}
}
