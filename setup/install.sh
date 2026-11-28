#!/usr/bin/env bash
set -euo pipefail
source_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
bin_dir=$(mktemp -d "${RUNNER_TEMP:?}/circe.XXXXXX")
(cd "$source_dir" && go build -trimpath -o "$bin_dir/circe" .)
printf '%s\n' "$bin_dir" >> "${GITHUB_PATH:?}"
