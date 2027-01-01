# `k8s.io` Redirector on GKE Gateway + Service Extensions (`GCPWasmPlugin`)

This directory implements the `k8s.io` vanity redirector and `?go-get=1` responder (from [`apps/k8s-io/configmap-nginx.yaml`](../../../apps/k8s-io/configmap-nginx.yaml)) on `gke-aaa` using **GKE Gateway API** (`gke-l7-global-external-managed`) and **Cloud Load Balancing Service Extensions** (`GCPTrafficExtension` + `GCPWasmPlugin`).

## Architecture

- [`gateway.yaml`](./gateway.yaml): Configures the global external Application Load Balancer (`gke-l7-global-external-managed`), binding both IPv4 (`redirector-v4-prod`) and IPv6 (`redirector-v6-prod`) static addresses and a Certificate Manager map (`kubernetes-certificates`).
- [`wasm-extension.yaml`](./wasm-extension.yaml): Defines the `GCPWasmPlugin` pointing to the compiled Go Proxy-Wasm OCI artifact in Artifact Registry, and attaches it to the `Gateway` via `GCPTrafficExtension`.
- [`wasm/redirects.yaml`](./wasm/redirects.yaml): Declarative YAML configuration containing all host rules, exact/prefix/regex matchers, capture-group substitutions (`${repo}`, `${ver}`, etc.), `?go-get=1` metadata templates, and static replies.
- [`wasm/`](./wasm): Go (`GOOS=wasip1 GOARCH=wasm`) `proxy-wasm-go-sdk` plugin. At startup (`OnPluginStart`), it reads runtime YAML configuration via `proxywasm.GetPluginConfiguration()` (when supplied via Service Extensions `plugin.config` / Envoy plugin configuration) and falls back to the embedded `redirects.yaml` (`//go:embed redirects.yaml`).
- [`httproute.yaml`](./httproute.yaml): Backendless `HTTPRoute` (`RequestRedirect` to `https://kubernetes.io`) so GKE Gateway programs the URL map with zero Kubernetes backend Pods/Services.

## Building & Testing the Go Wasm Plugin

Requires **Go 1.24+** (standard Go toolchain `GOOS=wasip1 GOARCH=wasm -buildmode=c-shared`, no TinyGo/CGo needed).

The Docker build runs the Go builder on the build machine's platform and cross-compiles the plugin for `wasip1/wasm`.

```bash
cd kubernetes/gke-aaa/redirector/wasm

# Run Go unit tests against redirects.yaml
make test

# Compile plugin.wasm locally
make build-wasm

# Build and push the Wasm OCI image (and optional plugin.config OCI image) to Artifact Registry
make push-wasm IMAGE_REPO=us-central1-docker.pkg.dev/kubernetes-public/wasm-plugins/k8s-io-redirector TAG=v1
make push-config CONFIG_IMAGE_REPO=us-central1-docker.pkg.dev/kubernetes-public/wasm-plugins/k8s-io-redirector-config TAG=v1

# Run locally under Envoy on :8080
make envoy-test

# Testing a redirect
## 302 → https://kubernetes.io/blog/example-post
curl -sS -D - -o /dev/null \
  -H 'Host: blog.k8s.io' \
  http://localhost:8080/example-post
```
