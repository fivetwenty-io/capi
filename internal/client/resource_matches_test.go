package client_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/fivetwenty-io/capi/v3/internal/client"
	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResourceMatchesClient_Create(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, "/v3/resource_matches", request.URL.Path)
		assert.Equal(t, http.MethodPost, request.Method)

		var req capi.ResourceMatchesRequest

		_ = json.NewDecoder(request.Body).Decode(&req)
		assert.Len(t, req.Resources, 2)
		assert.Equal(t, "file1.txt", req.Resources[0].Path)
		assert.Equal(t, "checksum1", req.Resources[0].Checksum.Value)
		assert.Equal(t, "file2.txt", req.Resources[1].Path)
		assert.Equal(t, "checksum2", req.Resources[1].Checksum.Value)

		// Mock response - only the first file matches
		response := capi.ResourceMatches{
			Resources: []capi.ResourceMatch{
				{
					Path:        "file1.txt",
					Checksum:    capi.ResourceChecksum{Value: "checksum1"},
					SizeInBytes: 1024,
					Mode:        "0644",
				},
			},
		}

		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusCreated)
		assert.NoError(t, json.NewEncoder(writer).Encode(response))
	}))
	defer server.Close()

	client, err := New(context.Background(), &capi.Config{APIEndpoint: server.URL})
	require.NoError(t, err)

	response, err := client.ResourceMatches().Create(context.Background(), &capi.ResourceMatchesRequest{
		Resources: []capi.ResourceMatch{
			{
				Path:        "file1.txt",
				Checksum:    capi.ResourceChecksum{Value: "checksum1"},
				SizeInBytes: 1024,
				Mode:        "0644",
			},
			{
				Path:        "file2.txt",
				Checksum:    capi.ResourceChecksum{Value: "checksum2"},
				SizeInBytes: 2048,
				Mode:        "0644",
			},
		},
	})

	require.NoError(t, err)
	assert.Len(t, response.Resources, 1)
	assert.Equal(t, "file1.txt", response.Resources[0].Path)
	assert.Equal(t, "checksum1", response.Resources[0].Checksum.Value)
	assert.Equal(t, int64(1024), response.Resources[0].SizeInBytes)
	assert.Equal(t, "0644", response.Resources[0].Mode)
}

func TestResourceMatchesClient_CreateEmpty(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, "/v3/resource_matches", request.URL.Path)
		assert.Equal(t, http.MethodPost, request.Method)

		var req capi.ResourceMatchesRequest

		_ = json.NewDecoder(request.Body).Decode(&req)
		assert.Len(t, req.Resources, 2)

		// Mock response - no files match
		response := capi.ResourceMatches{
			Resources: []capi.ResourceMatch{},
		}

		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusCreated)
		assert.NoError(t, json.NewEncoder(writer).Encode(response))
	}))
	defer server.Close()

	client, err := New(context.Background(), &capi.Config{APIEndpoint: server.URL})
	require.NoError(t, err)

	response, err := client.ResourceMatches().Create(context.Background(), &capi.ResourceMatchesRequest{
		Resources: []capi.ResourceMatch{
			{
				Path:        "new-file1.txt",
				Checksum:    capi.ResourceChecksum{Value: "new-checksum1"},
				SizeInBytes: 512,
				Mode:        "0644",
			},
			{
				Path:        "new-file2.txt",
				Checksum:    capi.ResourceChecksum{Value: "new-checksum2"},
				SizeInBytes: 1024,
				Mode:        "0755",
			},
		},
	})

	require.NoError(t, err)
	assert.Empty(t, response.Resources)
}

func TestResourceMatchesClient_CreateWireShape(t *testing.T) {
	t.Parallel()

	const resource = `{"checksum":{"value":"002d760bea1be268e27077412e11a320d0f164d3"},` +
		`"size_in_bytes":36,"path":"lib/app.rb","mode":"644"}`

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodPost,
		uri:    "/v3/resource_matches",
		body:   `{"resources":[` + resource + `]}`,
		status: http.StatusCreated,
		reply:  `{"resources":[` + resource + `]}`,
	})

	files := []capi.ResourceMatch{{
		Checksum:    capi.ResourceChecksum{Value: "002d760bea1be268e27077412e11a320d0f164d3"},
		SizeInBytes: 36,
		Path:        "lib/app.rb",
		Mode:        "644",
	}}

	matches, err := client.ResourceMatches().Create(context.Background(), &capi.ResourceMatchesRequest{Resources: files})
	require.NoError(t, err)
	assert.Equal(t, files, matches.Resources)
}
