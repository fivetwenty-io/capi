package client_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/fivetwenty-io/capi/v3/internal/client"
	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Cloud Controller redacts env values in a manifest diff. A diff of the whole
// env node carries its redacted value as a string in CF API 3.238.0 and as a
// map from 3.239.0, so both forms have to decode.
func TestCreateManifestDiff_RedactedEnv(t *testing.T) {
	t.Parallel()

	const redacted = "[PRIVATE DATA HIDDEN]"

	tests := []struct {
		name string
		body string
		want capi.ManifestDiffEntry
	}{
		{
			name: "whole env as a string (3.238.0)",
			body: `{"diff":[{"op":"add","path":"/applications/0/env","value":"[PRIVATE DATA HIDDEN]"}]}`,
			want: capi.ManifestDiffEntry{Op: "add", Path: "/applications/0/env", Value: redacted},
		},
		{
			name: "whole env as a map (3.239.0)",
			body: `{"diff":[{"op":"add","path":"/applications/0/env","value":{"keys":"[PRIVATE DATA HIDDEN]"}}]}`,
			want: capi.ManifestDiffEntry{
				Op:    "add",
				Path:  "/applications/0/env",
				Value: map[string]any{"keys": redacted},
			},
		},
		{
			name: "single variable stays a string",
			body: `{"diff":[{"op":"replace","path":"/applications/0/env/A","was":"[PRIVATE DATA HIDDEN]","value":"[PRIVATE DATA HIDDEN]"}]}`,
			want: capi.ManifestDiffEntry{Op: "replace", Path: "/applications/0/env/A", Was: redacted, Value: redacted},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				assert.Equal(t, http.MethodPost, request.Method)
				assert.Equal(t, "/v3/spaces/space-guid/manifest_diff", request.URL.Path)

				writer.Header().Set("Content-Type", "application/json")
				writer.WriteHeader(http.StatusCreated)

				_, err := writer.Write([]byte(testCase.body))
				assert.NoError(t, err)
			}))
			defer server.Close()

			client, err := New(context.Background(), &capi.Config{APIEndpoint: server.URL})
			require.NoError(t, err)

			const manifest = "applications:\n- name: app\n"

			diff, err := client.Manifests().CreateManifestDiff(context.Background(), "space-guid", []byte(manifest))
			require.NoError(t, err)
			assert.Equal(t, []capi.ManifestDiffEntry{testCase.want}, diff.Diff)

			diff, err = client.Spaces().CreateManifestDiff(context.Background(), "space-guid", manifest)
			require.NoError(t, err)
			assert.Equal(t, []capi.ManifestDiffEntry{testCase.want}, diff.Diff)
		})
	}
}
