#!/usr/bin/env bash
# Runs Grafana's plugin validator (https://github.com/grafana/plugin-validator), the checks of the
# plugin review for the Grafana plugin catalog, on a plugin package and the source code.
#
# The validator runs in its Docker image, which contains the scanners of all analyzers (semgrep, gosec, ...).
# It gets the plugin as a ZIP archive with a folder named like the plugin ID, as published, and a copy of the
# source code without git-ignored files (node_modules, dist, ...), as the source code of a release would be.
#
# usage: scripts/validate-plugin.sh [plugin archive]
#   without an archive, the plugin in dist/ is zipped (as built by make build or downloaded from CI)
# environment: PLUGIN_VALIDATOR_IMAGE (default: grafana/plugin-validator-cli, the latest validator)

set -euo pipefail

cd "$(dirname "$0")/.."

image=${PLUGIN_VALIDATOR_IMAGE:-grafana/plugin-validator-cli}
plugin_id=$(jq -r .id src/plugin.json)

# inside the repository (git-ignored), as Docker runtimes like Colima or Lima only share the home directory
# with the containers, not the temporary directory of macOS (/var/folders)
work_dir=$(mktemp -d "$PWD/.validate-plugin.XXXXXX")
trap 'rm -rf "$work_dir"' EXIT
mkdir "$work_dir/archive" "$work_dir/source"

if [ "$#" -gt 0 ]; then
  archive=$1
else
  if ! ls dist/gpx_* > /dev/null 2>&1; then
    echo "dist/ does not contain a backend binary, build the plugin first (e.g. make build)" >&2
    exit 1
  fi
  cp -R dist "$work_dir/archive/$plugin_id"
  chmod +x "$work_dir/archive/$plugin_id"/gpx_*
  (cd "$work_dir/archive" && zip -qr "$plugin_id.zip" "$plugin_id")
  archive="$work_dir/archive/$plugin_id.zip"
fi

# tracked and untracked files that are not ignored (skipping deleted files and the archive itself)
git ls-files -z --cached --others --exclude-standard |
  while IFS= read -r -d '' file; do
    if [ -e "$file" ] && [ "$file" != "${archive#./}" ]; then printf '%s\0' "$file"; fi
  done |
  tar --null -T - -cf - | tar -xf - -C "$work_dir/source"

# the image is only published for amd64 (emulated on ARM machines, e.g. Apple Silicon)
docker run --rm --pull=always --platform linux/amd64 \
  -v "$(cd "$(dirname "$archive")" && pwd)/$(basename "$archive"):/archive.zip:ro" \
  -v "$work_dir/source:/source_code:ro" \
  "$image" -sourceCodeUri file:///source_code /archive.zip
