#!/usr/bin/env bash

# Copyright 2020 The Kubernetes Authors.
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

# Validates the octodns config and zone files without Google Cloud credentials,
# by dropping the gcp provider (and the targets that use it) from the config.
# Args:
#   $1: path to the octodns config file
validate_config() {
    if (( $# != 1 )); then
        echo "validate_config(config_path): function expects 1 argument" >&2
        exit 1
    fi

    local config_path="${1}"
    local project_dir
    project_dir="$(dirname "${BASH_SOURCE[0]}")"
    local tmp_config
    tmp_config="$(mktemp /tmp/octodns.XXXXXX)"
    local rc=0

    uv run --project "${project_dir}" python - \
        "${config_path}" "${tmp_config}" <<'PY' || rc=$?
import sys
import yaml

src, dst = sys.argv[1:]
with open(src) as f:
    cfg = yaml.safe_load(f)
cfg["providers"].pop("gcp", None)
for zone in cfg["zones"].values():
    zone["targets"] = [t for t in zone.get("targets", []) if t != "gcp"]
with open(dst, "w") as f:
    yaml.safe_dump(cfg, f)
PY

    if (( rc == 0 )); then
        uv run --project "${project_dir}" octodns-validate \
            --config-file="${tmp_config}" || rc=$?
    fi

    rm -f "${tmp_config}"
    return "${rc}"
}
