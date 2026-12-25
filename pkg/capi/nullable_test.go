package capi_test

import (
	"encoding/json"
	"testing"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

type nullableHolder struct {
	Limit capi.Nullable[int] `json:"limit,omitzero" yaml:"limit,omitempty"`
}

func TestNullable_JSONRoundTrip(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		field capi.Nullable[int]
		wire  string
	}{
		{"unchanged", capi.Nullable[int]{}, `{}`},
		{"null", capi.Null[int](), `{"limit":null}`},
		{"value", capi.NewNullable(5), `{"limit":5}`},
		{"zero is a value", capi.NewNullable(0), `{"limit":0}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			data, err := json.Marshal(nullableHolder{Limit: test.field})
			require.NoError(t, err)
			assert.JSONEq(t, test.wire, string(data))

			var got nullableHolder

			require.NoError(t, json.Unmarshal([]byte(test.wire), &got))
			assert.Equal(t, test.field, got.Limit)
		})
	}
}

func TestNullable_YAML(t *testing.T) {
	t.Parallel()

	tests := []struct {
		field capi.Nullable[int]
		wire  string
	}{
		{capi.Nullable[int]{}, "{}\n"},
		{capi.Null[int](), "limit: null\n"},
		{capi.NewNullable(5), "limit: 5\n"},
	}

	for _, test := range tests {
		data, err := yaml.Marshal(nullableHolder{Limit: test.field})
		require.NoError(t, err)
		assert.Equal(t, test.wire, string(data))
	}

	var got nullableHolder

	require.NoError(t, yaml.Unmarshal([]byte("limit: 5\n"), &got))
	assert.Equal(t, capi.NewNullable(5), got.Limit)
}

func TestNullable_Accessors(t *testing.T) {
	t.Parallel()

	value, ok := capi.NewNullable("x").Get()
	assert.Equal(t, "x", value)
	assert.True(t, ok)

	_, ok = capi.Null[string]().Get()
	assert.False(t, ok)
	assert.True(t, capi.Null[string]().IsNull())
	assert.False(t, capi.Null[string]().IsZero())
	assert.True(t, capi.Nullable[string]{}.IsZero())
}

func TestNullable_RejectsWrongType(t *testing.T) {
	t.Parallel()

	var got nullableHolder

	require.Error(t, json.Unmarshal([]byte(`{"limit":"five"}`), &got))
}
