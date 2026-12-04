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

### Grafana plugin validator

Grafana reviews plugins for the plugin catalog with its [plugin validator](https://github.com/grafana/plugin-validator)
(e.g. semgrep code rules: no file system access with the `os` package, ignoring `// nosemgrep` comments;
osv-scanner: no critical or high severity vulnerabilities in `package-lock.json`, dev dependencies included).
The `validate-plugin` CI job runs it on the packaged plugin and the source code when a branch would create a release
(the semantic-release dry run of `verify-release` finds releasable commits, e.g. `fix` or `feat`). Run it for any
branch with "Run workflow" of the `code` workflow in GitHub Actions (manual runs never create a release).
The release workflow validates the release package again. This is why semantic-release is not a devDependency but runs with `npx` in
`scripts/semantic-release.sh`: it depends on `npm`, which bundles a vulnerable `tar`.
Run it locally (in Docker, with the latest validator) after building the plugin:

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
