#!/usr/bin/env bash
set -euo pipefail
: "${RUNNER_TEMP:?}" "${GITHUB_OUTPUT:?}"
output="$RUNNER_TEMP/circe-sbom"
mkdir -p "$output"
source_dir=
trap 'if [[ -n "$source_dir" ]]; then rm -rf "$source_dir"; fi' EXIT
baseline=$(git describe --tags --abbrev=0 HEAD)
for side in before after; do
  revision=HEAD
  if [[ "$side" == before ]]; then
    revision="$baseline"
  fi
  source_dir=$(mktemp -d "$RUNNER_TEMP/circe-source.XXXXXX")
  git archive "$revision" go.mod go.sum internal/frontend/package.json internal/frontend/pnpm-lock.yaml | tar -x -C "$source_dir"
  trivy fs --format cyclonedx --offline-scan --skip-db-update --skip-java-db-update \
    --output "$output/$side.cdx.json" "$source_dir"
  rm -rf "$source_dir"
done
circe sbom "$output/before.cdx.json" "$output/after.cdx.json" --json > "$output/result.json"
{
  printf 'recommended=%s\n' "$(jq -r '.recommended' "$output/result.json")"
  printf 'changes=%s\n' "$(jq -c '.changes' "$output/result.json")"
} >> "$GITHUB_OUTPUT"
if [[ -n "${GITHUB_STEP_SUMMARY:-}" ]]; then
  {
    printf '## circe SBOM comparison\n\nBaseline: `%s`\n\n```text\n' "$baseline"
    circe sbom "$output/before.cdx.json" "$output/after.cdx.json"
    printf '```\n'
  } >> "$GITHUB_STEP_SUMMARY"
fi
