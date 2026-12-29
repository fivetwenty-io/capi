package client_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fivetwenty-io/capi/v3/internal/client"
	internalhttp "github.com/fivetwenty-io/capi/v3/internal/http"
	"github.com/fivetwenty-io/capi/v3/pkg/capi"
)

const testManifestYAML = "applications:\n- name: my-app\n  memory: 256M\n"

// manifestServer answers one manifest request the way CF does and checks that
// the YAML arrived as sent: CF parses the body as YAML, so an encoded body is
// refused because it has no 'applications' field.
func manifestServer(t *testing.T, path string, answer func(http.ResponseWriter, *http.Request)) *client.ManifestsClient {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body, err := io.ReadAll(request.Body)
		assert.NoError(t, err)
		assert.Equal(t, http.MethodPost, request.Method)
		assert.Equal(t, path, request.URL.Path)
		assert.Equal(t, "application/x-yaml", request.Header.Get("Content-Type"))
		assert.YAMLEq(t, testManifestYAML, string(body))

		answer(writer, request)
	}))
	t.Cleanup(server.Close)

	return client.NewManifestsClient(internalhttp.NewClient(server.URL, nil))
}

func TestManifestsClient_ApplyManifest(t *testing.T) {
	t.Parallel()

	const path = "/v3/spaces/" + testSpaceGUID + "/actions/apply_manifest"

	// CF sends the job link as an absolute URL.
	for name, prefix := range map[string]string{
		"absolute job URL": "https://api.example.com",
		"relative job URL": "",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			manifests := manifestServer(t, path, func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Location", prefix+"/v3/jobs/"+testJobGUID)
				writer.WriteHeader(http.StatusAccepted)
			})

			job, err := manifests.ApplyManifest(context.Background(), testSpaceGUID, []byte(testManifestYAML))
			require.NoError(t, err)
			assert.Equal(t, testJobGUID, job.GUID)
			assert.Equal(t, "PROCESSING", job.State)
		})
	}

	t.Run("no job URL", func(t *testing.T) {
		t.Parallel()

		manifests := manifestServer(t, path, func(writer http.ResponseWriter, _ *http.Request) {
			writer.WriteHeader(http.StatusAccepted)
		})

		_, err := manifests.ApplyManifest(context.Background(), testSpaceGUID, []byte(testManifestYAML))
		require.ErrorIs(t, err, client.ErrNoJobLocationReturned)
	})
}

func TestManifestsClient_CreateManifestDiff(t *testing.T) {
	t.Parallel()

	manifests := manifestServer(t, "/v3/spaces/"+testSpaceGUID+"/manifest_diff",
		func(writer http.ResponseWriter, _ *http.Request) {
			writer.WriteHeader(http.StatusCreated)
			_, _ = writer.Write([]byte(
				`{"diff":[{"op":"replace","path":"/applications/0/memory","was":"128M","value":"256M"}]}`))
		})

	diff, err := manifests.CreateManifestDiff(context.Background(), testSpaceGUID, []byte(testManifestYAML))
	require.NoError(t, err)
	assert.Equal(t, []capi.ManifestDiffEntry{
		{Op: "replace", Path: "/applications/0/memory", Was: "128M", Value: "256M"},
	}, diff.Diff)
}
