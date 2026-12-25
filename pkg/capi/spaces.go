package capi

// SpaceIncludedResources represents included resources in a space response.
type SpaceIncludedResources struct {
	Organizations []Organization `json:"organizations,omitempty" yaml:"organizations,omitempty"`
	Spaces        []Space        `json:"spaces,omitempty"        yaml:"spaces,omitempty"`
}
