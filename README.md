# kserve-watcher

A standalone Go tool that watches [KServe](https://kserve.github.io/website/) CRDs (InferenceService and ServingRuntime) on a Kubernetes cluster and logs AI workload metadata as structured JSON.

Uses the same `DynamicSharedInformerFactory` pattern that Kubernetes controllers use for watching custom resources.

## What it does

- Connects to a Kubernetes cluster (kubeconfig or in-cluster)
- Watches `InferenceService` (`serving.kserve.io/v1beta1`) and `ServingRuntime` (`serving.kserve.io/v1alpha1`)
- Extracts AI workload metadata on create/update/delete events
- Logs structured JSON output for each event

## Prerequisites

- Go 1.26+
- Access to a Kubernetes cluster with KServe or Red Hat OpenShift AI installed
- kubeconfig configured (or run in-cluster)

## Build and Run

```bash
make build
./bin/kserve-watcher
```

Config resolution order: `--kube-config` flag, `KUBECONFIG` env var, `~/.kube/config`, in-cluster config.

```bash
./bin/kserve-watcher --kube-config /path/to/kubeconfig
```

### Deploy on-cluster

```bash
# Cross-compile for linux and build the container image
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o kserve-watcher ./cmd/watcher
podman build --platform linux/amd64 -t quay.io/<your-org>/kserve-watcher:latest .
podman push quay.io/<your-org>/kserve-watcher:latest

# Update the image in deploy/deployment.yaml, then:
oc apply -f deploy/rbac.yaml
oc apply -f deploy/deployment.yaml

# View logs
oc logs -n kserve-watcher -l app=kserve-watcher -f
```

## Extracted Fields

### InferenceService
- Name, namespace, model format, storage URI
- Runtime reference, GPU/CPU/memory requests
- Deployment mode (annotation), ready status, model state

### ServingRuntime
- Name, namespace, container image
- Supported model formats, API protocol (annotation)
- Template name (annotation)

## Architecture

```
cmd/watcher/main.go        Entry point, flags, signal handling
pkg/client/client.go        Kubernetes client setup (kubeconfig or in-cluster)
pkg/kserve/resources.go     GVR definitions for KServe CRDs
pkg/watcher/watcher.go      DynamicSharedInformerFactory setup and run loop
pkg/watcher/handler.go      Event handlers (OnAdd/OnUpdate/OnDelete)
pkg/extractor/              Typed field extraction from KServe structs
pkg/model/types.go          Internal metadata types
```

The flow mirrors standard Kubernetes controller patterns:
1. Create dynamic client via `dynamic.NewForConfig(restConfig)`
2. Create `DynamicSharedInformerFactory` with no resync period
3. Create informers via `sif.ForResource(gvr).Informer()`
4. Add event handlers implementing `OnAdd`/`OnUpdate`/`OnDelete`
5. Convert unstructured to typed via `runtime.DefaultUnstructuredConverter.FromUnstructured()`
6. Extract fields, log structured output
