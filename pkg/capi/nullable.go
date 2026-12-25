package capi

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Nullable is a field of an update request that can be left alone, set to a
// value, or reset. The API treats a missing key and an explicit null
// differently, and a pointer can only express one of the two.
//
//   - The zero value leaves the field unchanged. It is not sent.
//   - NewNullable(v) sets the field to v.
//   - Null[T]() sends null, which resets the field to its default or removes
//     a limit.
//
// Decoding JSON keeps the difference as well, so a request that was read from
// a JSON body forwards an explicit null instead of dropping it. A YAML decoder
// skips null values, so an explicit null in YAML reads as unchanged.
//
// A Nullable field needs the omitzero JSON option and the omitempty YAML
// option, or the zero value is sent as null.
type Nullable[T any] struct {
	value T
	state nullableState
}

type nullableState uint8

const (
	nullableUnset nullableState = iota
	nullableNull
	nullableValue
)

// NewNullable returns a Nullable that sets a field to v.
func NewNullable[T any](v T) Nullable[T] {
	return Nullable[T]{value: v, state: nullableValue}
}

// Null returns a Nullable that resets a field by sending null.
func Null[T any]() Nullable[T] {
	return Nullable[T]{state: nullableNull}
}

// Get returns the value and whether there is one. It reports false both for
// a field that is left unchanged and for an explicit null.
func (n Nullable[T]) Get() (T, bool) { //nolint:ireturn // T is the caller's type, not an interface
	return n.value, n.state == nullableValue
}

// IsNull reports whether the field is reset by sending null.
func (n Nullable[T]) IsNull() bool {
	return n.state == nullableNull
}

// IsZero reports whether the field is left unchanged. The JSON and YAML
// encoders use it to leave the field out.
func (n Nullable[T]) IsZero() bool {
	return n.state == nullableUnset
}

// MarshalJSON implements json.Marshaler.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if n.state != nullableValue {
		return []byte("null"), nil
	}

	data, err := json.Marshal(n.value)
	if err != nil {
		return nil, fmt.Errorf("encoding nullable value: %w", err)
	}

	return data, nil
}

// UnmarshalJSON implements json.Unmarshaler.
func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		*n = Null[T]()

		return nil
	}

	var value T

	err := json.Unmarshal(data, &value)
	if err != nil {
		return fmt.Errorf("decoding nullable value: %w", err)
	}

	*n = NewNullable(value)

	return nil
}

// MarshalYAML implements yaml.Marshaler.
func (n Nullable[T]) MarshalYAML() (any, error) {
	if n.state != nullableValue {
		return nil, nil //nolint:nilnil // nil is how a YAML marshaler writes null
	}

	return n.value, nil
}

// UnmarshalYAML implements the function form of yaml.Unmarshaler.
func (n *Nullable[T]) UnmarshalYAML(unmarshal func(any) error) error {
	var value T

	err := unmarshal(&value)
	if err != nil {
		return fmt.Errorf("decoding nullable value: %w", err)
	}

	*n = NewNullable(value)

	return nil
}
