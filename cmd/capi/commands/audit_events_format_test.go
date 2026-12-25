//nolint:testpackage // needs access to unexported formatSpaceName and formatOrgName
package commands

import (
	"testing"

	"github.com/fivetwenty-io/capi/v3/internal/constants"
	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
)

func TestFormatAuditEventScope(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "space-guid", formatSpaceName(&capi.AuditEventSpace{GUID: "space-guid"}))
	assert.Equal(t, "org-guid", formatOrgName(&capi.AuditEventOrganization{GUID: "org-guid"}))

	// Organization-level events carry no space.
	assert.Equal(t, constants.NotAvailable, formatSpaceName((*capi.AuditEventSpace)(nil)))
	assert.Equal(t, constants.NotAvailable, formatOrgName((*capi.AuditEventOrganization)(nil)))
}
