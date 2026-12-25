# Grafana SQLite Datasource

This is a Grafana backend plugin to allow using a SQLite database as a data source.

It is built with the [Grafana plugin SDK for Go](https://github.com/grafana/grafana-plugin-sdk-go) and the
Grafana plugin scaffold (`.config/`), see <https://grafana.com/developers/plugin-tools/>.

## Getting started

This project uses the `Makefile` as the main script tool for development tasks. Run `make help` to
get an overview of the available commands.

### Requirements

- nodejs and go (versions in `.tool-versions`)
- docker and docker compose (v2, the `docker compose` command)
- make, bash, curl, jq and zip
- `$(go env GOPATH)/bin` in the `PATH`, for the tools of `make install` (mage, gotestsum, golangci-lint)

Development works on Linux and macOS (Intel and Apple Silicon). On Windows, use WSL2 and clone the repository
into the Linux file system (e.g. `~/`, not `/mnt/c/`), which is much faster for npm, jest and the docker bind mounts.

### (First Time) Installation

```sh
# installing packages
make install
# optional: using git hooks
make add-git-hook
```

### Start up Grafana

```sh
make build # this build the frontend and backend
make start # credentials admin / admin123
```

## Testing

```sh
make test
```

### Grafana version compatibility

The plugin supports every Grafana version from `grafanaDependency` in `src/plugin.json` (currently 7.2.0) up
to the latest release.

The `@grafana/*` packages, `react` and `react-dom` are webpack externals: they are not bundled, but provided by
the Grafana instance that loads the plugin. The versions in `package.json` are therefore only used for types,
unit tests and linting. They are kept on the latest Grafana release (to see deprecations early), while the
plugin code must only use APIs that already exist in the oldest supported Grafana version (and its React 16).

This is guarded by two checks:

- `npm run typecheck:min-grafana` (part of `make test-frontend`) type checks `src/` against the
  Grafana 7.2.0 packages and React 16 types installed into `compat/grafana-7.2` (not bundled, no lockfile, cached
  in CI by the hash of its `package.json`).
  If it fails, use an older API or feature-detect the newer one, e.g.
  `const NewThing = (ui as any).NewThing; return NewThing ? <NewThing /> : <Fallback />;`
- The [end-to-end tests](#end-to-end-tests-with-playwright) run against the Grafana versions in
  `E2E_GRAFANA_VERSIONS` in the `Makefile` (the oldest supported version, older majors and `latest`).

The bundle is compiled to ES2015 (`target` of the swc-loader in `.config/webpack/webpack.config.ts` and of webpack and
its minifier in `webpack.config.ts`), so it does not contain newer syntax than the browsers of old Grafana versions
support.

When raising the minimum Grafana version, update `grafanaDependency`, the `compat/` package versions and
`E2E_GRAFANA_VERSIONS` together. Users of older Grafana versions usually keep getting the last compatible release, but
not in Grafana 10.2 to 11.x: read
[Raising the minimum Grafana version](docs/adr/0001-raising-the-minimum-grafana-version.md) first.

### Grafana plugin validator

Grafana reviews plugins for the plugin catalog with its [plugin validator](https://github.com/grafana/plugin-validator).
Among others, it fails on:

- file system access with the `os` package (semgrep code rules; `// nosemgrep` comments are ignored)
- critical or high severity vulnerabilities in `package-lock.json` or `go.mod` (osv-scanner, dev dependencies
  included, `osv-scanner.toml` is ignored): update the package or add an `overrides` entry in `package.json`.
  For this reason semantic-release is not a devDependency but runs with `npx` (`scripts/semantic-release.sh`):
  it depends on `npm`, which bundles a vulnerable `tar` that cannot be overridden.

The `validate-plugin` CI job runs the validator when a branch would create a release (releasable commits such as
`fix` or `feat`), or for any branch with "Run workflow" of the `code` workflow (manual runs never create a release).
The release workflow validates the release package again. Locally (in Docker, with the latest validator):

```sh
make build            # or download the `plugin` artifact of a CI run into dist/
make validate-plugin
```

### End-to-end tests with Playwright

The end-to-end tests in `e2e/` use [Playwright](https://playwright.dev/) (Chromium) against Grafana running in
docker compose with the provisioned data sources and dashboards of `grafana_config/`
(configuration in `playwright.config.ts`).
Playwright runs on the host, so it works on ARM machines (e.g. Apple Silicon) as well.

Install the browser once (after `make install`):

```sh
npx playwright install chromium
# on Linux (incl. WSL) also with the system libraries the browser needs (uses sudo)
npx playwright install --with-deps chromium
```

Run the tests:

```sh
# build the backend (for docker) and the frontend, then test against all E2E_GRAFANA_VERSIONS
make test-e2e
# without rebuilding, e.g. after `make build`
make test-e2e-no-build
# a single Grafana version
make test-e2e-no-build E2E_GRAFANA_VERSIONS=latest
```

`scripts/test-e2e.sh` runs all versions in parallel, each in its own docker compose project on its own port
(3000, 3001, ...), waits until Grafana is ready (`/api/health`), prints the Grafana logs of failed versions and tears
the containers down again. It starts Grafana without the postgres container of `docker-compose.yaml` (only used to
compare the plugin with the postgres data source while developing).
In CI every version runs in its own job, using the plugin package signed once by `package-plugin` and Grafana in
production mode.

While writing or debugging a test, run Playwright directly against a running Grafana (`make start`,
the Grafana version can be set with `GRAFANA_VERSION`, e.g. `GRAFANA_VERSION=latest make start`):

```sh
npm run e2e                               # all tests, headless
npm run e2e -- e2e/configure.test.ts      # a single test file
npm run e2e:ui                            # Playwright UI mode: watch the browser, step through and re-run tests
npx playwright test --headed --debug      # headed browser with the Playwright inspector
GRAFANA_URL=http://localhost:3001 npm run e2e   # another Grafana instance
```

Tips:

- Selectors differ between Grafana versions. Keep the selectors of all versions in `E2E_GRAFANA_VERSIONS`,
  e.g. with CSS selector lists or Playwright's `.or()` (`panel()` in `e2e/helpers.ts` finds a dashboard panel).
- Assert the data the plugin returns (texts of the panels, legends and tables), not only that a page or panel
  rendered: a panel shows its header without data as well.
- Skip a test only for a Grafana feature that is missing, with `test.skip(condition, reason)` (e.g. legacy and
  unified alerting in `e2e/alerting.test.ts`), never with an early `return`: a skipped test shows up in the report.
- Screenshots and the page snapshot (`error-context.md`) of failed tests are written to `test-results/`; in CI a
  failed retry also records a trace (`npx playwright show-trace <trace.zip>`). CI uploads `test-results/` of failed
  versions as the `playwright-test-results-grafana-<version>` artifact.

## Dependency versions

Dependencies are kept on their latest versions, except for the constraints below. Remove a constraint (and its
entry here) once its reason no longer applies.

| Constraint                                                                                          | Reason                                                                                                                                                                                                                       |
| --------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Go 1.26 (`go.mod`, `.tool-versions`), therefore `github.com/grafana/grafana-plugin-sdk-go` v0.302.x | Go 1.27 requires macOS 13 ([release notes](https://go.dev/doc/go1.27#darwin)). The plugin binary runs next to Grafana, and Grafana up to 12.x (built with Go 1.26) runs on macOS 12. SDK v0.303.0 and later require Go 1.27. |
| `react` / `react-dom`: exact version                                                                | The React version of the latest Grafana release (`package.json` of [grafana/grafana](https://github.com/grafana/grafana)). React is provided by Grafana (webpack external), the version is only used for types and tests.    |
| `typescript`: 6.0.x                                                                                 | typescript-eslint 8 supports TypeScript < 6.1.                                                                                                                                                                               |
| `eslint`: 9                                                                                         | `eslint-plugin-react` (of `@grafana/eslint-config`) does not support ESLint 10.                                                                                                                                              |
| `@types/node`: the major version of Node.js                                                         | The Node.js version of `.tool-versions` and `engines.node`.                                                                                                                                                                  |
| `compat/grafana-7.2`: exact versions                                                                | The packages of the oldest supported Grafana version, see [Grafana version compatibility](#grafana-version-compatibility).                                                                                                   |
| `overrides` → `react-custom-scrollbars-2`, `react-table` → `react`                                  | Dependencies of `@grafana/ui` whose peer dependencies end at React 18: overridden with the React version of the plugin to avoid the `ERESOLVE` warnings of npm.                                                              |
| `GOLANGCI_LINT_VERSION` (`Makefile`)                                                                | Pinned for reproducible lint results in CI and locally; update it manually.                                                                                                                                                  |
| Pinned GitHub Actions and tools of `scripts/semantic-release.sh`                                    | Updated manually, see [AGENTS.md](AGENTS.md#ci).                                                                                                                                                                             |

To check for updates of the direct dependencies:
`go list -m -u -f '{{if and .Update (not .Indirect)}}{{.Path}} {{.Version}} -> {{.Update.Version}}{{end}}' all`
and `npm outdated`.

## Plugin scaffold

The frontend build and test configuration in `.config/` comes from Grafana's
[create-plugin](https://grafana.com/developers/plugin-tools/) (version in `.config/.cprc.json`). It is extended, not
edited, by the files in the root (`webpack.config.ts`, `jest.config.js`, `tsconfig.json`, `eslint.config.mjs`,
`.prettierrc.js`). Update it with:

```sh
npx @grafana/create-plugin@latest update
```

and review the changes, as the update does not know about the constraints of this repository:

- it updates `go.mod` to the latest `grafana-plugin-sdk-go` (and Go): keep the [Go constraint](#dependency-versions)
- it changes the `build` and `dev` scripts back to `.config/webpack/webpack.config.ts`: keep `./webpack.config.ts`
- it adds dependencies this plugin does not use (e.g. `@emotion/css`, `@grafana/i18n`, `@grafana/plugin-e2e`, `semver`)
- it does not update the other devDependencies: compare them with the `package.json` template of create-plugin

## Release process

Releases are created by GitHub Actions:

1. Add the changes to the `## [Unreleased]` section of the `CHANGELOG.md`
   (the `verify-release` job checks that it exists on every branch).
2. Merge to `main`. Once the checks on `main` pass, the `version_and_tag` job runs
   [semantic-release](https://semantic-release.org/) (configuration in `.releaserc.json`, pinned versions in
   `scripts/semantic-release.sh`):
   - it determines the next version from the [conventional commits](https://www.conventionalcommits.org/)
     since the last tag (`fix` → patch, `feat` → minor, breaking change → major, other types → no release)
   - it renames `## [Unreleased]` in the `CHANGELOG.md` to the version and date and bumps the version in
     `package.json` and `package-lock.json`
   - it pushes the release commit `chore(release): <version>` to `main` and the tag `v<version>`
3. The tag starts the release workflow (`.github/workflows/tags.yml`). It
   - checks that the `CHANGELOG.md` has a section for the version
   - builds the frontend and the backend for all platforms (one job per platform), signs and zips the plugin
     (`make package-and-zip`)
   - validates the package and the source code with the Grafana plugin validator (not for pre-releases)
   - runs the end-to-end tests against the signed package (Grafana production mode) for all `E2E_GRAFANA_VERSIONS`
   - creates the GitHub release with the zip, its md5 hash, a build provenance attestation and release notes
     (`release_template.md` and the `CHANGELOG.md` section of the version)
4. Publish the release in the Grafana plugin catalog: start a plugin update in the Grafana Cloud account
   (<https://grafana.com/orgs/frser/plugins>) with the URL of the zip and its md5 hash (`.md5` file of the
   GitHub release).

Pre-releases are not created by semantic-release. Push a tag like `v4.2.0-rc.1` manually; the release workflow
creates a GitHub pre-release from it (the `CHANGELOG.md` needs a section for `4.2.0`).

### Re-running a failed release

The tag of a release exists before the release workflow runs, so semantic-release does not retry a failed release.

- For a temporary failure (e.g. a Docker Hub or GitHub outage), re-run the failed jobs of the workflow run in the
  GitHub Actions UI.
- To run the release workflow again for an existing tag, e.g. after fixing a problem of the workflow on `main`,
  start it manually (GitHub Actions → release → Run workflow, or with the GitHub CLI):

  ```sh
  gh workflow run tags.yml --ref main -f tag=v4.1.1
  ```

  `tag` is the existing release tag (`vX.Y.Z` or `vX.Y.Z-rc.N`), its code is built and released.
  `--ref` selects the version of the workflow file: `main` for the current workflow, or the tag itself to run
  the workflow as it was at the time of the tag (`--ref v4.1.1 -f tag=v4.1.1`).
  An existing GitHub release of the tag is updated (name, release notes and files are replaced).

- Changes to the plugin code need a new release (a new commit on `main`), do not move existing tags.
