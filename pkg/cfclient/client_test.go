package cfclient_test

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/fivetwenty-io/capi/v3/pkg/cfclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Parallel()
	t.Run("creates client with config", func(t *testing.T) {
		t.Parallel()

		config := &capi.Config{
			APIEndpoint: "https://api.example.com",
		}

		client, err := cfclient.New(context.Background(), config)
		require.NoError(t, err)
		assert.NotNil(t, client)
	})
}

func TestNewWithEndpoint(t *testing.T) {
	t.Parallel()

	client, err := cfclient.NewWithEndpoint(context.Background(), "https://api.example.com")
	require.NoError(t, err)
	assert.NotNil(t, client)
}

func TestNewWithToken(t *testing.T) {
	t.Parallel()

	client, err := cfclient.NewWithToken(context.Background(), "https://api.example.com", "test-token")
	require.NoError(t, err)
	assert.NotNil(t, client)
}

// newUAAStub returns an httptest server that satisfies CF root-info discovery and
// a basic OAuth2 token exchange, so NewWithClientCredentials / NewWithPassword can
// complete without real network access.
func newUAAStub(t *testing.T) *httptest.Server {
	t.Helper()

	var srv *httptest.Server

	srv = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/", "":
			// CF root-info: advertise UAA at this same server.
			writer.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(writer, `{"links":{"uaa":{"href":%q},"login":{"href":%q}}}`,
				srv.URL, srv.URL)
		case "/oauth/token":
			// Minimal token response accepted by OAuth2TokenManager.
			writer.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprint(writer, `{"access_token":"stub-token","token_type":"bearer","expires_in":3600}`)
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))

	t.Cleanup(srv.Close)

	return srv
}

func TestNewWithClientCredentials(t *testing.T) {
	t.Parallel()

	srv := newUAAStub(t)

	client, err := cfclient.NewWithClientCredentials(context.Background(), srv.URL, "client-id", "client-secret")
	require.NoError(t, err)
	assert.NotNil(t, client)
}

func TestNewWithPassword(t *testing.T) {
	t.Parallel()

	srv := newUAAStub(t)

	client, err := cfclient.NewWithPassword(context.Background(), srv.URL, "username", "password")
	require.NoError(t, err)
	assert.NotNil(t, client)
}

func TestClientIntegration(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/v3/info":
			info := capi.Info{
				Name:    "Test CF",
				Version: 3,
			}
			assert.NoError(t, json.NewEncoder(writer).Encode(info))
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client, err := cfclient.NewWithEndpoint(context.Background(), server.URL)
	require.NoError(t, err)

	info, err := client.GetInfo(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "Test CF", info.Name)
	assert.Equal(t, 3, info.Version)
}

// newTLS12OnlyRoot returns a TLS server limited to TLS 1.2 that answers the
// CF root request used for UAA discovery, plus its CA in PEM form.
func newTLS12OnlyRoot(t *testing.T) (*httptest.Server, string) {
	t.Helper()

	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"links":{"uaa":{"href":"https://uaa.example.org"}}}`))
	}))
	server.TLS = &tls.Config{MaxVersion: tls.VersionTLS12, MinVersion: tls.VersionTLS12} // #nosec G402 -- a deliberately TLS 1.2-only test server
	server.StartTLS()
	t.Cleanup(server.Close)

	caPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}))

	return server, caPEM
}

func discoveryConfig(server *httptest.Server, caPEM string, minVersion uint16) *capi.Config {
	return &capi.Config{
		APIEndpoint:   server.URL,
		Username:      "u",
		Password:      "p",
		CACertPEM:     caPEM,
		TLSMinVersion: minVersion,
	}
}

func TestTLSMinVersionAppliesToDiscovery(t *testing.T) {
	t.Setenv("CAPI_DEV_MODE", "")

	server, caPEM := newTLS12OnlyRoot(t)

	_, err := cfclient.New(context.Background(), discoveryConfig(server, caPEM, tls.VersionTLS13))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "discovering UAA endpoint")
	assert.Contains(t, err.Error(), "protocol version")
}

func TestTLSMinVersionZeroKeepsDiscoveryDefault(t *testing.T) {
	t.Setenv("CAPI_DEV_MODE", "")

	server, caPEM := newTLS12OnlyRoot(t)

	_, err := cfclient.New(context.Background(), discoveryConfig(server, caPEM, 0))
	require.NoError(t, err)
}

func TestTLSMinVersionAppliesToDiscoveryWithoutCA(t *testing.T) {
	t.Setenv("CAPI_DEV_MODE", "")

	server, caPEM := newTLS12OnlyRoot(t)

	certFile := filepath.Join(t.TempDir(), "ca.pem")
	require.NoError(t, os.WriteFile(certFile, []byte(caPEM), 0o600))
	t.Setenv("SSL_CERT_FILE", certFile)

	_, err := cfclient.New(context.Background(), discoveryConfig(server, "", tls.VersionTLS13))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "protocol version")

	// macOS verifies against the system keychain and ignores
	// SSL_CERT_FILE, so the success control only runs elsewhere.
	if runtime.GOOS == "darwin" {
		return
	}

	// Go loads SSL_CERT_FILE once per process, so the success control runs
	// in a fresh one.
	name := "TestTLSMinVersionDiscoveryNoCAChild"
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+name+"$", "-test.v") //nolint:gosec // re-runs this test binary

	cmd.Env = append(os.Environ(), "SSL_CERT_FILE="+certFile, "TLSMIN_CHILD_URL="+server.URL)

	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	assert.Contains(t, string(out), "--- PASS: "+name)
}

// TestTLSMinVersionDiscoveryNoCAChild is the success control for the no-CA
// path; it only runs as the child of TestTLSMinVersionAppliesToDiscoveryWithoutCA.
func TestTLSMinVersionDiscoveryNoCAChild(t *testing.T) {
	t.Parallel()

	serverURL := os.Getenv("TLSMIN_CHILD_URL")
	if serverURL == "" {
		t.Skip("runs as a child of TestTLSMinVersionAppliesToDiscoveryWithoutCA")
	}

	_, err := cfclient.New(context.Background(), &capi.Config{APIEndpoint: serverURL, Username: "u", Password: "p"})
	require.NoError(t, err)
}
