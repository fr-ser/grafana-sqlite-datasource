# AGENTS.md

This file documents repository-specific AI agent development guidance.

## Project Overview

A Grafana backend plugin (`frser-sqlite-datasource`) that allows using an SQLite database as a Grafana data source. It uses `modernc.org/sqlite` (pure Go, no CGO) so the backend compiles without native SQLite libraries.

## Commands

All common tasks are managed via `make`. Run `make help` for a full list.

### Install

```sh
make install            # installs both Go and JS dependencies
make install-go-dependencies   # Go deps + tools (mage, gotestsum) + golangci-lint
make install-go-build-dependencies   # Go deps + tools, without golangci-lint (CI build jobs)
make install-js-dependencies   # npm install
```

### Build

```sh
make build              # frontend + backend (local arch + docker/linux)
make build-frontend     # webpack production build → dist/
make build-backend-local   # go build for current OS/arch → dist/
make build-backend-docker  # go build for linux (current arch) → dist/
make build-backend-all     # mage: all supported platforms including freebsd, linux/arm (ARMv6), in parallel
make build-frontend-watch  # webpack --watch (dev mode)
```

Backend binaries are output as `dist/gpx_sqlite-datasource_{os}_{arch}`.

### Run locally

```sh
make start   # docker compose up grafana (credentials: admin / admin123) at http://localhost:3000/
make teardown
```

### Test

```sh
make test-backend    # gotestsum + golangci-lint for ./pkg/...
make test-frontend   # jest (CI mode) + eslint + typecheck + typecheck against the oldest supported Grafana
make test-e2e        # build backend for docker + frontend, then playwright tests
make test-e2e-no-build  # playwright tests without rebuilding (all Grafana versions in E2E_GRAFANA_VERSIONS, in parallel via scripts/test-e2e.sh)
make test-e2e-no-build E2E_GRAFANA_VERSIONS=latest  # playwright tests against a single Grafana version
make test            # all of the above
make validate-plugin # Grafana's plugin validator (checks of the plugin review, Docker) on dist/ and the source code
```

Run a single Go test:

```sh
gotestsum --format testname -- -count=1 -run TestFunctionName ./pkg/plugin...
```

Run a single frontend test file:

```sh
npx jest --testPathPattern=QueryEditor
```

### Lint / format

```sh
npm run lint:fix     # eslint fix + prettier write
golangci-lint run ./pkg/...
```

## Architecture

The plugin has two halves that communicate via the Grafana plugin protocol (gRPC):

### Go backend (`pkg/`)

Entry point: `pkg/main.go` → `datasource.Manage("frser-sqlite-datasource", plugin.NewDataSource, ...)`

All logic lives in `pkg/plugin/`:

- **`sqlite_datasource.go`** — implements `backend.QueryDataHandler` and `backend.CheckHealthHandler`. `NewDataSource` reads datasource settings (path, pathPrefix, pathOptions, attachLimit) and appends `_pragma=query_only(1)` by default unless `GF_PLUGIN_UNSAFE_DISABLE_QUERY_ONLY_PATH_OPTION=true`.

- **`query.go`** — core query pipeline:

  1. `query()` — entry point per DataQuery: path-block check → variable replacement → macro expansion → `fetchData` → gap filling → build Grafana `data.Frame`
  2. `fetchData()` — opens DB as `{PathPrefix}{Path}?{PathOptions}`, sets `SQLITE_LIMIT_ATTACHED`, runs query, maps column types
  3. Column type mapping: declared DB type (INTEGER/REAL/etc.) → runtime value type inference for `UNKNOWN` columns. Columns listed in `timeColumns` are overridden to `"TIME"`.
  4. For time series queries, long-format frames are converted to wide via `data.LongToWide`, then split into one frame per value field (required for Grafana panel compatibility).

- **`macros.go`** — regex-based SQL macro replacement. Currently supports only `$__unixEpochGroupSeconds(col, interval[, NULL])`, which generates a GROUP BY expression and optionally sets gap-fill config on `queryConfigStruct`.

- **`variables.go`** — replaces `$__from` and `$__to` with millisecond unix timestamps from `dataQuery.TimeRange` (used for alert queries where frontend template variables are unavailable).

- **`gap_filling.go`** — fills missing time-series points with NULL when the `NULL` fill argument is used with `$__unixEpochGroupSeconds`.

- **`block_path.go`** — `IsPathBlocked()` checks a path against a hardcoded security blocklist (`.aws`, `.ssh`, `grafana.db`, etc.) and a user-configurable `GF_PLUGIN_BLOCK_LIST` env var (comma-separated). Called on every query and health check. Controlled by `GF_PLUGIN_UNSAFE_DISABLE_SECURITY_BLOCKLIST` and `GF_PLUGIN_UNSAFE_DISABLE_GRAFANA_INTERNAL_BLOCKLIST`.

- **`check_health.go`** — validates the database path and tries to open it.

Security-sensitive env vars (set via `grafana.ini` `[plugin.frser-sqlite-datasource]` section):

- `GF_PLUGIN_UNSAFE_ALLOW_ATTACH_LIMIT_ABOVE_ZERO`
- `GF_PLUGIN_UNSAFE_DISABLE_SECURITY_BLOCKLIST`
- `GF_PLUGIN_UNSAFE_DISABLE_GRAFANA_INTERNAL_BLOCKLIST`
- `GF_PLUGIN_UNSAFE_DISABLE_QUERY_ONLY_PATH_OPTION`
- `GF_PLUGIN_BLOCK_LIST`

### TypeScript/React frontend (`src/`)

- **`module.ts`** — plugin entry; exports `DataSource`, `ConfigEditor`, `QueryEditor`.
- **`types.ts`** — `SQLiteQuery` (`rawQueryText`, `queryText`, `timeColumns`, `queryType`) and `MyDataSourceOptions` (`path`, `pathPrefix`, `pathOptions`, `attachLimit`).
- **`DataSource.ts`** — extends `DataSourceWithBackend`. `applyTemplateVariables` copies `rawQueryText` → `queryText` after template replacement. `metricFindQuery` supports 1-column results (value only) or 2-column results with `__text`/`__value` naming.
- **`QueryEditor.tsx`** — Monaco SQL editor (with legacy textarea fallback), format-as selector (Table / Time series), and time-column tag input.
- **`ConfigEditor.tsx`** — datasource config form: path, pathPrefix (default `file:`), pathOptions (default `_pragma=query_only(1)`), securePathOptions, attachLimit.

### Grafana version compatibility (frontend)

- Supported range: `grafanaDependency` in `src/plugin.json` (7.2.0; 7.0 and 7.1 lack `CodeEditor` and data source annotations) up to the latest Grafana release.
- `@grafana/*`, `react` and `react-dom` are webpack externals provided by the running Grafana; the versions in `package.json` (latest Grafana) only affect types, tests and linting.
- Frontend code must only use `@grafana/*` APIs that exist in Grafana 7.2 and React 16 APIs (no `useId`, `useTransition`, ...), or feature-detect newer ones with a fallback. `npm run typecheck:min-grafana` checks this against the packages in `compat/grafana-7.2` (installed on demand, no lockfile).
- E2E tests (`e2e/`) run against every version in `E2E_GRAFANA_VERSIONS` (`Makefile`), including `latest`. Selectors differ per Grafana version, so keep selectors for all versions (e.g. XPath unions or Playwright `.or()`).
- When raising the minimum Grafana version, update `grafanaDependency`, `compat/` and `E2E_GRAFANA_VERSIONS` together.

### Build system

- **Makefile** — primary task runner; detects OS/arch for binary naming.
- **Magefile.go** — used by `build-backend-all` via `mage`; runs the Grafana SDK's `BuildAll` and a `freeBSD` target in parallel. A before-build callback sets `GOARM=6` for the SDK's linux/arm build (Raspberry Pi Zero/1). Single platforms: `mage build:linux`, `mage freeBSD`, ... (`mage -l`).
- **Webpack** config is in `.config/webpack/webpack.config.ts` (Grafana plugin scaffold).

### CI (`.github/workflows/branches.yml`)

On branch pushes: backend tests + lint, frontend tests + lint + typecheck, multi-arch backend build (one job per platform, i.e. mage target, merged by `package-plugin`) and frontend build, plugin packaging (signed when the `GRAFANA_API_KEY` secret is available), Grafana's plugin validator on the packaged plugin (`validate-plugin`, only when the branch would create a release according to the semantic-release dry run of `verify-release`, or in a manual run via `workflow_dispatch`; the checks of the plugin review for the plugin catalog: semgrep code rules such as no file system access with `os`, where `// nosemgrep` comments are ignored, and osv-scanner on `package-lock.json` and `go.mod`, where critical and high severity vulnerabilities fail, dev dependencies included, and `osv-scanner.toml` is ignored; fix them with updates or `overrides` in `package.json`) and Playwright E2E tests (one job per Grafana version in `E2E_GRAFANA_VERSIONS`, read via `make print-e2e-grafana-versions`; they share the cached `node_modules` and the packaged plugin, and a signed plugin is tested in Grafana production mode; the `test-e2e` job sums up all versions, as the branch protection of `main` requires the checks `test-backend`, `test-frontend`, `verify-release`, `test-e2e` and `validate-plugin`; a job skipped by its `if` counts as passed), except for `chore(release): ` commits on `main`.
The release-commit condition is the YAML anchor `*not-a-release-commit`; jobs that `need` a skipped job are skipped as well.
A new push to a branch cancels the running workflow of that branch (`concurrency`); on `main` the runs are queued instead.
On `main` only: `semantic-release` for automated versioning and tagging (after the tests and `validate-plugin` passed), also skipped for release commits. `semantic-release` and its plugins are pinned in `scripts/semantic-release.sh` and run with `npx` (with the Node version of `.tool-versions`). They are deliberately not devDependencies: semantic-release depends on `npm`, which bundles a vulnerable `tar` that the osv-scanner of the plugin validator reports in `package-lock.json` (bundled packages cannot be overridden). Update the versions in the script.

The release workflow (`.github/workflows/tags.yml`, on `v*` tags pushed by `semantic-release`) builds the plugin (one backend job per platform, with the same mage targets as `branches.yml`: keep them in sync), signs it, validates the release package and the source code with the plugin validator (`scripts/validate-plugin.sh`), runs the E2E tests against the release package (Grafana production mode) and creates the GitHub release.

Shared steps are composite actions in `.github/actions/`: `node-modules` (Node.js from `.tool-versions` + `node_modules` from the cache, `npm ci` on a cache miss; one job per workflow saves the cache) and `e2e-setup` (Docker Hub login, `node-modules`, cached Playwright browser). The workflows have read-only `permissions` by default; grant more per job.

**Important:** Keep runtime versions in sync across all files that pin them:

- **Go** — `go.mod` (`go` directive) and `.tool-versions` (`golang`). The workflows read `go.mod` (`go-version-file`).
- **Node** — `.tool-versions` (`nodejs`) and `package.json` (`engines.node`). The workflows and composite actions read `.tool-versions` (`node-version-file`).
- **Shared action versions** — `actions/checkout`, `actions/setup-go`, `actions/setup-node`, `actions/cache`, `actions/upload-artifact`, `actions/download-artifact`, `docker/login-action` should be on the same version in all workflow files and composite actions.

When bumping any of these, grep all of the above files and update every occurrence together.

## Git

### Branch names

Use branch names that describe the change, e.g. `ci/pin-semantic-release`, `fix/gap-filling-null-values` or `feat/attach-limit-setting`: `<type>/<short-kebab-case-summary>`, with the type from the conventional commits used for the commit messages (`feat`, `fix`, `ci`, `test`, `docs`, `chore`, ...).

This applies in cloud / remote sessions too: do not keep a generated branch name (e.g. `claude/...` or `ccr-...` followed by a random id). Create a branch with a meaningful name before the first commit and push to that one.
