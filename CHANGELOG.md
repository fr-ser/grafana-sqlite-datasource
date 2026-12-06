# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com) and follows semantic Versioning.

The following changes are waiting for the next major release:

- supporting only Grafana v10 onwards

## [4.1.3] - 2026-12-06

### Security

- Open the database read-only (`mode=ro`) whenever the path options turn on `query_only` (the default). A query could turn off the `query_only` pragma itself (e.g. `PRAGMA query_only=0; DELETE FROM ...`) and write to the database.
- Keep the path options (including the default `_pragma=query_only(1)`) when the path contains query parameters (e.g. `/data.db?cache=private`). They were appended with a second `?`, which made them part of the last parameter of the path.
- Return an error for a grouping interval of `$__unixEpochGroupSeconds` that is not positive, instead of filling gaps endlessly until the plugin runs out of memory. Gap filling creates at most 1,000,000 rows.

### Fixed

- Time columns declared as `DATE`, `DATETIME` or `TIMESTAMP` no longer return only NULL values. Without being a time column, their values are returned as RFC3339 strings instead of the Go time format (e.g. `2020-01-01 10:00:00 +0000 UTC`).
- `$__unixEpochGroupSeconds` supports arguments with parentheses and quotes, e.g. `$__unixEpochGroupSeconds(strftime('%s', date), 60)`.
- Gap filling no longer returns an invalid result for a column with only NULL values.
- Floating point numbers in text columns keep their precision (e.g. `0.00000012345` instead of `0.000000`).
- `$__from` and `$__to` keep the milliseconds of the time range.
- A negative attach limit (with `unsafe_allow_attach_limit_above_zero`) disables attaching instead of using the default limit of SQLite.
- Query variables use the time range of the dashboard (for `$__from` and `$__to`).
- Query variables work with the plain array field values of newer Grafana versions without relying on the deprecated `toArray`.
- The legacy code editor runs the query on blur instead of on every key stroke, the code editor does not run an unchanged query on blur.
- The query editor and the template variable replacement no longer modify the query object of the panel. The default values of a new query are stored once when the editor opens.
- The data source configuration sets its default values in a single update when it opens, instead of several updates while rendering.

## [4.1.2] - 2026-12-04

### Changed

- Sign the plugin with version 4 of Grafana's signing tool (`@grafana/sign-plugin`).

## [4.1.1] - 2026-12-04

### Fixed

- The health check no longer creates a database file for a path that does not exist, e.g. when the path starts with `//`. It checks the file with SQLite instead of directly accessing the file system, which Grafana's plugin review does not allow.
- The health check finds files of URI paths with encoded characters (e.g. `%20`) with the `file:` path prefix.

## [4.1.0] - 2026-12-04

### Changed

- Lower the minimum Grafana version from 7.3.3 to 7.2.0. The plugin is tested against Grafana 7.2.0, the newest 8.x and 12.x releases and the latest release.

## [4.0.10] - 2026-11-26

### Fixed

- Close the database handle when a health check fails.
- Close query rows when retrieving column types fails.
- Return an error instead of panicking when the first time value is NULL during gap filling.

### Documentation

- Simplify the README installation section while retaining the link to detailed instructions.

## [4.0.9] - 2026-11-24

### Security

- Update `form-data` to 4.0.6 to address GHSA-hmw2-7cc7-3qxx.

### Changed

- Update the Grafana plugin SDK for Go to v0.302.0 and Mage to v1.17.2.

## [4.0.8] - 2026-11-24

### Fixed

- Fix version of grafana signing plugin

## [4.0.7] - 2026-11-24

### Security

- updating the backend (go) and frontend (npm) packages
- Reject database paths with invalid percent-encoding to prevent blocklist bypasses.

## [4.0.6] - 2026-05-11

### Security

- Upgrade Go from 1.26.1 to 1.26.3.
- Upgrade Go and npm packages (see `go.mod` and `package.json`).

## [4.0.5] - 2026-05-11

### Fixed

- Fix release pipeline: Playwright browsers were not installed in the release E2E job, causing all
  tests to fail with a missing Chromium binary.

## [4.0.4] - 2026-05-11

A special thank you to the collaborators on this release:

- [@DedHorse](https://github.com/DedHorse)

### Security

- Fix path-check bypass: the blocklist was applied only to the `Path` field, allowing an attacker
  to reach sensitive files (e.g. `grafana.db`) by placing the full path in `PathPrefix` or by
  splitting it across `PathPrefix` and `Path`. The check now validates the concatenated
  `PathPrefix + Path` string.
- Fix percent-encoding bypass: blocked paths could be reached by percent-encoding characters in
  the URI (e.g. `grafana%2Edb` instead of `grafana.db`). The check now also inspects the
  URL-decoded form of the path.

## [4.0.3] - 2026-04-16

### Fixed

- Improve error message when opening a WAL-mode database from a read-only directory: the hint now
  explains that SQLite requires write access to the directory for the shared-memory (`-shm`) file
  and links to the FAQ for solutions.

### Documentation

- Expand FAQ entry "I want to open a read only database and get errors" with the root cause
  explanation, how to detect WAL mode, and three remediation options (`journal_mode=DELETE`,
  writable directory, `immutable=1`).

## [4.0.2] - 2026-04-02

### Security

- update Go to 1.26.1 (CVE-2025-68121) and grpc to v1.80.0 (CVE-2026-33186)
- update frontend and backend dependencies

## [4.0.1] - 2026-02-16

### Security

- updating the backend (go) and frontend (npm) packages

## [4.0.0] - 2026-02-15

This is a "semantic versioning" major release and contains breaking changes.

**Migration Instructions:** The following is the list of breaking changes and how to deal with them.

- **AttachLimit**: The attach limit has been set to 0 by default.
  In order to set a value above 0 the `unsafe_allow_attach_limit_above_zero` plugin configuration value has to be set.
- **Default Grafana Internal Blocklist**: The plugin blocks various grafana internal paths by default now.
  In to unblock those set `unsafe_disable_grafana_internal_blocklist` in the plugin configuration.
  As per the release of this version the blocked path elements are the following:

  - grafana.db

  For an up to date list please see the plugin documentation

- **Default Security Path Blocklist**: The plugin blocks various security related paths by default now.
  In to unblock those set `unsafe_disable_security_blocklist` in the plugin configuration.
  As per the release of this version the blocked path elements are the following:

  - .aws
  - .config/gcloud
  - .azure
  - .kube/config
  - .docker/config
  - .ssh
  - .gnupg
  - .pki
  - /etc/shadow
  - /etc/passwd
  - /etc/gshadow
  - /proc/
  - /sys/
  - .env
  - credentials
  - .git/config
  - .netrc
  - .npmrc
  - .pypirc
  - id_rsa
  - id_dsa
  - id_ecdsa
  - id_ed25519

  For an up to date list please see the plugin documentation

- **Read only connection**: The plugin now sets the `_pragma=query_only(1)` path option if not specified otherwise.
  To prevent this use `unsafe_disable_query_only_path_option`.

### Security

- the default value of "AttachLimit" is now 0 (can be adjusted)
- there is a list of "security related" path prefixes, which are blocked by default (can be adjusted)
- adding `_pragma=query_only(1)` as a default path option (can be adjusted)

## [3.8.2] - 2025-10-19

### Security

- Upgraded some frontend packages due to security alerts

## [3.8.1] - 2025-10-19

### Changed

- Replaced the Linux 32-Bit ARM build with an ARMv6 build.
  This was already the case in v 3.5.0 and below.
  This should allow seamless usage of the plugin on Raspberry Pi Zero models.

## [3.8.0] - 2025-07-04

### Security

- Added the "block_list" option to allow setting a list of SQLite paths that cannot be accessed

## [3.7.0] - 2025-07-01

### Changed

- updated the underlying sqlite library (using SQLite 3.50.1)

## [3.6.0] - 2025-03-11

### Changed

- updated the underlying sqlite library

## [3.5.0] - 2024-03-08

### Added

- Added the ability to use "**text" and "**value" columns for query variables

## [3.4.0] - 2023-12-26

A special thank you to the collaborators on this release:

- [@eeddaann](https://github.com/eeddaann)

### Added

- added support for Grafana annotations

## [3.3.3] - 2023-07-21

### Changed

- updated frontend packages with the grafana/create-plugin tool

## [3.3.2] - 2023-07-19

### Fixed

- queries without any content (i.e. "-- not a query") do not cause the plugin to hang

### Changed

- updated the underlying sqlite library

## [3.3.1] - 2023-07-01

### Fixed

- Closing database connections after every query (bug from v3.3.0)

### Changed

- Functional regression: a query without any content (i.e. "-- not a query") causes the plugin to hang

## [3.3.0] - 2023-06-11

### Changed

- updated sqlite package version to allow setting limits

### Security

- add option to set `SQLITE_LIMIT_ATTACHED` (current default 10).
  In a future version the default will be reduced to 0.

## [3.2.0] - 2023-05-25

### Changed

- updated go version and go grafana plugin sdk
- use grafana plugin sdk mage file to build the plugin
- update grafana plugin npm packages

## [3.1.4] - 2023-05-17

Nothing user facing was changed.
The only difference is a change in meta data to accommodate new Grafana plugin checks.

## [3.1.3] - 2023-05-06

### Changed

- updated go SQLite package to v1.22.1 to fix timezone issues in SQLite

## [3.1.2] - 2022-09-11

### Changed

- updated go SQLite package

## [3.1.1] - 2022-09-11

### Changed

- removed the "name" metadata from data frames

## [3.1.0] - 2022-07-09

### Changed

- Using a different component as the SQL editor
- Updated Readme and added more docs (e.g. example queries)
- improved error message for database checks on folder paths

I would like to thank the sponsors of this project

- one-time: [@nikolaialex](https://github.com/nikolaialex)

## [3.0.1] - 2022-03-15

This release should show no feature changes.
Some underlying packages have been updated, which should improve stability and security but not have any other noticeable impact.

### Changed

- Fixed some typos in the readme
- Removed the upper Grafana version constraint for the plugin
- Update grafana plugin sdk for the backend
- Updated grafana buildkit and test tool versions for the frontend

## [3.0.0] - 2022-02-26

This release moved to a new underlying SQLite library: <https://pkg.go.dev/modernc.org/sqlite>.
This should have no big changes to regular queries but can have effects on more subtle configurations (e.g. path options).
Fore more information see the `Changed` section below.

This library has no dependency on CGO, which allows much easier cross-compilation for other systems. This way the
plugin has a much simpler build process now and also supports more platforms (see information below under `Added`)

### Added

- Added new platforms to the release: Darwin (MacOS) for ARM (Apple Silicon) and FreeBSD for AMD64

### Changed

- Changed the underlying SQLite library to: <https://pkg.go.dev/modernc.org/sqlite>.
  While the general SQLite features and especially queries should remain unchanged by this, path options need to be checked for compatibility with the new library now.
  Please refer to the link above for more information on the options.

### Removed

- No separate release is created anymore for ARM v7. ARM v6 should suffice for all devices. If that
  is not the case for your device, please open a new issue.

## [2.2.1] - 2021-12-14

### Added

- An additional option `securePathOptions` has been added in case the user wants to protect some options (typically credentials).
  For examples see here: <https://github.com/mattn/go-sqlite3#connection-string>

## [2.2.0] - 2021-11-16

The plugin now supports adding a Path Prefix and Options to the SQLite connection string.

### Added

- Ability to provide a prefix and options in the connection string. For examples see here:
  <https://github.com/mattn/go-sqlite3#connection-string>

### Changed

- slightly changed the Plugin Health Check (when adding the data source) to provide better error messages.
- conversion errors during a query are now logged at DEBUG level to avoid too large log files.

## [2.1.1] - 2021-10-24

This release adds support for sub second precision for unix time.

### Added

- When using numeric values for a timestamp in SQLite (unix timestamp) the plugin now supports precision below the second (at nanosecond precision)

## [2.1.0] - 2021-08-08

This release adds the JSON extension to the compiled SQLite code.

### Added

- JSON extension for SQLite

## [2.0.2] - 2021-08-07

This release adds testing against Grafana v8.1.0 and fixes an issue with query variables.

### Fixed

- Query variables can now also be used in Grafana v8.X.X

## [2.0.1] - 2021-07-27

This release fixes some long standing issues that prevented the right use of the alerting feature of the plugin even though it was enabled already.

### Fixed

- Using the `$__from` and `$__to` variables for alerting
- Fixing a caching bug for the query (for alerting)

## [2.0.0] - 2021-05-07

All current Raspberry Pi Zero and 1 models have an ARMv6 architecture.
All other models (2 Mod. B v1.2, 3 and 4) have an 64Bit ARMv8 architecture.
As only the Raspberry Pi 2 Mod. B has an ARMv7 architecture this is not used as default anymore.
The Raspberry Pi 2 Mod. B will require a manual installation and all others will be handled via the Grafana CLI.

### Changed

- Using ARMv6 instead of ARMv7 as 32Bit ARM default

## [1.2.1] - 2021-04-05

### Added

- More debug level logging from the plugin

### Fixed

- The type inference of columns in the backend is now ignoring the letter casing

## [1.2.0] - 2021-03-31

### Added

- The response of the plugin includes the final query as metadata and can be checked in the inspector now
- Macro `unixEpochGroupSeconds`:
  - replace time columns with an expression to group by
  - Allow filling up missing values with `NULL`

### Fixed

- return additional time formatted column for time-series formats as normal values (previously they were skipped)

## [1.1.0] - 2021-03-27

### Added

- Experimental support for MacOS (no static linking)

## [1.0.3] - 2021-03-26

### Fixed

- Showing better error messages for certain fail conditions of the plugin health check (e.g. permission error)

## [1.0.2] - 2021-03-23

### Fixed

- Fixed bug preventing using query variables when SQLite is the default datasource (<= Grafana 7.4)

## [1.0.1] - 2021-03-21

### Added

- Enabled the `alerting` feature for the plugin (no code change)

## [1.0.0] - 2021-03-13

No breaking change was introduced but due to code stability the first major version is released.

### Fixed

- variables like `$__interval` and `$__interval_ms` are supported now

## [0.2.7] - 2021-01-07

### Changed

- Changing plugin name to SQLite
- added category to plugin.json for better grouping on the Grafana homepage
- updated Readme after first official release of plugin on Grafana homepage

## [0.2.6] - 2021-01-03

### Added

- Documentation about the time conversion in the README and in the query editor help text.

## [0.2.5] - 2020-12-19

### Fixed

- Correct handling of "NUMERIC" columns with mixed data (e.g. float and integer)

## [0.2.4] - 2020-12-13

### Added

- Added option to explicitly convert backend data frame to time series:

  - This requires the initial data frame to be in a [Long Format](https://grafana.com/docs/grafana/latest/developers/plugins/data-frames/#long-format)
  - The resulting time series consists of one data frame per metric

## [0.2.3] - 2020-11-28

### Changed

- Releasing arm6 (RaspberryPi Zero) as separate distribution (Github only)

### Fixed

- Renamed the arm7 executable to arm (newer Raspberry Models should run fine now)

## [0.2.2] - 2020-12-24

### Changed

- Different content of zip file published with Github release according to new Grafana v7.3 standards

## [0.2.1] - 2020-11-22

### Added

- Query variables are now supported

## [0.2.0] - 2020-11-20

### Added

- The plugin is now signed

### Changed

- For Signing grafana-toolkit 7.3.3 was necessary. The grafana version to test against was bumped to version 7.3.3

## [0.1.3] - 2020-11-02

### Fixed

- Fixed: Handling of NULL values in queries is now correct

## [0.1.2] - 2020-10-28

First "working" version

### Fixed

- Fixed: Plugin files in the zip file are now executable
