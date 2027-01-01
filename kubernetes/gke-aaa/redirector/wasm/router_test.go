/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"os"
	"strings"
	"testing"
)

func TestRedirectsYAMLParity(t *testing.T) {
	raw, err := os.ReadFile("redirects.yaml")
	if err != nil {
		t.Fatalf("failed reading redirects.yaml: %v", err)
	}
	router, err := LoadRouter(raw)
	if err != nil {
		t.Fatalf("LoadRouter failed: %v", err)
	}

	redirectCases := []struct {
		host   string
		path   string
		scheme string
		status uint32
		loc    string
	}{
		// Main site & protocol upgrades
		{"k8s.io", "/", "http", 301, "https://k8s.io/"},
		{"k8s.io", "/kubernetes?go-get=1", "http", 301, "https://k8s.io/kubernetes?go-get=1"},
		{"k8s.io", "/", "https", 301, "https://kubernetes.io/"},
		{"k8s.io", "/docs/home", "https", 301, "https://kubernetes.io/docs/home"},
		{"k8s.io", "/promo-tools/promotion/v1", "https", 302, "https://github.com/kubernetes-sigs/promo-tools/blob/main/docs/promotion-predicate.md"},
		{"k8s.io", "/promo-tools/verifier/v1", "http", 302, "https://github.com/kubernetes-sigs/promo-tools/blob/main/docs/image-promotion.md#verification-summaries"},
		{"x-k8s.io", "/anything", "https", 301, "https://kubernetes.io"},

		// sigs.k8s.io / sigs.kubernetes.io
		{"sigs.k8s.io", "/example?go-get=1", "http", 301, "https://sigs.k8s.io/example?go-get=1"},
		{"sigs.k8s.io", "/", "https", 301, "https://github.com/kubernetes-sigs/"},
		{"sigs.k8s.io", "/controller-runtime", "https", 301, "https://github.com/kubernetes-sigs/controller-runtime"},
		{"sigs.k8s.io", "/controller-runtime/", "https", 301, "https://github.com/kubernetes-sigs/controller-runtime/"},
		{"sigs.kubernetes.io", "/controller-runtime/README.md", "https", 301, "https://github.com/kubernetes-sigs/controller-runtime/blob/master/README.md"},

		// Package & blog domains
		{"apt.k8s.io", "/", "https", 302, "https://kubernetes.io/blog/2023/08/31/legacy-package-repository-deprecation/"},
		{"yum.kubernetes.io", "/", "http", 302, "https://kubernetes.io/blog/2023/08/31/legacy-package-repository-deprecation/"},
		{"pkgs.k8s.io", "/", "https", 302, "https://kubernetes.io/blog/2023/08/15/pkgs-k8s-io-introduction/"},
		{"packages.k8s.io", "/core:/stable:/v1.31/deb/", "https", 302, "https://prod-cdn.packages.k8s.io/repositories/isv:/kubernetes:/core:/stable:/v1.31/deb/"},
		{"blog.k8s.io", "/2024/01/post", "https", 302, "https://kubernetes.io/blog/2024/01/post"},

		// CI, changelog, code, conduct
		{"changelog.k8s.io", "/", "https", 302, "https://github.com/kubernetes/kubernetes/blob/master/CHANGELOG/README.md"},
		{"changelog.k8s.io", "/v1.31.0", "https", 302, "https://github.com/kubernetes/kubernetes/releases/tag/v1.31.0"},
		{"ci-test.kubernetes.io", "/", "https", 302, "https://console.developers.google.com/storage/browser/kubernetes-jenkins/logs"},
		{"ci-test.kubernetes.io", "/e2e/", "https", 302, "https://console.developers.google.com/storage/browser/kubernetes-jenkins/logs/e2e"},
		{"ci-test.kubernetes.io", "/e2e/1234/build-log.txt", "https", 302, "https://storage.cloud.google.com/kubernetes-jenkins/logs/e2e/1234/build-log.txt"},
		{"code.k8s.io", "/pkg/kubelet", "https", 302, "https://github.com/kubernetes/kubernetes/tree/master/pkg/kubelet"},
		{"conduct.k8s.io", "/code-of-conduct.md", "https", 302, "https://github.com/kubernetes/community/tree/master/committee-code-of-conduct/code-of-conduct.md"},

		// Docs, examples, git
		{"docs.k8s.io", "/", "https", 302, "https://kubernetes.io/docs/"},
		{"docs.k8s.io", "/v1.31", "https", 302, "https://kubernetes.io/docs"},
		{"docs.k8s.io", "/v1.31/concepts/overview", "https", 302, "https://kubernetes.io/docs/concepts/overview"},
		{"docs.k8s.io", "/concepts/overview", "https", 302, "https://kubernetes.io/docs/concepts/overview"},
		{"examples.k8s.io", "/", "https", 302, "https://github.com/kubernetes/examples/tree/master/"},
		{"examples.k8s.io", "/v1.31", "https", 302, "https://github.com/kubernetes/kubernetes/tree/release-1.31/examples"},
		{"examples.k8s.io", "/v1.31/pods/pod.yaml", "https", 302, "https://github.com/kubernetes/kubernetes/tree/release-1.31/examples/pods/pod.yaml"},
		{"git.k8s.io", "/", "https", 302, "https://github.com/kubernetes/"},
		{"git.k8s.io", "/k8s.io", "https", 302, "https://github.com/kubernetes/k8s.io/"},
		{"git.k8s.io", "/k8s.io/", "https", 302, "https://github.com/kubernetes/k8s.io/"},
		{"git.k8s.io", "/k8s.io/OWNERS", "https", 302, "https://github.com/kubernetes/k8s.io/blob/master/OWNERS"},

		// go.k8s.io (static, query strings, fragments, captures)
		{"go.k8s.io", "/bot-commands", "https", 302, "https://prow.k8s.io/command-help"},
		{"go.k8s.io", "/good-first-issue", "https", 302, "https://github.com/search?q=org%3Akubernetes+org%3Akubernetes-sigs+org%3Akubernetes-csi+org%3Akubernetes-client+is%3Aopen+is%3Aissue+label%3A%22good+first+issue%22+no%3Aassignee"},
		{"go.k8s.io", "/owners/thockin", "https", 302, "https://cs.k8s.io/?q=thockin&i=fosho&files=OWNERS&excludeFiles=vendor%2F&repos="},
		{"go.k8s.io", "/contact/sig-k8s-infra", "https", 302, "https://github.com/kubernetes/community/tree/master/sig-k8s-infra#contact"},
		{"go.k8s.io", "/redirects", "https", 302, "https://github.com/kubernetes/k8s.io/tree/main/apps/k8s-io/README.md#redirections"},

		// Issues, KEPs, PRs, Releases, SBOM, Community links
		{"issues.k8s.io", "/12345", "https", 302, "https://github.com/kubernetes/kubernetes/issues/12345"},
		{"kep.k8s.io", "/4321", "https", 302, "https://github.com/kubernetes/enhancements/issues/4321"},
		{"pr.k8s.io", "/", "https", 302, "https://github.com/kubernetes/kubernetes/pulls"},
		{"pr.k8s.io", "/99999", "https", 302, "https://github.com/kubernetes/kubernetes/pull/99999"},
		{"rel.k8s.io", "/", "https", 302, "https://github.com/kubernetes/kubernetes/releases"},
		{"rel.k8s.io", "/v1.31", "https", 302, "https://github.com/kubernetes/sig-release/tree/master/releases/release-1.31"},
		{"rel.k8s.io", "/v1.31/team", "https", 302, "https://github.com/kubernetes/sig-release/tree/master/releases/release-1.31/links.md#team"},
		{"rel.k8s.io", "/v1.31.0/README.md", "https", 302, "https://github.com/kubernetes/kubernetes/tree/v1.31.0/README.md"},
		{"sbom.k8s.io", "/v1.31.0/release.sha256", "https", 302, "https://dl.k8s.io/release/v1.31.0/kubernetes-release.spdx.sha256"},
		{"sbom.k8s.io", "/v1.31.0/source", "https", 302, "https://dl.k8s.io/release/v1.31.0/kubernetes-source.spdx"},
		{"slack.k8s.io", "/any", "https", 302, "https://inviter.co/kubernetes"},
		{"submit-queue.k8s.io", "/", "https", 302, "https://prow.k8s.io/tide"},
		{"yt.k8s.io", "/", "https", 302, "https://www.youtube.com/c/kubernetescommunity"},
	}

	for _, tc := range redirectCases {
		got := router.Evaluate(tc.host, tc.path, tc.scheme)
		if got.Kind != ActionRedirect || got.Status != tc.status || got.Location != tc.loc {
			t.Errorf("Evaluate(%q, %q, %q) = %+v; want Redirect(%d, %q)",
				tc.host, tc.path, tc.scheme, got, tc.status, tc.loc)
		}
	}

	// Healthz
	if got := router.Evaluate("k8s.io", "/_healthz", "http"); got.Kind != ActionReply || got.Status != 200 || got.Body != "ok" {
		t.Errorf("unexpected healthz response: %+v", got)
	}

	// go-get HTML metadata
	goGetK8s := router.Evaluate("k8s.io", "/client-go/kubernetes?go-get=1", "https")
	if goGetK8s.Kind != ActionReply || goGetK8s.Status != 200 || !strings.Contains(goGetK8s.Body, `content="k8s.io/client-go git https://github.com/kubernetes/client-go"`) {
		t.Errorf("unexpected k8s.io go-get response: %+v", goGetK8s)
	}

	goGetSigs := router.Evaluate("sigs.k8s.io", "/kind/pkg/cluster?go-get=1", "https")
	if goGetSigs.Kind != ActionReply || goGetSigs.Status != 200 || !strings.Contains(goGetSigs.Body, `content="sigs.k8s.io/kind git https://github.com/kubernetes-sigs/kind"`) {
		t.Errorf("unexpected sigs.k8s.io go-get response: %+v", goGetSigs)
	}

	// get.k8s.io HTTP vs HTTPS behavior
	getHTTP := router.Evaluate("get.k8s.io", "/", "http")
	if getHTTP.Kind != ActionReply || getHTTP.Status != 200 || !strings.Contains(getHTTP.Body, "curl -sS https://get.k8s.io | bash") {
		t.Errorf("unexpected http://get.k8s.io/ response: %+v", getHTTP)
	}
	getHTTPS := router.Evaluate("get.k8s.io", "/", "https")
	if getHTTPS.Kind != ActionRedirect || getHTTPS.Status != 302 || getHTTPS.Location != "https://raw.githubusercontent.com/kubernetes/kubernetes/master/cluster/get-kube.sh" {
		t.Errorf("unexpected https://get.k8s.io/ redirect: %+v", getHTTPS)
	}
}

func TestCustomRuntimeYAMLOverride(t *testing.T) {
	customYAML := []byte(`
hosts:
  - domains: ["custom.k8s.io"]
    rules:
      - exact: /hello
        redirect:
          status: 302
          location: https://kubernetes.io/custom
`)
	router, err := LoadRouter(customYAML)
	if err != nil {
		t.Fatalf("LoadRouter(customYAML) failed: %v", err)
	}
	got := router.Evaluate("custom.k8s.io", "/hello", "https")
	if got.Kind != ActionRedirect || got.Location != "https://kubernetes.io/custom" {
		t.Fatalf("unexpected decision from runtime YAML override: %+v", got)
	}
}
