//nolint:testpackage // RunE behavior tests need the unexported newClientFunc seam
package commands

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recordingRoutesClient struct {
	capi.RoutesClient

	shared       capi.ToManyRelationship
	transferGUID string
	transferTo   string
}

func (r *recordingRoutesClient) Get(_ context.Context, guid string, _ ...capi.RouteGetOption) (*capi.Route, error) {
	return &capi.Route{Resource: capi.Resource{GUID: guid}, URL: "app.example.com"}, nil
}

func (r *recordingRoutesClient) ListSharedSpaces(context.Context, string) (*capi.ToManyRelationship, error) {
	return &r.shared, nil
}

func (r *recordingRoutesClient) TransferOwnership(_ context.Context, guid string, spaceGUID string) error {
	r.transferGUID = guid
	r.transferTo = spaceGUID

	return nil
}

// namedSpacesClient knows one space and fails for any other.
type namedSpacesClient struct {
	capi.SpacesClient

	space capi.Space
}

func (s *namedSpacesClient) Get(_ context.Context, guid string, _ ...capi.SpaceGetOption) (*capi.Space, error) {
	if guid != s.space.GUID {
		return nil, capi.ErrNotFound
	}

	return &s.space, nil
}

func TestRoutesTransfer_JSONShowsNewOwner(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	withOutputFormat(t, OutputFormatJSON)

	routes := &recordingRoutesClient{}
	withStubClient(t, &fakeClient{routes: routes})

	out, err := runCommand(t, newRoutesTransferCommand(), "route-guid", "new-space-guid")
	require.NoError(t, err)
	assert.Equal(t, "route-guid", routes.transferGUID)
	assert.Equal(t, "new-space-guid", routes.transferTo)

	var got capi.Route

	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.NotNil(t, got.Relationships.Space.Data)
	assert.Equal(t, "new-space-guid", got.Relationships.Space.Data.GUID)
}

func TestRoutesListShared_NamesReadableSpaces(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	withOutputFormat(t, "table")

	withStubClient(t, &fakeClient{
		routes: &recordingRoutesClient{shared: capi.ToManyRelationship{
			Data: []capi.RelationshipData{{GUID: "known-guid"}, {GUID: "hidden-guid"}},
		}},
		spaces: &namedSpacesClient{space: capi.Space{Resource: capi.Resource{GUID: "known-guid"}, Name: "staging"}},
	})

	out, err := runCommand(t, newRoutesListSharedCommand(), "route-guid")
	require.NoError(t, err)
	assert.Contains(t, out, "staging")
	assert.Contains(t, out, "known-guid")
	assert.Contains(t, out, "hidden-guid")
}
