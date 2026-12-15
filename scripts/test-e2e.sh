#!/usr/bin/env bash
# Runs the Playwright end-to-end tests against several Grafana versions in parallel.
#
# Every version gets its own docker compose project and host port (3000, 3001, ...),
# so the Grafana instances do not interfere with each other.
# The output of each version is printed once it is done; the Grafana logs are added for failed versions.
#
# usage: scripts/test-e2e.sh <grafana version>...

set -uo pipefail

if [ "$#" -eq 0 ]; then
  echo "usage: $0 <grafana version>..." >&2
  exit 2
fi

cd "$(dirname "$0")/.."

log_dir=$(mktemp -d)
base_port=${E2E_BASE_PORT:-3000}

project_name() {
  # compose project names may only contain lowercase letters, digits, dashes and underscores
  echo "sqlite-e2e-$(echo "$1" | tr -c 'a-z0-9\n' '-')"
}

run_version() {
  local version=$1 port=$2
  local project
  project=$(project_name "$version")
  local compose=(env GRAFANA_VERSION="$version" GRAFANA_PORT="$port" docker compose -p "$project")

  "${compose[@]}" down --remove-orphans --volumes --timeout=2
  if [ "$version" = "latest" ]; then
    "${compose[@]}" pull grafana || return 1
  fi
  # without its dependencies: postgres is only used to compare the plugin while developing (make start)
  "${compose[@]}" up -d --no-deps grafana || return 1
  # the port opens before Grafana is ready, the health API answers once its database is
  local attempt
  for attempt in $(seq 60); do
    curl -sf "http://localhost:$port/api/health" | grep -q '"database": *"ok"' && break
    if [ "$attempt" -eq 60 ]; then
      echo "Grafana $version did not get ready" >&2
      return 1
    fi
    sleep 1
  done
  GRAFANA_URL="http://localhost:$port" npx playwright test --output "test-results/grafana-$version"
}

pids=()
port=$base_port
for version in "$@"; do
  echo "Starting the end-to-end tests against Grafana $version on port $port"
  run_version "$version" "$port" >"$log_dir/$version.log" 2>&1 &
  pids+=("$!")
  port=$((port + 1))
done

failed=()
for i in "${!pids[@]}"; do
  version=${*:$((i + 1)):1}
  project=$(project_name "$version")
  if wait "${pids[$i]}"; then
    status=passed
  else
    status=failed
    failed+=("$version")
  fi

  echo
  echo "### End-to-end tests against Grafana $version: $status"
  cat "$log_dir/$version.log"
  if [ "$status" = failed ]; then
    echo
    echo "### Grafana $version logs"
    docker compose -p "$project" logs grafana | tail -n 200
    container=$(docker compose -p "$project" ps --all --quiet grafana)
    if [ -n "$container" ]; then
      echo "Grafana $version container: $(docker inspect -f 'status={{.State.Status}} exit code={{.State.ExitCode}}' "$container")"
    fi
  fi
  GRAFANA_VERSION="$version" docker compose -p "$project" down --remove-orphans --volumes --timeout=2 >/dev/null 2>&1
done

rm -rf "$log_dir"

echo
if [ "${#failed[@]}" -gt 0 ]; then
  echo "End-to-end tests failed for Grafana: ${failed[*]}"
  exit 1
fi
echo "End-to-end tests passed for Grafana: $*"
