#!/usr/bin/env bash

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

# Checks the Mimir alert and recording rules with promtool, then runs their
# unit tests. Uses promtool from PATH if it is the pinned version, otherwise
# downloads the pinned Prometheus release and verifies its checksum.

set -o errexit
set -o nounset
set -o pipefail

REPO_ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
readonly REPO_ROOT

readonly PROMETHEUS_VERSION=3.16.0
readonly RULES_DIR="${REPO_ROOT}/kubernetes/gke-utility/mimir/rules"
readonly TESTS_DIR="${REPO_ROOT}/kubernetes/gke-utility/mimir/tests"

function promtool_sha256() {
  case "$1" in
    linux-amd64)  echo 68727009472a2c02e1ff7f062fd5b3e637285bffc8fc2d340c76fb449d6e0f34 ;;
    linux-arm64)  echo fd8571b8162f4020232d886f17340bcf92e1722985ae3b4c1d096157826c0fbe ;;
    darwin-amd64) echo 998fb3301c1d77452bdfc481f61353e2e4a3b16c97a6b725c2b7beee5464c8c2 ;;
    darwin-arm64) echo f7c71b553316f822bdd860a3ea527ebefb2f8e944e5b7dfd419ae2653cf3ba01 ;;
    *) return 1 ;;
  esac
}

function ensure_promtool() {
  if command -v promtool >/dev/null 2>&1 &&
    promtool --version 2>&1 | grep -q "version ${PROMETHEUS_VERSION} "; then
    PROMTOOL=$(command -v promtool)
    return
  fi

  local os arch platform sum tmp tarball actual
  os=$(uname -s | tr '[:upper:]' '[:lower:]')
  arch=$(uname -m)
  case "${arch}" in
    x86_64) arch=amd64 ;;
    aarch64) arch=arm64 ;;
  esac
  platform="${os}-${arch}"
  if ! sum=$(promtool_sha256 "${platform}"); then
    echo "unsupported platform ${platform}; install promtool ${PROMETHEUS_VERSION}" >&2
    exit 1
  fi

  tmp=$(mktemp -d)
  TMP_DIR="${tmp}"
  trap 'rm -rf "${TMP_DIR}"' EXIT
  tarball="prometheus-${PROMETHEUS_VERSION}.${platform}.tar.gz"
  echo "Downloading promtool ${PROMETHEUS_VERSION} for ${platform} ..."
  curl -fsSL -o "${tmp}/${tarball}" \
    "https://github.com/prometheus/prometheus/releases/download/v${PROMETHEUS_VERSION}/${tarball}"
  if command -v sha256sum >/dev/null 2>&1; then
    actual=$(sha256sum "${tmp}/${tarball}" | awk '{print $1}')
  else
    actual=$(shasum -a 256 "${tmp}/${tarball}" | awk '{print $1}')
  fi
  if [[ "${actual}" != "${sum}" ]]; then
    echo "checksum mismatch for ${tarball}: got ${actual}, want ${sum}" >&2
    exit 1
  fi
  tar -xzf "${tmp}/${tarball}" -C "${tmp}" --strip-components=1 \
    "prometheus-${PROMETHEUS_VERSION}.${platform}/promtool"
  PROMTOOL="${tmp}/promtool"
}

ensure_promtool

echo "Checking rules in ${RULES_DIR#"${REPO_ROOT}"/} ..."
"${PROMTOOL}" check rules --lint=all "${RULES_DIR}"/*.yaml

echo "Running rule unit tests in ${TESTS_DIR#"${REPO_ROOT}"/} ..."
cd "${TESTS_DIR}"
"${PROMTOOL}" test rules ./*_test.yaml
