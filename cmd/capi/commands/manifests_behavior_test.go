//nolint:testpackage // RunE behavior tests need the unexported newClientFunc seam
package commands

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/fivetwenty-io/capi/v3/pkg/cfclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestManifestsApplyWait runs the command with the real client against a fake
// CF, so it covers the request, the job link, and the wait.
//
//nolint:paralleltest // mutates package-global newClientFunc and viper output
func TestManifestsApplyWait(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/v3/spaces/space-guid/actions/apply_manifest":
			writer.Header().Set("Location", "http://"+request.Host+"/v3/jobs/job-guid")
			writer.WriteHeader(http.StatusAccepted)
		case "/v3/jobs/job-guid":
			_, _ = writer.Write([]byte(`{"guid":"job-guid","state":"COMPLETE"}`))
		default:
			http.NotFound(writer, request)
		}
	}))
	t.Cleanup(server.Close)

	client, err := cfclient.NewWithToken(context.Background(), server.URL, "token")
	require.NoError(t, err)
	withStubClient(t, client)
	withOutputFormat(t, "table")

	manifest := filepath.Join(t.TempDir(), "manifest.yml")
	require.NoError(t, os.WriteFile(manifest, []byte("applications:\n- name: my-app\n"), 0o600))

	out, err := runCommand(t, NewManifestsCommand(), "apply", "space-guid", "--file", manifest, "--wait")
	require.NoError(t, err)
	assert.Contains(t, out, "Job ID: job-guid")
	assert.Contains(t, out, "Manifest applied successfully")
}
