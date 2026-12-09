package client_test

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fivetwenty-io/capi/v3/internal/client"
	"github.com/fivetwenty-io/capi/v3/pkg/capi"
)

const tlsMinToken = "min-version-token"

// newTLS12OnlyCF starts a fake Cloud Controller that cannot negotiate
// anything above TLS 1.2.
func newTLS12OnlyCF(t *testing.T) *httptest.Server {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token": tlsMinToken, "token_type": "bearer", "expires_in": 3600,
		})
	})
	mux.HandleFunc("/v3/organizations", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"pagination": map[string]interface{}{"total_results": 0, "total_pages": 1},
			"resources":  []interface{}{},
		})
	})

	server := httptest.NewUnstartedServer(mux)
	server.TLS = &tls.Config{MaxVersion: tls.VersionTLS12, MinVersion: tls.VersionTLS12} // #nosec G402 -- a deliberately TLS 1.2-only test server
	server.StartTLS()
	t.Cleanup(server.Close)

	return server
}

// listOrganizations builds a client from config and makes one list call,
// returning the call's error.
func listOrganizations(t *testing.T, config *capi.Config) error {
	t.Helper()

	cfClient, err := client.New(context.Background(), config)
	require.NoError(t, err)

	_, err = cfClient.Organizations().List(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("listing organizations: %w", err)
	}

	return nil
}

func tlsMinConfig(t *testing.T, minVersion uint16) (*capi.Config, *httptest.Server) {
	t.Helper()
	server := newTLS12OnlyCF(t)
	config := selfSignedConfig(server.URL, false)
	config.CACertPEM = serverCAPEM(t, server)
	config.TLSMinVersion = minVersion

	return config, server
}

func TestTLSMinVersionApplies(t *testing.T) {
	t.Parallel()

	config, _ := tlsMinConfig(t, tls.VersionTLS13)

	err := listOrganizations(t, config)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "protocol version")
}

func TestTLSMinVersionZeroKeepsDefault(t *testing.T) {
	t.Parallel()

	config, _ := tlsMinConfig(t, 0)

	require.NoError(t, listOrganizations(t, config))
}

func TestTLSMinVersion12Accepted(t *testing.T) {
	t.Parallel()

	config, _ := tlsMinConfig(t, tls.VersionTLS12)

	require.NoError(t, listOrganizations(t, config))
}

func TestTLSMinVersionBelow12RaisedTo12(t *testing.T) {
	t.Parallel()

	config, _ := tlsMinConfig(t, tls.VersionTLS10)

	require.NoError(t, listOrganizations(t, config))
}

func TestTLSMinVersionAppliesWithoutCA(t *testing.T) {
	t.Setenv("CAPI_DEV_MODE", "")

	config, server := tlsMinConfig(t, tls.VersionTLS13)
	config.CACertPEM = ""

	certFile := filepath.Join(t.TempDir(), "ca.pem")
	require.NoError(t, os.WriteFile(certFile, []byte(serverCAPEM(t, server)), 0o600))
	t.Setenv("SSL_CERT_FILE", certFile)

	err := listOrganizations(t, config)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "protocol version")

	// macOS verifies against the system keychain and ignores
	// SSL_CERT_FILE, so the success control only runs elsewhere.
	if runtime.GOOS == "darwin" {
		return
	}

	config.TLSMinVersion = 0

	require.NoError(t, listOrganizations(t, config))
}
