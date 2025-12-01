// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package k8sattributesprocessor

import (
	"github.com/open-telemetry/opentelemetry-collector-contrib/processor/k8sattributesprocessor/internal/kube"
)

// withSelectors sets the selectors configuration for filtering pods by owner resources.
// This is a FluxNinja extension to the k8sattributesprocessor.
func withSelectors(selectorConfigs []SelectorConfig) option {
	return func(p *kubernetesprocessor) error {
		selectors := make([]kube.Selector, 0, len(selectorConfigs))
		for _, sc := range selectorConfigs {
			selectors = append(selectors, kube.Selector{
				Namespace:  sc.Namespace,
				Name:       sc.Name,
				APIVersion: sc.APIVersion,
				Kind:       sc.Kind,
			})
		}
		p.selectors = selectors
		return nil
	}
}
