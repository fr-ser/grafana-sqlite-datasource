#!/usr/bin/env bash
# Runs semantic-release (configuration in .releaserc.json) with pinned versions of it and its plugins.
#
# semantic-release is not a devDependency: it depends on the npm package, which bundles a vulnerable tar
# version (no npm release with a fixed tar yet, overrides do not apply to bundled packages). The osv-scanner
# of Grafana's plugin validator reports it in package-lock.json, which fails the plugin review.
# Running it with npx keeps it out of the lockfile; only the release in CI uses it.
#
# usage: scripts/semantic-release.sh [semantic-release options], e.g. --dry-run --branches my-branch

set -euo pipefail

cd "$(dirname "$0")/.."

exec npx --yes \
  -p semantic-release@25.0.9 \
  -p @semantic-release/exec@7.1.0 \
  -p @semantic-release/git@11.0.1 \
  -p @semantic-release/npm@13.2.0 \
  -p conventional-changelog-conventionalcommits@10.4.1 \
  -- semantic-release "$@"
