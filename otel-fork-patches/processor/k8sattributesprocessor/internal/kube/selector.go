// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package kube

import (
	api_v1 "k8s.io/api/core/v1"
	meta_v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Selector represents a single selector for filtering pods by owner resources.
// This is a FluxNinja extension to filter telemetry by Kubernetes workload ownership.
type Selector struct {
	// Namespace is the Kubernetes namespace that the resource belongs to.
	Namespace string

	// Name is the Kubernetes resource name (owner name).
	Name string

	// APIVersion is the API version of Kubernetes resource.
	APIVersion string

	// Kind is the Kubernetes resource type (e.g., Deployment, Job, CronJob).
	Kind string
}

// IsEmpty returns true if all selector fields are empty.
func (s *Selector) IsEmpty() bool {
	return s.Namespace == "" && s.Name == "" && s.APIVersion == "" && s.Kind == ""
}

// MatchesOwnerReference checks if the selector matches the given owner reference.
// Empty selector fields are treated as wildcards (match anything).
func (s *Selector) MatchesOwnerReference(ref meta_v1.OwnerReference) bool {
	if s.Kind != "" && s.Kind != ref.Kind {
		return false
	}
	if s.Name != "" && s.Name != ref.Name {
		return false
	}
	if s.APIVersion != "" && s.APIVersion != ref.APIVersion {
		return false
	}
	return true
}

// MatchesPod checks if the selector matches the given pod.
// The selector matches if:
// 1. The namespace matches (or selector namespace is empty)
// 2. At least one owner reference matches the selector's Kind/Name/APIVersion
//
// If the selector has no Kind/Name/APIVersion specified, it only filters by namespace.
func (s *Selector) MatchesPod(pod *api_v1.Pod) bool {
	// Check namespace first
	if s.Namespace != "" && s.Namespace != pod.Namespace {
		return false
	}

	// If no owner criteria specified, namespace match is sufficient
	if s.Kind == "" && s.Name == "" && s.APIVersion == "" {
		return true
	}

	// Check owner references
	for _, ref := range pod.OwnerReferences {
		if s.MatchesOwnerReference(ref) {
			return true
		}
	}

	return false
}

// MatchSelectors checks if the pod matches any of the given selectors.
// Returns true if selectors are empty (no filtering) or if at least one selector matches.
// Returns false if selectors are configured but none match (pod should be ignored).
func MatchSelectors(pod *api_v1.Pod, selectors []Selector) bool {
	// No selectors configured means no filtering - process all pods
	if len(selectors) == 0 {
		return true
	}

	// Check if pod matches any selector (OR logic)
	for i := range selectors {
		if selectors[i].MatchesPod(pod) {
			return true
		}
	}

	// No selector matched - pod should be ignored
	return false
}

// ShouldIgnorePodBySelector returns true if the pod should be ignored based on selectors.
// This is the inverse of MatchSelectors for use in shouldIgnorePod logic.
func ShouldIgnorePodBySelector(pod *api_v1.Pod, selectors []Selector) bool {
	return !MatchSelectors(pod, selectors)
}

// GetSelectorNamespaces returns a deduplicated list of namespaces from selectors.
// If any selector has an empty namespace (meaning all namespaces), returns nil
// to indicate that all namespaces should be watched.
func GetSelectorNamespaces(selectors []Selector) []string {
	if len(selectors) == 0 {
		return nil
	}

	namespaceSet := make(map[string]struct{})
	for _, s := range selectors {
		if s.Namespace == "" {
			// Empty namespace means watch all namespaces
			return nil
		}
		namespaceSet[s.Namespace] = struct{}{}
	}

	namespaces := make([]string, 0, len(namespaceSet))
	for ns := range namespaceSet {
		namespaces = append(namespaces, ns)
	}
	return namespaces
}
