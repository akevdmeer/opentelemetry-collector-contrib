# FluxNinja OpenTelemetry Collector Fork Patches

This directory contains the FluxNinja-specific patches for the `k8sattributesprocessor` in `opentelemetry-collector-contrib`.

## Overview

These patches add **Kubernetes workload selector functionality** to the k8sattributesprocessor, allowing Aperture to filter telemetry data by pod owner resources (Deployment, Job, CronJob, DaemonSet, StatefulSet, etc.).

## Patch Files

### New Files to Add

| File | Description |
|------|-------------|
| `processor/k8sattributesprocessor/config_selectors.go` | `SelectorConfig` type definition |
| `processor/k8sattributesprocessor/options_selectors.go` | `withSelectors()` option function |
| `processor/k8sattributesprocessor/internal/kube/selector.go` | `Selector` type and matching logic |

### Files to Modify

| File | Changes Required |
|------|------------------|
| `processor/k8sattributesprocessor/config.go` | Add `Selectors []SelectorConfig` field to `Config` struct |
| `processor/k8sattributesprocessor/factory.go` | Add `withSelectors(oCfg.Selectors)` call in `createProcessorOpts()` |
| `processor/k8sattributesprocessor/processor.go` | Add `selectors []kube.Selector` field and pass to `kube.New()` |
| `processor/k8sattributesprocessor/internal/kube/client.go` | Add `Selectors []Selector` field and call `ShouldIgnorePodBySelector()` in `shouldIgnorePod()` |

## How to Apply Patches

### Step 1: Clone the upstream repository at target version

```bash
git clone --branch v0.115.0 https://github.com/open-telemetry/opentelemetry-collector-contrib.git
cd opentelemetry-collector-contrib
git checkout -b fn-patches-v0.115.0
```

### Step 2: Copy the new files

```bash
cp path/to/aperture/otel-fork-patches/processor/k8sattributesprocessor/config_selectors.go \
   processor/k8sattributesprocessor/

cp path/to/aperture/otel-fork-patches/processor/k8sattributesprocessor/options_selectors.go \
   processor/k8sattributesprocessor/

cp path/to/aperture/otel-fork-patches/processor/k8sattributesprocessor/internal/kube/selector.go \
   processor/k8sattributesprocessor/internal/kube/
```

### Step 3: Modify config.go

Add the `Selectors` field to the `Config` struct after the `Filter` field:

```go
// Filter section allows specifying filters to filter
// pods by labels, fields, namespaces, nodes, etc.
Filter FilterConfig `mapstructure:"filter"`

// Selectors section allows specifying selectors to select
// pods by owner resources (Deployment, Job, CronJob, etc.).
// This is a FluxNinja extension.
Selectors []SelectorConfig `mapstructure:"selectors"`
```

### Step 4: Modify factory.go

Add in `createProcessorOpts()` after the filter options:

```go
opts = append(opts, withFilterFields(oCfg.Filter.Fields...))
opts = append(opts, withAPIConfig(oCfg.APIConfig))

// selectors (FluxNinja extension)
opts = append(opts, withSelectors(oCfg.Selectors))
```

### Step 5: Modify processor.go

Add the `selectors` field to `kubernetesprocessor`:

```go
type kubernetesprocessor struct {
    // ... existing fields ...
    selectors    []kube.Selector  // FluxNinja extension
}
```

Pass selectors to `kube.New()` call (add after `filters` parameter):

```go
c.kc, err = kube.New(
    c.telemetrySettings,
    c.apiConfig,
    c.rules,
    c.filters,
    c.selectors,  // FluxNinja extension
    c.podAssociations,
    // ... rest of parameters ...
)
```

### Step 6: Modify internal/kube/client.go

Add `Selectors` field to `WatchClient`:

```go
type WatchClient struct {
    // ... existing fields ...
    Selectors    []Selector  // FluxNinja extension
}
```

Update the `New()` function signature to accept selectors:

```go
func New(
    set component.TelemetrySettings,
    apiCfg k8sconfig.APIConfig,
    rules ExtractionRules,
    filters Filters,
    selectors []Selector,  // FluxNinja extension
    associations []Association,
    // ... rest of parameters ...
)
```

Initialize selectors in the `WatchClient`:

```go
c := &WatchClient{
    // ... existing initialization ...
    Selectors: selectors,  // FluxNinja extension
}
```

Add selector check in `shouldIgnorePod()` before the final `return false`:

```go
func (c *WatchClient) shouldIgnorePod(pod *api_v1.Pod) bool {
    // ... existing checks ...

    // Check if the pod doesn't match any selector (FluxNinja extension)
    if ShouldIgnorePodBySelector(pod, c.Selectors) {
        return true
    }

    return false
}
```

### Step 7: Update tests

Update `client_test.go` to include selectors in the `newFakeClient` signature and `fakeClient` struct.

### Step 8: Build and test

```bash
cd processor/k8sattributesprocessor
go build ./...
go test ./...
```

### Step 9: Tag and push

```bash
git add -A
git commit -m "Add FluxNinja selector patches for k8sattributesprocessor"
# Create tags for all modules (use the create-tags.sh script)
./scripts/create-tags.sh v0.115.0-fn.patch.1
git push origin fn-patches-v0.115.0 --tags
```

## Configuration Example

Once the patched fork is deployed, you can use selectors in the k8sattributesprocessor configuration:

```yaml
processors:
  k8sattributes:
    # Only process telemetry from specific deployments
    selectors:
      - namespace: "production"
        kind: "Deployment"
        name: "my-app"
      - namespace: "production"
        kind: "Deployment"
        name: "my-other-app"
    
    # Standard k8sattributes configuration
    extract:
      metadata:
        - k8s.namespace.name
        - k8s.pod.name
        - k8s.deployment.name
```

## Selector Matching Logic

- **OR Logic**: A pod matches if it matches **any** of the configured selectors
- **Empty Fields**: An empty field in a selector matches any value (wildcard)
- **No Selectors**: If no selectors are configured, all pods are processed (no filtering)
- **Owner References**: Selectors match against the pod's owner references (e.g., the Deployment that owns the ReplicaSet that owns the pod)

## Why This Fork Exists

The upstream `k8sattributesprocessor` provides filtering by:
- Namespace
- Node
- Pod labels
- Pod fields

However, it does **not** support filtering by owner resources (Deployment, Job, etc.). The Aperture project needs this functionality to:

1. **Filter metrics by workload** - Only process telemetry from specific Deployments
2. **Reduce noise** - Drop telemetry from unrelated pods in shared namespaces
3. **Target specific services** - Apply Aperture policies to specific workloads based on their K8s ownership hierarchy

## Upstream Contribution

Consider contributing this feature upstream to `open-telemetry/opentelemetry-collector-contrib`. This would:
- Eliminate the need to maintain a fork
- Benefit the wider community
- Get community review and improvements

See: https://github.com/open-telemetry/opentelemetry-collector-contrib/blob/main/CONTRIBUTING.md