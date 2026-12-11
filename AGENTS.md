# AGENTS.md

Repository-specific guidance for AI agents. The development workflow (tests, Grafana version compatibility,
plugin validator, releases) is described in [DEVELOPMENT.md](DEVELOPMENT.md), the plugin configuration in
[README.md](README.md#configuration).

## Project Overview

A Grafana backend plugin (`frser-sqlite-datasource`) that allows using an SQLite database as a Grafana data source. It uses `modernc.org/sqlite` (pure Go, no CGO) so the backend compiles without native SQLite libraries.

## Commands

All common tasks are managed via `make` (`make help` lists them all):

```sh
make install               # Go and JS dependencies (incl. mage, gotestsum, golangci-lint)
make build                 # frontend + backend (local arch + docker/linux) → dist/
make build-backend-all     # all supported platforms (mage)
make start / make teardown # Grafana with the plugin at http://localhost:3000/ (admin / admin123)
make test-backend          # gotestsum + golangci-lint
make test-frontend         # jest + eslint + typecheck (incl. against the oldest supported Grafana)
make test-e2e              # build, then Playwright against all E2E_GRAFANA_VERSIONS
make test-e2e-no-build E2E_GRAFANA_VERSIONS=latest   # without rebuilding, a single Grafana version
make validate-plugin       # Grafana's plugin validator (Docker) on dist/ and the source code
npm run lint:fix           # eslint fix + prettier write
```

A single test:

```sh
gotestsum --format testname -- -count=1 -run TestFunctionName ./pkg/plugin...
npx jest --testPathPattern=QueryEditor
```

## Architecture

The plugin has two halves that communicate via the Grafana plugin protocol (gRPC).

### Go backend (`pkg/`)

Entry point: `pkg/main.go` → `datasource.Manage("frser-sqlite-datasource", plugin.NewDataSource, ...)`. All logic lives in `pkg/plugin/`:

- **`sqlite_datasource.go`** — implements `backend.QueryDataHandler` and `backend.CheckHealthHandler`. `NewDataSource` reads the settings (path, pathPrefix, pathOptions, attachLimit) and appends `_pragma=query_only(1)` unless `GF_PLUGIN_UNSAFE_DISABLE_QUERY_ONLY_PATH_OPTION=true`.
- **`query.go`** — query pipeline: `query()` (path-block check → variable replacement → macro expansion → `fetchData` → gap filling → `data.Frame`); `fetchData()` opens the DSN of `buildDSN()`, sets `SQLITE_LIMIT_ATTACHED` and maps column types (declared type, else inferred from the values; `timeColumns` become `"TIME"`). Time series are converted with `data.LongToWide` and split into one frame per value field.
- **`dsn.go`** — `buildDSN()`: `{PathPrefix}{Path}` with the path options (joined with `&` if the path has a query). When the options turn on `query_only` (the default), the database is opened as a `file:` URI with `mode=ro`, as a query could turn off the `query_only` pragma itself.
- **`macros.go`** — `$__unixEpochGroupSeconds(col, interval[, NULL])` (arguments parsed with nested parentheses and quotes, positive interval), optionally with gap filling (**`gap_filling.go`**, at most `maxGapFilledRows` rows).
- **`variables.go`** — replaces `$__from` / `$__to` with millisecond timestamps (for alert queries without frontend template variables).
- **`block_path.go`** — `IsPathBlocked()`: built-in blocklist (`.aws`, `.ssh`, `grafana.db`, ...) and `GF_PLUGIN_BLOCK_LIST`, checked on every query and health check.
- **`check_health.go`** — checks the path read-only with SQLite (`mode=ro`, never creating a file), then opens the database.

The plugin settings of `grafana.ini` (`GF_PLUGIN_*` environment variables, e.g. the `unsafe_*` options) are documented in the README. Grafana's plugin review does not allow file system access with `os` (use SQLite) and warns about environment variables other than `GF_PLUGIN_*`.

### TypeScript/React frontend (`src/`)

- **`module.ts`** — plugin entry; exports `DataSource`, `ConfigEditor`, `QueryEditor`.
- **`types.ts`** — `SQLiteQuery` (`rawQueryText`, `queryText`, `timeColumns`, `queryType`) and `MyDataSourceOptions` (`path`, `pathPrefix`, `pathOptions`, `attachLimit`).
- **`DataSource.ts`** — extends `DataSourceWithBackend`. `applyTemplateVariables` copies `rawQueryText` → `queryText` after template replacement. `metricFindQuery` supports 1-column results or 2 columns named `__text` / `__value`.
- **`QueryEditor.tsx`** — Monaco SQL editor (textarea fallback), format-as selector (Table / Time series), time-column tag input.
- **`ConfigEditor.tsx`** — data source config form: path, pathPrefix (default `file:`), pathOptions (default `_pragma=query_only(1)`), securePathOptions, attachLimit.

Frontend code must only use `@grafana/*` APIs of the oldest supported Grafana (`grafanaDependency` in `src/plugin.json`) and React 16, or feature-detect newer ones; E2E selectors must work for all `E2E_GRAFANA_VERSIONS`. Details in [DEVELOPMENT.md](DEVELOPMENT.md#grafana-version-compatibility).

### Build system

- **Makefile** — task runner; detects OS/arch for binary naming (`dist/gpx_sqlite-datasource_{os}_{arch}`).
- **Magefile.go** — `build-backend-all`: the SDK's `BuildAll` (linux/arm as ARMv6 via a before-build callback) and `freeBSD`. Single platforms: `mage build:linux`, `mage freeBSD`, ... (`mage -l`).
- **Webpack** — `webpack.config.ts` extends `.config/webpack/webpack.config.ts` (Grafana plugin scaffold) with the ES2015 `target`.
- **Plugin scaffold** — `.config/` (create-plugin, do not edit; extended by the root config files). Update it as described in [DEVELOPMENT.md](DEVELOPMENT.md#plugin-scaffold).

## CI

- **`.github/workflows/branches.yml`** (every branch push): tests, one backend build job per mage target (merged by `package-plugin`), E2E tests (one job per Grafana version, summed up by `test-e2e`), `validate-plugin` (only when the branch would create a release, or in manual runs) and `verify-release`; on `main` `version_and_tag` runs semantic-release. Jobs are skipped for `chore(release): ` commits on `main` (YAML anchor `*not-a-release-commit`).
- **`.github/workflows/tags.yml`** (release tags): builds (same mage targets as `branches.yml`, keep them in sync), signs, validates, tests and creates the GitHub release.
- Required checks of `main` (ruleset): `test-backend`, `test-frontend`, `verify-release`, `test-e2e`, `validate-plugin` (a job skipped by its `if` counts as passed).
- semantic-release is pinned in `scripts/semantic-release.sh`, not a devDependency (see [DEVELOPMENT.md](DEVELOPMENT.md#grafana-plugin-validator)).
- Composite actions in `.github/actions/`: `node-modules` (Node.js + cached `node_modules`) and `e2e-setup`. Workflows have read-only `permissions` by default; grant more per job.

Dependencies held back on purpose (e.g. Go 1.26 for macOS 12, the exact React version, the `overrides`) are listed with their reasons in [DEVELOPMENT.md](DEVELOPMENT.md#dependency-versions); update that list when adding or removing a constraint.

Keep versions in sync across all files that pin them, and update every occurrence together:

- **Go** — `go.mod` (`go` directive, read by the workflows) and `.tool-versions` (`golang`).
- **Node** — `.tool-versions` (`nodejs`, read by the workflows) and `package.json` (`engines.node`).
- **Actions** — `actions/checkout`, `actions/setup-go`, `actions/setup-node`, `actions/cache`, `actions/upload-artifact`, `actions/download-artifact`, `docker/login-action`: the same version in all workflows and composite actions.

## Git

Use branch names that describe the change: `<type>/<short-kebab-case-summary>` with the conventional commit type of the commit messages (`feat`, `fix`, `ci`, `test`, `docs`, `chore`, ...), e.g. `fix/gap-filling-null-values`. This applies in cloud / remote sessions too: do not keep a generated branch name (e.g. `claude/...` or `ccr-...` followed by a random id); create a meaningful branch before the first commit and push to that one.

Add user-facing changes (`fix`, `feat`) to the `## [Unreleased]` section of `CHANGELOG.md`; `verify-release` fails without it when the branch would create a release.
