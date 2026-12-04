#!/usr/bin/env bash
# Runs Grafana's plugin validator (https://github.com/grafana/plugin-validator), the checks of the
# plugin review for the Grafana plugin catalog, on the built plugin in dist/ and the source code.
#
# The validator runs in its Docker image, which contains the scanners of all analyzers (semgrep, gosec, ...).
# It gets the plugin as a ZIP archive with a folder named like the plugin ID, as published, and a copy of the
# source code without git-ignored files (node_modules, dist, ...), as the source code of a release would be.
#
# usage: scripts/validate-plugin.sh
# environment: PLUGIN_VALIDATOR_IMAGE (default: grafana/plugin-validator-cli, the latest validator)

set -euo pipefail

cd "$(dirname "$0")/.."

image=${PLUGIN_VALIDATOR_IMAGE:-grafana/plugin-validator-cli}
plugin_id=$(jq -r .id src/plugin.json)

if ! ls dist/gpx_* > /dev/null 2>&1; then
  echo "dist/ does not contain a backend binary, build the plugin first (e.g. make build)" >&2
  exit 1
fi

work_dir=$(mktemp -d)
trap 'rm -rf "$work_dir"' EXIT

mkdir "$work_dir/archive" "$work_dir/source"
cp -R dist "$work_dir/archive/$plugin_id"
chmod +x "$work_dir/archive/$plugin_id"/gpx_*
(cd "$work_dir/archive" && zip -qr "$plugin_id.zip" "$plugin_id")

# tracked and untracked files that are not ignored (skipping deleted files)
git ls-files -z --cached --others --exclude-standard |
  while IFS= read -r -d '' file; do
    if [ -e "$file" ]; then printf '%s\0' "$file"; fi
  done |
  tar --null -T - -cf - | tar -xf - -C "$work_dir/source"

docker run --rm --pull=always \
  -v "$work_dir/archive/$plugin_id.zip:/archive.zip:ro" \
  -v "$work_dir/source:/source_code:ro" \
  "$image" -sourceCodeUri file:///source_code /archive.zip
