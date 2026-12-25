//nolint:testpackage // RunE behavior tests need the unexported newClientFunc seam and command constructors
package commands

import (
	"context"
	"fmt"
	"testing"

	"github.com/fivetwenty-io/capi/v3/internal/constants"
	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsolationSegmentsGet_ByGUID(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	withOutputFormat(t, OutputFormatJSON)

	recorder := &recordingIsoSegmentsClient{
		getResult: &capi.IsolationSegment{
			Resource: capi.Resource{GUID: "iso-guid-1"},
			Name:     "segment-one",
		},
	}
	withStubClient(t, &fakeClient{isolationSegments: recorder})

	out, err := runCommand(t, newIsolationSegmentsGetCommand(), "iso-guid-1")
	require.NoError(t, err)

	// Found directly by GUID — the name-based List fallback must not run.
	assert.Equal(t, "iso-guid-1", recorder.getGUID)
	assert.False(t, recorder.listCalled, "List fallback must not run when Get succeeds")
	assert.Contains(t, out, "segment-one")
}

func TestIsolationSegmentsGet_FallsBackToNameLookup(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	withOutputFormat(t, OutputFormatJSON)

	recorder := &recordingIsoSegmentsClient{
		getErr: errClientBoom, // Get-by-GUID fails, forcing the name lookup.
		listResult: &capi.ListResponse[capi.IsolationSegment]{
			Resources: []capi.IsolationSegment{
				{Resource: capi.Resource{GUID: "iso-guid-2"}, Name: "by-name"},
			},
		},
	}
	withStubClient(t, &fakeClient{isolationSegments: recorder})

	out, err := runCommand(t, newIsolationSegmentsGetCommand(), "by-name")
	require.NoError(t, err)

	assert.Equal(t, "by-name", recorder.getGUID)
	assert.True(t, recorder.listCalled, "List fallback must run when Get fails")
	assert.Contains(t, out, "by-name")
}

func TestIsolationSegmentsGet_NotFoundReturnsError(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	withOutputFormat(t, OutputFormatJSON)

	recorder := &recordingIsoSegmentsClient{
		getErr:     errClientBoom,
		listResult: &capi.ListResponse[capi.IsolationSegment]{Resources: nil},
	}
	withStubClient(t, &fakeClient{isolationSegments: recorder})

	_, err := runCommand(t, newIsolationSegmentsGetCommand(), "ghost")

	require.Error(t, err)
	require.ErrorIs(t, err, ErrIsolationSegmentNotFound)
}

func TestIsolationSegmentsGet_ListErrorPropagates(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	withOutputFormat(t, OutputFormatJSON)

	recorder := &recordingIsoSegmentsClient{
		getErr:  errClientBoom,
		listErr: errClientBoom,
	}
	withStubClient(t, &fakeClient{isolationSegments: recorder})

	_, err := runCommand(t, newIsolationSegmentsGetCommand(), "anything")

	require.Error(t, err)
	require.ErrorIs(t, err, errClientBoom)
}

// namedOrgsClient finds organizations by name only.
type namedOrgsClient struct {
	capi.OrganizationsClient

	guids map[string]string
}

func (s *namedOrgsClient) Get(_ context.Context, _ string) (*capi.Organization, error) {
	return nil, capi.ErrNotFound
}

func (s *namedOrgsClient) List(_ context.Context, params *capi.QueryParams, _ ...capi.OrganizationListOption) (*capi.ListResponse[capi.Organization], error) {
	name := params.Filters["names"][0]

	return &capi.ListResponse[capi.Organization]{
		Resources: []capi.Organization{{Resource: capi.Resource{GUID: s.guids[name]}, Name: name}},
	}, nil
}

func newNamedSegmentClient() (*fakeClient, *recordingIsoSegmentsClient) {
	segments := &recordingIsoSegmentsClient{
		getErr: capi.ErrNotFound,
		listResult: &capi.ListResponse[capi.IsolationSegment]{
			Resources: []capi.IsolationSegment{{Resource: capi.Resource{GUID: "iso-guid-3"}, Name: "edge"}},
		},
	}
	orgs := &namedOrgsClient{guids: map[string]string{"alpha": "alpha-guid", "beta": "beta-guid"}}

	return &fakeClient{isolationSegments: segments, organizations: orgs}, segments
}

func TestIsolationSegmentsEntitleOrgs(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	client, segments := newNamedSegmentClient()
	withStubClient(t, client)

	out, err := runCommand(t, newIsolationSegmentsEntitleOrgsCommand(), "edge", "--orgs", "alpha,beta")
	require.NoError(t, err)
	assert.Equal(t, "iso-guid-3", segments.entitledGUID)
	assert.Equal(t, []string{"alpha-guid", "beta-guid"}, segments.entitledOrgs)
	assert.Contains(t, out, "entitled 2 organizations to isolation segment 'edge'")
}

func TestIsolationSegmentsRevokeOrg(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	client, segments := newNamedSegmentClient()
	withStubClient(t, client)

	out, err := runCommand(t, newIsolationSegmentsRevokeOrgCommand(), "edge", "beta")
	require.NoError(t, err)
	assert.Equal(t, "iso-guid-3", segments.revokedGUID)
	assert.Equal(t, "beta-guid", segments.revokedOrg)
	assert.Contains(t, out, "revoked organization 'beta' from isolation segment 'edge'")
}

func TestIsolationSegmentsListOrgs_FetchesAllPages(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	client, segments := newNamedSegmentClient()
	segments.orgs = []capi.Organization{{Name: "first-org"}, {Name: "second-org"}}

	withStubClient(t, client)

	out, err := runCommand(t, newIsolationSegmentsListOrgsCommand(), "edge")
	require.NoError(t, err)
	assert.Contains(t, out, "first-org")
	assert.NotContains(t, out, "second-org")

	out, err = runCommand(t, newIsolationSegmentsListOrgsCommand(), "edge", "--all")
	require.NoError(t, err)
	assert.Contains(t, out, "first-org")
	assert.Contains(t, out, "second-org")
}

// guidSpacesClient returns a space for each GUID in the filter.
type guidSpacesClient struct {
	capi.SpacesClient

	calls int
}

func (s *guidSpacesClient) List(_ context.Context, params *capi.QueryParams, _ ...capi.SpaceListOption) (*capi.ListResponse[capi.Space], error) {
	s.calls++

	list := &capi.ListResponse[capi.Space]{}
	for _, guid := range params.Filters["guids"] {
		list.Resources = append(list.Resources, capi.Space{Resource: capi.Resource{GUID: guid}, Name: "name-of-" + guid})
	}

	return list, nil
}

func TestIsolationSegmentsListSpaces(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	client, segments := newNamedSegmentClient()
	spaces := &guidSpacesClient{}
	client.spaces = spaces

	for i := range constants.StandardPageSize + 1 {
		segments.spaces = append(segments.spaces, capi.RelationshipData{GUID: fmt.Sprintf("space-%03d", i)})
	}

	withStubClient(t, client)

	out, err := runCommand(t, newIsolationSegmentsListSpacesCommand(), "edge")
	require.NoError(t, err)
	assert.Equal(t, "iso-guid-3", segments.spacesGUID)
	assert.Equal(t, 2, spaces.calls)
	assert.Contains(t, out, "name-of-space-000")
	assert.Contains(t, out, fmt.Sprintf("name-of-space-%03d", constants.StandardPageSize))
}

func TestIsolationSegmentsListSpaces_PropagatesError(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	client, segments := newNamedSegmentClient()
	segments.spacesErr = errClientBoom

	withStubClient(t, client)

	_, err := runCommand(t, newIsolationSegmentsListSpacesCommand(), "edge")
	require.ErrorIs(t, err, errClientBoom)
}
