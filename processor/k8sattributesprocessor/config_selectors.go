// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package k8sattributesprocessor

// SelectorConfig allows specifying a selector to filter pods by owner resources.
// This is a FluxNinja extension to the k8sattributesprocessor.
// When selectors are configured, only pods matching at least one selector will be processed.
// Pods not matching any selector will be ignored (telemetry dropped).
type SelectorConfig struct {
	// Namespace is the Kubernetes namespace that the resource belongs to.
	// If empty, matches any namespace.
	Namespace string `mapstructure:"namespace"`

	// Name is the Kubernetes resource name (owner name, e.g., Deployment name).
	// If empty, matches any name.
	Name string `mapstructure:"name"`

	// APIVersion is the API version of Kubernetes resource (e.g., "apps/v1").
	// If empty, matches any API version.
	APIVersion string `mapstructure:"api_version"`

	// Kind is the Kubernetes resource type (e.g., Deployment, Job, CronJob, ReplicaSet, DaemonSet, StatefulSet).
	// If empty, matches any kind.
	Kind string `mapstructure:"kind"`
}

// IsEmpty returns true if all selector fields are empty.
func (s *SelectorConfig) IsEmpty() bool {
	return s.Namespace == "" && s.Name == "" && s.APIVersion == "" && s.Kind == ""
}

// SelectorsEnabled returns true if selectors are configured and should be used for filtering.
func SelectorsEnabled(selectors []SelectorConfig) bool {
	return len(selectors) > 0
}
