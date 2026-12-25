# 1. Raising the minimum Grafana version

- Status: accepted
- Date: 2026-12-25

## Context

`grafanaDependency` in `src/plugin.json` declares which Grafana versions a release of the plugin supports. When a
release raises the minimum, the question is what happens to users of older Grafana versions: do they get the last release
that supports their version, or the newest one, which may not work?

Grafana hardly documents this. The user documentation only says that the "latest version" is installed. Therefore, we
tested it.

### How it works

grafana.com knows the `grafanaDependency` of every published plugin version, and Grafana sends its own version with the
requests. In most Grafana versions, installing a plugin without naming a version therefore selects the **newest
compatible version**, not the newest one.

This does not work in Grafana 10.2 to 11.x. Grafana
[confirmed the bug](https://grafana.com/whats-new/2025-05-05-enforcing-stricter-version-compatibility-checks-in-plugin-cli-install-commands/)
for the command line and fixed it in 12.0:

> Since Grafana v10.2, the endpoint to check compatible versions when installing a plugin using grafana cli plugins
> install changed, which led to Grafana dependency versions no longer being taken into account.

The install button has the same problem in some of these versions, which the announcement does not mention.

### Test results

Tested on 2026-12-25 with the Linux (amd64) releases of Grafana OSS. As all recent versions of this plugin support
Grafana 7, other plugins were used whose newest version was too new for the tested Grafana version.

| Grafana version        | `grafana cli plugins install <id>` | Install button in the plugin catalog |
| ---------------------- | ---------------------------------- | ------------------------------------ |
| 7.5.17                 | newest compatible                  | not tested                           |
| 8.5.27, 9.5.21         | newest compatible                  | newest compatible                    |
| 10.0.13                | newest compatible                  | newest compatible                    |
| 10.2.9, 10.4.19        | **newest, even if incompatible**   | **newest, even if incompatible**     |
| 11.0.0                 | **newest, even if incompatible**   | **newest, even if incompatible**     |
| 11.5.2, 11.6.0         | **newest, even if incompatible**   | newest compatible                    |
| 12.0.0, 12.1.0, 12.2.0 | newest compatible                  | newest compatible                    |
| 12.4.0, 13.0.0         | newest compatible                  | not tested                           |
| 13.2.0                 | newest compatible                  | newest compatible                    |

Further observations:

- `grafana cli plugins update <id>` behaves like the installation: 9.5.21 and 10.0.13 updated to the newest compatible
  version, 10.2.9, 10.4.19 and 11.5.2 to an incompatible one. If the newest compatible version was already installed, it
  was kept, also in 10.4.19 and 11.5.2.
- Grafana does not reliably protect itself when it starts: 10.4.19 loaded a plugin that requires 11.6 without an error.
- If no version of a plugin is compatible, the installation fails with an error (seen in 10.0.13 and 12.0.0).

## Decision

- `grafanaDependency` is the only mechanism to drop old Grafana versions. We rely on the fallback and do not publish
  separate builds for old Grafana versions.
- Before raising the minimum, check whether any of the dropped versions is in the affected range (10.2 to 11.x):
  - Dropping only versions before 10.2, e.g. with `>=10.0.0`, is safe.
  - Dropping versions from 10.2 to 11.x gives many of their users a version that is not made for their Grafana. Only do
    this when few installations are left, and mention in the changelog how to install the last compatible version.

## Consequences

- Users of dropped Grafana versions before 10.2 stay on the last compatible release, also for new installations. They get
  no more fixes, including security fixes, so that release should be in a good state.
- Users of a dropped version in the affected range have to name the version themselves:
  `grafana cli plugins install frser-sqlite-datasource <version>`.
- The fallback is not a documented guarantee and can change. Test it again before relying on it for another version.

## How to test it again

grafana.com marks the compatible versions for the Grafana version in the header:

```sh
curl -s https://grafana.com/api/plugins/frser-sqlite-datasource/versions \
  -H "grafana-version: 9.5.21" -H "grafana-os: linux" -H "grafana-arch: amd64" \
  | jq -r '.items[] | [.version, .grafanaDependency, .isCompatible] | @tsv'
```

This only shows what grafana.com offers. Whether Grafana respects it has to be tested with the Grafana version itself:
install a plugin whose newest version is too new for it, but which also has an older compatible version, and compare the
installed version with the list. In the tests these were `grafana-clickhouse-datasource`,
`grafana-metricsdrilldown-app`, `grafana-pathfinder-app` and `volkovlabs-form-panel`.

## References

- [What's new in Grafana 12.0: stricter version compatibility checks](https://grafana.com/whats-new/2025-05-05-enforcing-stricter-version-compatibility-checks-in-plugin-cli-install-commands/)
- [Upgrade guide of Grafana 12.0](https://grafana.com/docs/grafana/latest/upgrade-guide/upgrade-v12.0/)
- [Best practices for plugins: `grafanaDependency`](https://grafana.com/developers/plugin-tools/key-concepts/best-practices)
- [grafana/grafana#29660](https://github.com/grafana/grafana/issues/29660): a comment from 2020 mentions that the server
  only sends the matching versions
