//nolint:testpackage // RunE behavior tests need the unexported newClientFunc seam and command constructors
package commands

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// recordingServiceInstancesClient records the body of an update.
type recordingServiceInstancesClient struct {
	capi.ServiceInstancesClient

	request *capi.ServiceInstanceUpdateRequest
}

func (s *recordingServiceInstancesClient) Get(_ context.Context, guid string, _ ...capi.ServiceInstanceGetOption) (*capi.ServiceInstance, error) {
	return &capi.ServiceInstance{Resource: capi.Resource{GUID: guid}, Name: "db", Type: UserProvided}, nil
}

func (s *recordingServiceInstancesClient) Update(_ context.Context, _ string, request *capi.ServiceInstanceUpdateRequest) (any, error) {
	s.request = request

	return &capi.ServiceInstance{Name: "db"}, nil
}

func TestServicesUpdate_Tags(t *testing.T) { //nolint:paralleltest // serial: swaps process-global os.Stdout, viper, and newClientFunc
	tests := map[string]struct {
		args []string
		want string
	}{
		"untouched": {nil, `{}`},
		"replaced":  {[]string{"--tags=sql", "--tags=prod"}, `{"tags":["sql","prod"]}`},
		"removed":   {[]string{"--tags="}, `{"tags":[]}`},
	}

	for name, test := range tests { //nolint:paralleltest // serial: shares process-global state
		t.Run(name, func(t *testing.T) {
			services := &recordingServiceInstancesClient{}
			withStubClient(t, &fakeClient{serviceInstances: services})

			_, err := runCommand(t, newServicesUpdateCommand(), append([]string{"db-guid"}, test.args...)...)
			require.NoError(t, err)

			body, err := json.Marshal(services.request)
			require.NoError(t, err)
			assert.JSONEq(t, test.want, string(body))
		})
	}
}
