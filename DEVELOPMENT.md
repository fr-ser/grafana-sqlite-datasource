# Grafana SQLite Datasource

This is a Grafana backend plugin to allow using a SQLite database as a data source.

The plugin was built using the grafana plugin sdk and npx grafana toolkit. Information can be
found at:

- <https://grafana.com/tutorials/build-a-data-source-backend-plugin/>
- <https://github.com/grafana/grafana-plugin-sdk-go>
- <https://github.com/grafana/grafana/tree/main/packages/grafana-toolkit>

## Getting started

This project uses the `Makefile` as the main script tool for development tasks. Run `make help` to
get an overview of the available commands.

### Requirements

- nodejs
- go
- docker and docker compose
- make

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
  Grafana 7.2.0 packages and React 16 types installed into `compat/grafana-7.2` (not bundled, no lockfile).
  If it fails, use an older API or feature-detect the newer one, e.g.
  `const NewThing = (ui as any).NewThing; return NewThing ? <NewThing /> : <Fallback />;`
- The end-to-end tests run against the Grafana versions in `E2E_GRAFANA_VERSIONS` in the `Makefile`
  (the oldest supported version, older majors and `latest`). All versions run in parallel
  (`scripts/test-e2e.sh`), each in its own docker compose project on its own port (3000, 3001, ...).
  A single version can be tested with `make test-e2e-no-build E2E_GRAFANA_VERSIONS=latest`.
  In CI every version runs in its own job (more stable than running all versions on one runner), using the
  plugin package signed once by the `package-plugin` job and Grafana in production mode.

When raising the minimum Grafana version, update `grafanaDependency`, the `compat/` package versions and
`E2E_GRAFANA_VERSIONS` together.

### End-to-end tests with Playwright

The end-to-end tests in `e2e/` use [Playwright](https://playwright.dev/) (Chromium) against Grafana running in
docker compose with the provisioned data sources and dashboards of `grafana_config/`
(configuration in `playwright.config.ts`).
Playwright runs on the host, so it works on ARM machines (e.g. Apple Silicon) as well.

Install the browser once (after `make install`):

```sh
npx playwright install chromium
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

`scripts/test-e2e.sh` starts one docker compose project per Grafana version (ports 3000, 3001, ...), runs the tests,
prints the Grafana logs of failed versions and tears the containers down again.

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
  e.g. with CSS selector lists or Playwright's `.or()`.
- Screenshots of failed tests are written to `test-results/`; in CI a failed retry also records a trace
  (`npx playwright show-trace <trace.zip>`). CI uploads `test-results/` of failed versions as the
  `playwright-test-results-grafana-<version>` artifact.
- `VERBOSE_TEST_OUTPUT=1` prints the page HTML when a test fails (see `logHTMLOnFailure` in `e2e/helpers.ts`).

## Release process

After step 3 Github Actions should take over and create a new release.
Steps 4 and 5 are for publishing the release to Grafana repository.

1. Make sure a section in the Changelog exists with `## [Unreleased]`
2. Push the changes and merge to the default branch
3. Get the md5 hash of the release from the Github Action or from the release page (text file)
4. Within the Grafana Cloud account a request for a plugin update can be started:
   <https://grafana.com/orgs/frser/plugins>
