# Copyright 2026 The Kubernetes Authors.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

IMAGE_REPO ?= us-central1-docker.pkg.dev/kubernetes-public/images/wasm-redirector
CONFIG_IMAGE_REPO ?= us-central1-docker.pkg.dev/kubernetes-public/wasm-plugins/k8s-io-redirector-config
TAG ?= v1

.PHONY: test
test:
	go test -v ./...

.PHONY: build-wasm
build-wasm:
	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm .

.PHONY: push-wasm
push-wasm:
	docker buildx build -f Dockerfile \
		--platform wasip1/wasm \
		-t $(IMAGE_REPO):$(TAG) \
		--push .

.PHONY: push-config
push-config:
	docker buildx build -f Dockerfile.config \
		--platform linux/amd64 \
		-t $(CONFIG_IMAGE_REPO):$(TAG) \
		--push .

.PHONY: envoy-test
envoy-test: build-wasm
	docker run --rm -p 8080:80 \
		-v $(CURDIR)/plugin.wasm:/plugin.wasm:ro \
		-v $(CURDIR)/redirects.yaml:/etc/envoy/redirects.yaml:ro \
		-v $(CURDIR)/envoy-test.yaml:/etc/envoy/envoy.yaml:ro \
		envoyproxy/envoy:v1.33-latest
