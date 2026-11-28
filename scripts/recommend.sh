#!/usr/bin/env bash
set -euo pipefail
args=(git --json)
if [[ -n "${CIRCE_RANGE:-}" ]]; then
  args+=("$CIRCE_RANGE")
fi
result=$(circe "${args[@]}")
printf 'recommended=%s\n' "$(jq -r '.recommended' <<< "$result")" >> "${GITHUB_OUTPUT:?}"
printf 'changes=%s\n' "$(jq -c '.changes' <<< "$result")" >> "$GITHUB_OUTPUT"
if [[ -n "${GITHUB_STEP_SUMMARY:-}" ]]; then
  {
    printf '## circe release recommendation\n\n'
    if [[ $(jq -r '.recommended' <<< "$result") == true ]]; then
      printf 'Release recommended.\n\n'
    else
      printf 'No release recommended.\n\n'
    fi
    printf 'Matching dependency changes: %s\n' "$(jq '.changes | length' <<< "$result")"
  } >> "$GITHUB_STEP_SUMMARY"
fi
