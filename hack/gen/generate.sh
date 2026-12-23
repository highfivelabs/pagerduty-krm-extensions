#!/usr/bin/env bash
# Copyright 2026 High Five Labs
# SPDX-License-Identifier: Apache-2.0
# Regenerate types.yaml, config/crds, config/rbac and zz_generated.report.md from the
# pinned specs. RUNTIME is a krm-rest-runtime checkout (default: ../krm-rest-runtime).
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd) root=$(cd "$here/../.." && pwd)
"$here/fetch-specs.sh"
runtime=${RUNTIME:-$root/../krm-rest-runtime}
# Apply the API-only extension to a copy of the pinned generator, the patch
# cloudflare-krm-extensions uses too, with two additions here: apiSamples may
# also set a queryFields field, and overrides.descriptorFields sets per-call
# descriptor keys (an API whose create and update wrap the body differently).
# Temporary: HFL-1640 moves it into krm-rest-runtime and deletes the patch.
generator=$(mktemp -d)
trap 'rm -rf "$generator"' EXIT
cp "$runtime"/gen/*.py "$generator/"
patch -s -f -F 0 -d "$generator" -p1 < "$here/api-kinds.patch"
# Keep the fields of a reference the spec marks wholly read-only (a service's
# escalation_policy), which the API server would drop otherwise.
# Temporary: HFL-1715 moves it into krm-rest-runtime and deletes the patch.
patch -s -f -F 0 -d "$generator" -p1 < "$here/reference-fields.patch"
# overrides.requiredWriteOnly: a field that is not compared with what the API
# holds and that the CRD still requires. Also HFL-1640.
patch -s -f -F 0 -d "$generator" -p1 < "$here/required-write-only.patch"
python3 "$generator/krmgen.py" "$here/vendor.yaml" "$root"
python3 "$runtime/gen/examples.py" "$root"
python3 "$here/rbac.py" "$root"
