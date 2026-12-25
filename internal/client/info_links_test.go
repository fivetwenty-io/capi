package client_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_GetInfo_OSBAPIVersion(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodGet,
		uri:    "/v3/info",
		status: http.StatusOK,
		reply:  `{"name":"cf","osbapi_version":"2.15"}`,
	})

	info, err := client.GetInfo(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "2.15", info.OSBAPIVersion)
}

func TestClient_GetRootInfo_NullLinks(t *testing.T) {
	t.Parallel()

	client := newExpectedCallClient(t, expectedCall{
		method: http.MethodGet,
		uri:    "/v3",
		status: http.StatusOK,
		reply: `{"links":{"self":{"href":"https://api.example.org"},"credhub":null,"routing":null,` +
			`"logging":null,"log_cache":null,"log_stream":null}}`,
	})

	root, err := client.GetRootInfo(context.Background())
	require.NoError(t, err)
	assert.Equal(t, capi.Links{"self": {Href: "https://api.example.org"}}, root.Links)
}
