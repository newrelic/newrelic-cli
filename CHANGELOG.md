<a name="v0.118.0"></a>
## [v0.118.0] - 2026-12-18
### Features
- **aimonitoring:** add playground run and models commands ([#2057](https://github.com/newrelic/newrelic-cli/issues/2057))
- **aimonitoring:** add playground results, history, config and evaluators commands ([#2056](https://github.com/newrelic/newrelic-cli/issues/2056))
- **aimonitoring:** add the aimonitoring model-provider list sub-command ([#2047](https://github.com/newrelic/newrelic-cli/issues/2047))

<a name="v0.117.11"></a>
## [v0.117.11] - 2026-12-16
### Bug Fixes
- **aimonitoring:** provide user with a more helpful message when datasets are not enabled ([#2048](https://github.com/newrelic/newrelic-cli/issues/2048))

<a name="v0.117.10"></a>
## [v0.117.10] - 2026-12-15
<a name="v0.117.9"></a>
## [v0.117.9] - 2026-12-14
### Bug Fixes
- **security:** bump Go to 1.26.12, golang.org/x/net to 0.65.0 and release tooling deps ([#2044](https://github.com/newrelic/newrelic-cli/issues/2044))

<a name="v0.117.8"></a>
## [v0.117.8] - 2026-12-10
### Bug Fixes
- **aimonitoring:** add the `aimonitoring dataset create-json` sub-command ([#1956](https://github.com/newrelic/newrelic-cli/issues/1956))

<a name="v0.117.7"></a>
## [v0.117.7] - 2026-12-10
<a name="v0.117.6"></a>
## [v0.117.6] - 2026-12-08
### Bug Fixes
- **deps:** bump alpine 3.24 -> 3.25.0 ([#1902](https://github.com/newrelic/newrelic-cli/issues/1902))

### Documentation Updates
- **readme:** remove the Snap package from the supported install methods ([#2037](https://github.com/newrelic/newrelic-cli/issues/2037))

<a name="v0.117.5"></a>
## [v0.117.5] - 2026-12-07
### Bug Fixes
- **build:** make the recipes.zip check fail closed, and pin the build's tools and actions ([#1991](https://github.com/newrelic/newrelic-cli/issues/1991))

<a name="v0.117.4"></a>
## [v0.117.4] - 2026-12-02
### Bug Fixes
- **release:** sign the Windows exe inside goreleaser so the zip, checksums, .sig and Scoop manifest all describe the signed binary ([#1968](https://github.com/newrelic/newrelic-cli/issues/1968))

<a name="v0.117.3"></a>
## [v0.117.3] - 2026-12-01
### Bug Fixes
- **security:** bump Go to 1.26.11 and otel to 1.47.0 ([#1965](https://github.com/newrelic/newrelic-cli/issues/1965))

<a name="v0.117.2"></a>
## [v0.117.2] - 2026-11-29
<a name="v0.117.1"></a>
## [v0.117.1] - 2026-11-24
<a name="v0.117.0"></a>
## [v0.117.0] - 2026-11-19
### Documentation Updates
- add .github/PUBLISHING.md — published asset inventory ([#1949](https://github.com/newrelic/newrelic-cli/issues/1949))

### Features
- **aimonitoring:** add support for dataset search, version list, dataset delete, version delete via CLI ([#1950](https://github.com/newrelic/newrelic-cli/issues/1950))

<a name="v0.116.4"></a>
## [v0.116.4] - 2026-11-17
### Bug Fixes
- **release:** replace unsigned Windows zip, re-sign checksums after Authenticode sign ([#1948](https://github.com/newrelic/newrelic-cli/issues/1948))

<a name="v0.116.3"></a>
## [v0.116.3] - 2026-11-17
### Bug Fixes
- **security:** GPG signature verification and recipes integrity check (re-land of [#1943](https://github.com/newrelic/newrelic-cli/issues/1943)) ([#1947](https://github.com/newrelic/newrelic-cli/issues/1947))

<a name="v0.116.2"></a>
## [v0.116.2] - 2026-11-16
### Bug Fixes
- Revert GPG signature verification and recipes integrity check ([#1943](https://github.com/newrelic/newrelic-cli/issues/1943)) ([#1946](https://github.com/newrelic/newrelic-cli/issues/1946))

<a name="v0.116.1"></a>
## [v0.116.1] - 2026-11-16
### Bug Fixes
- **security:** GPG signature verification and recipes integrity check ([#1943](https://github.com/newrelic/newrelic-cli/issues/1943))

<a name="v0.116.0"></a>
## [v0.116.0] - 2026-11-12
### Features
- **release:** print publish workflow run URL at end of orchestrate ([#1937](https://github.com/newrelic/newrelic-cli/issues/1937))

<a name="v0.115.11"></a>
## [v0.115.11] - 2026-11-12
### Bug Fixes
- undo CHANGELOG entry for v0.115.11 (second failed release attempt) ([#1927](https://github.com/newrelic/newrelic-cli/issues/1927))
- undo CHANGELOG entry for v0.115.11 (release did not complete) ([#1925](https://github.com/newrelic/newrelic-cli/issues/1925))
- **release:** fix write-all permissions on snapshot.yml ([#1926](https://github.com/newrelic/newrelic-cli/issues/1926))
- **release:** strip URI template from upload URL; revert goreleaser auto-commits ([#1934](https://github.com/newrelic/newrelic-cli/issues/1934))
- **release:** replace action-get-latest-tag with GITHUB_REF_NAME to fix tag-clobber failure ([#1931](https://github.com/newrelic/newrelic-cli/issues/1931))
- **release:** clean OIL temp files before goreleaser, revert CHANGELOG v0.115.11 ([#1930](https://github.com/newrelic/newrelic-cli/issues/1930))
- **release:** read include_oil via API, fix run-name, drop redundant snapshot, revert CHANGELOG ([#1929](https://github.com/newrelic/newrelic-cli/issues/1929))
- **release:** remove Snapcraft, fix include_oil tag read, revert failed v0.115.11 CHANGELOG ([#1928](https://github.com/newrelic/newrelic-cli/issues/1928))
- **release:** remove aws cli install step; ubuntu-latest now ships AWS CLI v2 ([#1936](https://github.com/newrelic/newrelic-cli/issues/1936))
- **release:** use application/octet-stream for checksum uploads; revert goreleaser auto-commits ([#1933](https://github.com/newrelic/newrelic-cli/issues/1933))
- **release:** fix permissions cap, broken upload action, and OIL S3 ordering ([#1924](https://github.com/newrelic/newrelic-cli/issues/1924))
- **release:** fix windows installer upload URL, snap dependency, and action-get-latest-tag ([#1935](https://github.com/newrelic/newrelic-cli/issues/1935))
- **release:** gate jobs on main; fix invalid expression in uses ([#1923](https://github.com/newrelic/newrelic-cli/issues/1923))
- **release:** quote step names containing colons ([#1922](https://github.com/newrelic/newrelic-cli/issues/1922))
- **release:** replace upload-release-asset action with curl ([#1921](https://github.com/newrelic/newrelic-cli/issues/1921))
- **release:** revert svu to [@latest](https://github.com/latest) matching old scripts/release.sh ([#1920](https://github.com/newrelic/newrelic-cli/issues/1920))
- **release:** replace IAM credentials with OIDC; split into orchestrate/publish workflows ([#1919](https://github.com/newrelic/newrelic-cli/issues/1919))

<a name="v0.115.10"></a>
## [v0.115.10] - 2026-11-10
<a name="v0.115.9"></a>
## [v0.115.9] - 2026-11-09
### Bug Fixes
- **install:** fix license key lookup and validation for accounts with >1,000 ingest keys ([#1918](https://github.com/newrelic/newrelic-cli/issues/1918))

<a name="v0.115.8"></a>
## [v0.115.8] - 2026-11-05
<a name="v0.115.7"></a>
## [v0.115.7] - 2026-10-29
### Bug Fixes
- **security:** bump golang.org/x/net to v0.62.0 — addresses CVE-2026-39821 and related x/net vulnerabilities ([#1917](https://github.com/newrelic/newrelic-cli/issues/1917))

<a name="v0.115.6"></a>
## [v0.115.6] - 2026-10-29
<a name="v0.115.5"></a>
## [v0.115.5] - 2026-10-29
<a name="v0.115.4"></a>
## [v0.115.4] - 2026-10-29
<a name="v0.115.3"></a>
## [v0.115.3] - 2026-10-27
<a name="v0.115.2"></a>
## [v0.115.2] - 2026-10-14
<a name="v0.115.1"></a>
## [v0.115.1] - 2026-10-13
### Bug Fixes
- **deps:** upgrade Go to 1.26.9 and fix all Trivy/Grype/Dependabot security findings ([#1901](https://github.com/newrelic/newrelic-cli/issues/1901))

<a name="v0.115.0"></a>
## [v0.115.0] - 2026-10-07
### Features
- **aimonitoring:** add newrelic aimonitoring command ([#1892](https://github.com/newrelic/newrelic-cli/issues/1892))

<a name="v0.114.6"></a>
## [v0.114.6] - 2026-10-06
### Bug Fixes
- **fleetcontrol:** default configuration create to AgentConfig, add --show-metadata ([#1893](https://github.com/newrelic/newrelic-cli/issues/1893))

<a name="v0.114.5"></a>
## [v0.114.5] - 2026-10-05
<a name="v0.114.4"></a>
## [v0.114.4] - 2026-10-02
<a name="v0.114.3"></a>
## [v0.114.3] - 2026-10-01
### Bug Fixes
- **profile:** fix name truncation for dotted identifiers and related UX issues ([#1885](https://github.com/newrelic/newrelic-cli/issues/1885))

<a name="v0.114.2"></a>
## [v0.114.2] - 2026-09-29
<a name="v0.114.1"></a>
## [v0.114.1] - 2026-09-29
<a name="v0.114.0"></a>
## [v0.114.0] - 2026-09-25
### Features
- **iam:** add usermanagement and accessmanagement CLI commands ([#1842](https://github.com/newrelic/newrelic-cli/issues/1842))

<a name="v0.113.19"></a>
## [v0.113.19] - 2026-09-24
<a name="v0.113.18"></a>
## [v0.113.18] - 2026-09-23
<a name="v0.113.17"></a>
## [v0.113.17] - 2026-09-22
### Bug Fixes
- **deps:** bump alpine 3.24.1 -> 3.24.2 ([#1890](https://github.com/newrelic/newrelic-cli/issues/1890))

<a name="v0.113.16"></a>
## [v0.113.16] - 2026-09-16
<a name="v0.113.15"></a>
## [v0.113.15] - 2026-09-10
<a name="v0.113.14"></a>
## [v0.113.14] - 2026-09-09
### Bug Fixes
- **release:** stop fetching install.ps1 from GitHub Release — use checkout copy instead ([#1886](https://github.com/newrelic/newrelic-cli/issues/1886))

<a name="v0.113.13"></a>
## [v0.113.13] - 2026-09-09
<a name="v0.113.12"></a>
## [v0.113.12] - 2026-09-08
<a name="v0.113.11"></a>
## [v0.113.11] - 2026-09-07
### Bug Fixes
- **security:** bump google.golang.org/grpc to v1.83.1 in tools ([#1881](https://github.com/newrelic/newrelic-cli/issues/1881))

<a name="v0.113.10"></a>
## [v0.113.10] - 2026-09-03
<a name="v0.113.9"></a>
## [v0.113.9] - 2026-08-31
<a name="v0.113.8"></a>
## [v0.113.8] - 2026-08-27
### Bug Fixes
- **fleetcontrol:** paginate fleet search across all pages ([#1874](https://github.com/newrelic/newrelic-cli/issues/1874))
- **security:** bump Go toolchain to 1.26.7 and patch Alpine OpenSSL CVEs ([#1875](https://github.com/newrelic/newrelic-cli/issues/1875))

<a name="v0.113.7"></a>
## [v0.113.7] - 2026-08-21
<a name="v0.113.6"></a>
## [v0.113.6] - 2026-08-17
### Bug Fixes
- **security:** bump Go toolchain to 1.26.6 to fix 4 stdlib CVEs ([#1873](https://github.com/newrelic/newrelic-cli/issues/1873))

<a name="v0.113.5"></a>
## [v0.113.5] - 2026-08-13
### Bug Fixes
- fix all open Dependabot vulnerabilities (5 CVEs across go.mod + tools/go.mod) ([#1872](https://github.com/newrelic/newrelic-cli/issues/1872))

<a name="v0.113.4"></a>
## [v0.113.4] - 2026-08-06
<a name="v0.113.3"></a>
## [v0.113.3] - 2026-07-27
<a name="v0.113.2"></a>
## [v0.113.2] - 2026-07-21
<a name="v0.113.1"></a>
## [v0.113.1] - 2026-07-17
<a name="v0.113.0"></a>
## [v0.113.0] - 2026-07-17
### Bug Fixes
- **install:** exit non-zero when a targeted install installs no recipes ([#1865](https://github.com/newrelic/newrelic-cli/issues/1865))

### Features
- **region:** add GOV/FedRAMP region support ([#1866](https://github.com/newrelic/newrelic-cli/issues/1866))

<a name="v0.112.18"></a>
## [v0.112.18] - 2026-07-15
### Bug Fixes
- **deps:** Consolidated Dependabot alerts cleanup — July 2026 edition (goreleaser v2 migration, 37 alerts closed)

<a name="v0.112.17"></a>
## [v0.112.17] - 2026-07-08
<a name="v0.112.16"></a>
## [v0.112.16] - 2026-07-08
<a name="v0.112.15"></a>
## [v0.112.15] - 2026-06-30
<a name="v0.112.14"></a>
## [v0.112.14] - 2026-06-29
<a name="v0.112.13"></a>
## [v0.112.13] - 2026-06-18
<a name="v0.112.12"></a>
## [v0.112.12] - 2026-06-18
### Bug Fixes
- **deps:** bump alpine 3.24.0 -> 3.24.1 + apk upgrade for libssl/libcrypto CVEs ([#1855](https://github.com/newrelic/newrelic-cli/issues/1855))

<a name="v0.112.11"></a>
## [v0.112.11] - 2026-06-16
### Bug Fixes
- **deps:** bump golang.org/x/net and Go to resolve NR-576378 CVEs ([#1852](https://github.com/newrelic/newrelic-cli/issues/1852))

<a name="v0.112.10"></a>
## [v0.112.10] - 2026-06-03
<a name="v0.112.9"></a>
## [v0.112.9] - 2026-05-28
<a name="v0.112.8"></a>
## [v0.112.8] - 2026-05-25
### Bug Fixes
- **deps:** bump github.com/newrelic/newrelic-client-go/v2 from v2.83.0 to v2.86.1

<a name="v0.112.7"></a>
## [v0.112.7] - 2026-05-18
<a name="v0.112.6"></a>
## [v0.112.6] - 2026-05-14
### Bug Fixes
- bump Go stdlib to 1.26.3 to resolve 21 CVEs ([#1846](https://github.com/newrelic/newrelic-cli/issues/1846))

<a name="v0.112.5"></a>
## [v0.112.5] - 2026-05-12
<a name="v0.112.4"></a>
## [v0.112.4] - 2026-05-12
### Bug Fixes
- **ci:** add explicit permissions to GitHub Actions workflows ([#1841](https://github.com/newrelic/newrelic-cli/issues/1841))

<a name="v0.112.3"></a>
## [v0.112.3] - 2026-05-08
<a name="v0.112.2"></a>
## [v0.112.2] - 2026-05-06
### Bug Fixes
- bump Alpine base image to 3.23.4 to resolve CVEs ([#1838](https://github.com/newrelic/newrelic-cli/issues/1838))
- **autodiscovery:** add `NEW_RELIC_SKIP_AUTODISCOVERY` env var to skip autodiscovery for targeted installs ([#1840](https://github.com/newrelic/newrelic-cli/issues/1840))

<a name="v0.112.1"></a>
## [v0.112.1] - 2026-04-27
<a name="v0.112.0"></a>
## [v0.112.0] - 2026-04-27
### Bug Fixes
- **fleetcontrol:** Add missing support for members list cursor following ([#1836](https://github.com/newrelic/newrelic-cli/issues/1836))

### Features
- **region:** add Japan (JP) region support ([#1833](https://github.com/newrelic/newrelic-cli/issues/1833))

<a name="v0.111.7"></a>
## [v0.111.7] - 2026-04-20
<a name="v0.111.6"></a>
## [v0.111.6] - 2026-04-15
<a name="v0.111.5"></a>
## [v0.111.5] - 2026-04-02
<a name="v0.111.4"></a>
## [v0.111.4] - 2026-04-02
### Bug Fixes
- **fleetcontrol:** Add --operating-system flag to configuration create flags ([#1822](https://github.com/newrelic/newrelic-cli/issues/1822))

<a name="v0.111.3"></a>
## [v0.111.3] - 2026-03-31
### Documentation Updates
- **fleetcontrol:** improve command system documentation ([#1819](https://github.com/newrelic/newrelic-cli/issues/1819))

<a name="v0.111.2"></a>
## [v0.111.2] - 2026-03-26
### Bug Fixes
- **deps:** Update google.golang.org/grpc to v1.79.3 to address CVE-2026-33186 ([#1818](https://github.com/newrelic/newrelic-cli/issues/1818))

<a name="v0.111.1"></a>
## [v0.111.1] - 2026-03-25
### Bug Fixes
- **deps:** Update Go to 1.26.1 and go-git to 5.16.5 to address CVE-2026-27142 and CVE-2026-25679 ([#1785](https://github.com/newrelic/newrelic-cli/issues/1785))
- **release:** Add -64 flag to goversioninfo for Go 1.26 compatibility ([#1817](https://github.com/newrelic/newrelic-cli/issues/1817))

<a name="v0.111.0"></a>
## [v0.111.0] - 2026-03-18
### Features
- modify copies from several installation steps and remove logs-integration-agent-control logic ([#1811](https://github.com/newrelic/newrelic-cli/issues/1811))

<a name="v0.110.0"></a>
## [v0.110.0] - 2026-03-16
### Features
- **deps:** Revert PRs [#1806](https://github.com/newrelic/newrelic-cli/issues/1806) and [#1808](https://github.com/newrelic/newrelic-cli/issues/1808) - Urgent fix ([#1809](https://github.com/newrelic/newrelic-cli/issues/1809))

<a name="v0.109.0"></a>
## [v0.109.0] - 2026-03-16
### Bug Fixes
- **dashboard:** handle missing thresholds and multiple account IDs in JSON to HCL converter ([#1799](https://github.com/newrelic/newrelic-cli/issues/1799))
- **release:** Use Go 1.26-compatible goversioninfo fork ([#1808](https://github.com/newrelic/newrelic-cli/issues/1808))

### Features
- **dashboard:** add billboard settings support to JSON to HCL converter ([#1745](https://github.com/newrelic/newrelic-cli/issues/1745))

<a name="v0.108.1"></a>
## [v0.108.1] - 2026-03-10
<a name="v0.108.0"></a>
## [v0.108.0] - 2026-03-09
### Bug Fixes
- **docs:** update GPG public key fingerprint in README ([#1800](https://github.com/newrelic/newrelic-cli/issues/1800))

### Features
- Modify final links for agent control ([#1803](https://github.com/newrelic/newrelic-cli/issues/1803))

<a name="v0.107.2"></a>
## [v0.107.2] - 2026-03-04
### Bug Fixes
- update alpine image to the latest version ([#1797](https://github.com/newrelic/newrelic-cli/issues/1797))

<a name="v0.107.1"></a>
## [v0.107.1] - 2026-03-03
### Bug Fixes
- **security:** prevent command injection in tf-delist command ([#1796](https://github.com/newrelic/newrelic-cli/issues/1796))

<a name="v0.107.0"></a>
## [v0.107.0] - 2026-02-19
### Features
- **fleetcontrol:** Add a new package to support managing Fleet Control Ops ([#1794](https://github.com/newrelic/newrelic-cli/issues/1794))

<a name="v0.106.23"></a>
## [v0.106.23] - 2026-02-16
### Bug Fixes
- upgrade Alpine and Go to resolve trivy issues ([#1786](https://github.com/newrelic/newrelic-cli/issues/1786))
- **release:** disable provenance and SBOM for Alpine 3.21 compatibility ([#1791](https://github.com/newrelic/newrelic-cli/issues/1791))

<a name="v0.106.22"></a>
## [v0.106.22] - 2026-02-06
### Bug Fixes
- **cli:** revert addition of support for credentials check, [#1783](https://github.com/newrelic/newrelic-cli/issues/1783) ([#1784](https://github.com/newrelic/newrelic-cli/issues/1784))

<a name="v0.106.21"></a>
## [v0.106.21] - 2026-02-06
<a name="v0.106.20"></a>
## [v0.106.20] - 2026-02-03
### Bug Fixes
- **cli:** add support for creds check ([#1783](https://github.com/newrelic/newrelic-cli/issues/1783))

<a name="v0.106.19"></a>
## [v0.106.19] - 2026-02-02
<a name="v0.106.18"></a>
## [v0.106.18] - 2026-02-02
<a name="v0.106.17"></a>
## [v0.106.17] - 2026-02-02
<a name="v0.106.16"></a>
## [v0.106.16] - 2026-01-22
### Bug Fixes
- **deps:** fix vulnerabilities, January 2026 edition ([#1774](https://github.com/newrelic/newrelic-cli/issues/1774))

<a name="v0.106.15"></a>
## [v0.106.15] - 2026-01-20
<a name="v0.106.14"></a>
## [v0.106.14] - 2026-01-20
<a name="v0.106.13"></a>
## [v0.106.13] - 2026-01-15
<a name="v0.106.12"></a>
## [v0.106.12] - 2026-01-13
<a name="v0.106.11"></a>
## [v0.106.11] - 2026-01-13
<a name="v0.106.10"></a>
## [v0.106.10] - 2026-01-12
<a name="v0.106.9"></a>
## [v0.106.9] - 2026-01-06
### Bug Fixes
- **nrqldroprules:** update EOL date, in light of the new effective date, June 30, 2026 ([#1773](https://github.com/newrelic/newrelic-cli/issues/1773))

<a name="v0.106.8"></a>
## [v0.106.8] - 2025-12-19
### Bug Fixes
- **newrelic-entity:** fix timestamp issue in entity deployment marker ([#1760](https://github.com/newrelic/newrelic-cli/issues/1760))

<a name="v0.106.7"></a>
## [v0.106.7] - 2025-11-19
<a name="v0.106.6"></a>
## [v0.106.6] - 2025-11-19
<a name="v0.106.5"></a>
## [v0.106.5] - 2025-11-19
<a name="v0.106.4"></a>
## [v0.106.4] - 2025-11-18
<a name="v0.106.3"></a>
## [v0.106.3] - 2025-11-06
### Bug Fixes
- update release workflow to use updated secrets
- **workflows:** add AWS S3 permission check before release to fail fast on credential issues, point to new V2 creds ([#1757](https://github.com/newrelic/newrelic-cli/issues/1757))

<a name="v0.106.2"></a>
## [v0.106.2] - 2025-11-03
<a name="v0.106.1"></a>
## [v0.106.1] - 2025-10-30
<a name="v0.106.0"></a>
## [v0.106.0] - 2025-10-24
### Features
- **nrqldroprules:** adds new migration commands to simplify migration of Drop Rules to Pipeline Cloud Rules in local envs ([#1753](https://github.com/newrelic/newrelic-cli/issues/1753))

<a name="v0.105.2"></a>
## [v0.105.2] - 2025-10-24
<a name="v0.105.1"></a>
## [v0.105.1] - 2025-10-23
<a name="v0.105.0"></a>
## [v0.105.0] - 2025-10-17
### Features
- **nrqldroprules:** adds new tf-importgen-ci command to simplify migration of Drop Rules to Pipeline Cloud Rules in CI ([#1751](https://github.com/newrelic/newrelic-cli/issues/1751))

<a name="v0.104.6"></a>
## [v0.104.6] - 2025-10-14
<a name="v0.104.5"></a>
## [v0.104.5] - 2025-09-30
### Bug Fixes
- add change tracking validations ([#1749](https://github.com/newrelic/newrelic-cli/issues/1749))

<a name="v0.104.4"></a>
## [v0.104.4] - 2025-09-26
<a name="v0.104.3"></a>
## [v0.104.3] - 2025-09-18
<a name="v0.104.2"></a>
## [v0.104.2] - 2025-09-09
<a name="v0.104.1"></a>
## [v0.104.1] - 2025-09-08
### Bug Fixes
- **agent-control:** use proper fleet link ([#1748](https://github.com/newrelic/newrelic-cli/issues/1748))

<a name="v0.104.0"></a>
## [v0.104.0] - 2025-09-02
### Features
- **change-event:** adds support for the change tracking api ([#1729](https://github.com/newrelic/newrelic-cli/issues/1729))

<a name="v0.103.3"></a>
## [v0.103.3] - 2025-08-21
### Bug Fixes
- **checksum:** Update copied checksum file name ([#1744](https://github.com/newrelic/newrelic-cli/issues/1744))

<a name="v0.103.2"></a>
## [v0.103.2] - 2025-08-07
<a name="v0.103.1"></a>
## [v0.103.1] - 2025-08-05
### Bug Fixes
- Skip lsass.exe process from being processed ([#1741](https://github.com/newrelic/newrelic-cli/issues/1741))

<a name="v0.103.0"></a>
## [v0.103.0] - 2025-08-04
### Features
- **checksum:** Update checksum signing config ([#1743](https://github.com/newrelic/newrelic-cli/issues/1743))

<a name="v0.102.0"></a>
## [v0.102.0] - 2025-08-04
### Features
- **checksum:** Add validations for checksum file upload ([#1742](https://github.com/newrelic/newrelic-cli/issues/1742))

<a name="v0.101.0"></a>
## [v0.101.0] - 2025-08-04
### Features
- **checksum:** Add multiple checksum files for customer convenience([#1740](https://github.com/newrelic/newrelic-cli/issues/1740))

<a name="v0.100.6"></a>
## [v0.100.6] - 2025-07-31
### Bug Fixes
- updated populating infra-agent logs based on core install skip condition ([#1738](https://github.com/newrelic/newrelic-cli/issues/1738))

<a name="v0.100.5"></a>
## [v0.100.5] - 2025-07-23
<a name="v0.100.4"></a>
## [v0.100.4] - 2025-07-18
<a name="v0.100.3"></a>
## [v0.100.3] - 2025-07-17
<a name="v0.100.2"></a>
## [v0.100.2] - 2025-07-17
### Bug Fixes
- **checksum:** Remove the Manuel install.ps1 upload ([#1736](https://github.com/newrelic/newrelic-cli/issues/1736))

<a name="v0.100.1"></a>
## [v0.100.1] - 2025-07-17
### Bug Fixes
- **checksum:** Add checksum generation in main checksum file ([#1734](https://github.com/newrelic/newrelic-cli/issues/1734))

<a name="v0.100.0"></a>
## [v0.100.0] - 2025-07-17
### Features
- **fedora-support:** add fedora support in platform and platformFamily ([#1732](https://github.com/newrelic/newrelic-cli/issues/1732))

<a name="v0.99.8"></a>
## [v0.99.8] - 2025-07-16
### Bug Fixes
- **checksum:** Add install.sh and install.ps1 for checksum generation ([#1731](https://github.com/newrelic/newrelic-cli/issues/1731))

<a name="v0.99.7"></a>
## [v0.99.7] - 2025-07-14
<a name="v0.99.6"></a>
## [v0.99.6] - 2025-07-09
<a name="v0.99.5"></a>
## [v0.99.5] - 2025-07-09
<a name="v0.99.4"></a>
## [v0.99.4] - 2025-07-01
### Bug Fixes
- Add CLI docs support for specific infra agent CLI installs ([#1726](https://github.com/newrelic/newrelic-cli/issues/1726))
- **deps:** update golang version in lieu of recent vulnerabilities detected ([#1728](https://github.com/newrelic/newrelic-cli/issues/1728))

<a name="v0.99.3"></a>
## [v0.99.3] - 2025-06-26
### Bug Fixes
- **deps:** update dependencies in response to a few vulns reported ([#1725](https://github.com/newrelic/newrelic-cli/issues/1725))

<a name="v0.99.2"></a>
## [v0.99.2] - 2025-06-26
<a name="v0.99.1"></a>
## [v0.99.1] - 2025-06-26
<a name="v0.99.0"></a>
## [v0.99.0] - 2025-06-18
### Features
- Add support for using agent rel versions in CLI install cmds ([#1721](https://github.com/newrelic/newrelic-cli/issues/1721))

<a name="v0.98.4"></a>
## [v0.98.4] - 2025-06-09
<a name="v0.98.3"></a>
## [v0.98.3] - 2025-05-27
### Bug Fixes
- Add InstallEventsReporter only if API key is set ([#1720](https://github.com/newrelic/newrelic-cli/issues/1720))

<a name="v0.98.2"></a>
## [v0.98.2] - 2025-05-14
<a name="v0.98.1"></a>
## [v0.98.1] - 2025-05-13
### Bug Fixes
- **otel:** remove dangling references to otel recipe ([#1714](https://github.com/newrelic/newrelic-cli/issues/1714))

<a name="v0.98.0"></a>
## [v0.98.0] - 2025-04-29
### Bug Fixes
- **build:** adds updated GPG Key ID ([#1709](https://github.com/newrelic/newrelic-cli/issues/1709))

### Features
- **nerdgraph:** Add support to output results for mutations in CLI ([#1670](https://github.com/newrelic/newrelic-cli/issues/1670))

<a name="v0.97.18"></a>
## [v0.97.18] - 2025-04-23
<a name="v0.97.17"></a>
## [v0.97.17] - 2025-04-23
<a name="v0.97.16"></a>
## [v0.97.16] - 2025-04-22
### Bug Fixes
- Updated awscli command in rel ymls ([#1708](https://github.com/newrelic/newrelic-cli/issues/1708))

<a name="v0.97.15"></a>
## [v0.97.15] - 2025-04-21
<a name="v0.97.14"></a>
## [v0.97.14] - 2025-04-21
### Bug Fixes
- Updated the ubuntu version in rel ymls ([#1707](https://github.com/newrelic/newrelic-cli/issues/1707))

<a name="v0.97.13"></a>
## [v0.97.13] - 2025-04-14
<a name="v0.97.12"></a>
## [v0.97.12] - 2025-04-10
<a name="v0.97.11"></a>
## [v0.97.11] - 2025-04-07
### Bug Fixes
- **script:** Fixed error with Infra Guided Install on windows hosts ([#1704](https://github.com/newrelic/newrelic-cli/issues/1704))

<a name="v0.97.10"></a>
## [v0.97.10] - 2025-04-02
### Bug Fixes
- **agent-control:** Agent control short url fix ([#1702](https://github.com/newrelic/newrelic-cli/issues/1702))
- **deps:** bump golang.org/x/net from 0.33.0 to 0.36.0 ([#1696](https://github.com/newrelic/newrelic-cli/issues/1696))
- **script:** Escape square brackets in registry key paths ([#1691](https://github.com/newrelic/newrelic-cli/issues/1691))

<a name="v0.97.9"></a>
## [v0.97.9] - 2025-03-05
### Bug Fixes
- **dependabot-alerts:** Updated module github.com/golang-jwt/jwt/v4 to v4.5.1 ([#1690](https://github.com/newrelic/newrelic-cli/issues/1690))

<a name="v0.97.8"></a>
## [v0.97.8] - 2025-03-03
### Bug Fixes
- Fixed newrelic.exe signature missing issue ([#1686](https://github.com/newrelic/newrelic-cli/issues/1686))

<a name="v0.97.7"></a>
## [v0.97.7] - 2025-02-12
<a name="v0.97.6"></a>
## [v0.97.6] - 2025-02-11
<a name="v0.97.5"></a>
## [v0.97.5] - 2025-02-04
### Bug Fixes
- Bumped windows download artifact version to v4 ([#1684](https://github.com/newrelic/newrelic-cli/issues/1684))

<a name="v0.97.4"></a>
## [v0.97.4] - 2025-02-04
### Bug Fixes
- Revert PR [#1677](https://github.com/newrelic/newrelic-cli/issues/1677) causing regression test failure ([#1680](https://github.com/newrelic/newrelic-cli/issues/1680))
- **dependabot:** Updates to dependencies to fix dependabot alerts ([#1677](https://github.com/newrelic/newrelic-cli/issues/1677))
- **release:** Bumped windows upload-artifact to v4 ([#1679](https://github.com/newrelic/newrelic-cli/issues/1679))

<a name="v0.97.3"></a>
## [v0.97.3] - 2025-01-07
### Bug Fixes
- **agent-control:** rename Super Agent to Agent Control in the CLI ([#1674](https://github.com/newrelic/newrelic-cli/issues/1674))

<a name="v0.97.2"></a>
## [v0.97.2] - 2024-12-04
### Bug Fixes
- **dashboard:** Updated the Dashboard JSON to HCL Converter Utility with Latest Fields in the Resource ([#1669](https://github.com/newrelic/newrelic-cli/issues/1669))

<a name="v0.97.1"></a>
## [v0.97.1] - 2024-11-12
<a name="v0.97.0"></a>
## [v0.97.0] - 2024-11-11
### Features
- Add optimized message field to recipe and status events ([#1666](https://github.com/newrelic/newrelic-cli/issues/1666))

<a name="v0.96.3"></a>
## [v0.96.3] - 2024-10-31
<a name="v0.96.2"></a>
## [v0.96.2] - 2024-10-24
<a name="v0.96.1"></a>
## [v0.96.1] - 2024-10-21
<a name="v0.96.0"></a>
## [v0.96.0] - 2024-10-07
### Features
- Arm64 docker image ([#1652](https://github.com/newrelic/newrelic-cli/issues/1652))

<a name="v0.95.0"></a>
## [v0.95.0] - 2024-10-04
### Features
- Agent version command ([#1648](https://github.com/newrelic/newrelic-cli/issues/1648))

<a name="v0.94.3"></a>
## [v0.94.3] - 2024-10-02
### Bug Fixes
- Eu license keys ([#1650](https://github.com/newrelic/newrelic-cli/issues/1650))

<a name="v0.94.2"></a>
## [v0.94.2] - 2024-09-27
### Bug Fixes
- License key fatal error ([#1649](https://github.com/newrelic/newrelic-cli/issues/1649))

<a name="v0.94.1"></a>
## [v0.94.1] - 2024-09-24
<a name="v0.94.0"></a>
## [v0.94.0] - 2024-09-20
### Features
- Fleet management link ([#1647](https://github.com/newrelic/newrelic-cli/issues/1647))

<a name="v0.93.8"></a>
## [v0.93.8] - 2024-09-18
### Bug Fixes
- Uninstall previous cli version windows ([#1645](https://github.com/newrelic/newrelic-cli/issues/1645))

<a name="v0.93.7"></a>
## [v0.93.7] - 2024-09-17
### Bug Fixes
- **proxy-error:** Show warning message for http proxy ([#1643](https://github.com/newrelic/newrelic-cli/issues/1643))

<a name="v0.93.6"></a>
## [v0.93.6] - 2024-09-09
<a name="v0.93.5"></a>
## [v0.93.5] - 2024-09-05
<a name="v0.93.4"></a>
## [v0.93.4] - 2024-09-05
### Documentation Updates
- **proxy-config:** Update proxy configuration documentation ([#1639](https://github.com/newrelic/newrelic-cli/issues/1639))

<a name="v0.93.3"></a>
## [v0.93.3] - 2024-08-21
<a name="v0.93.2"></a>
## [v0.93.2] - 2024-08-20
<a name="v0.93.1"></a>
## [v0.93.1] - 2024-08-12
<a name="v0.93.0"></a>
## [v0.93.0] - 2024-08-07
### Features
- Env var license key ([#1638](https://github.com/newrelic/newrelic-cli/issues/1638))

<a name="v0.92.1"></a>
## [v0.92.1] - 2024-08-05
<a name="v0.92.0"></a>
## [v0.92.0] - 2024-07-31
### Features
- Local validation windows ([#1636](https://github.com/newrelic/newrelic-cli/issues/1636))

<a name="v0.91.1"></a>
## [v0.91.1] - 2024-07-31
<a name="v0.91.0"></a>
## [v0.91.0] - 2024-07-29
### Features
- Use licenseKey if present in configuration ([#1631](https://github.com/newrelic/newrelic-cli/issues/1631))

<a name="v0.90.0"></a>
## [v0.90.0] - 2024-07-23
### Features
- Mongodb local validation ([#1633](https://github.com/newrelic/newrelic-cli/issues/1633))

<a name="v0.89.1"></a>
## [v0.89.1] - 2024-07-16
### Bug Fixes
- Skip detection reporting for infra if super ([#1630](https://github.com/newrelic/newrelic-cli/issues/1630))

<a name="v0.89.0"></a>
## [v0.89.0] - 2024-07-09
### Features
- Add supported platform oracle ([#1626](https://github.com/newrelic/newrelic-cli/issues/1626))

<a name="v0.88.2"></a>
## [v0.88.2] - 2024-06-27
### Bug Fixes
- Added error message to rerun with debug flag ([#1622](https://github.com/newrelic/newrelic-cli/issues/1622))

<a name="v0.88.1"></a>
## [v0.88.1] - 2024-06-25
<a name="v0.88.0"></a>
## [v0.88.0] - 2024-06-21
### Features
- Display unsupported errors for targeted recipes ([#1621](https://github.com/newrelic/newrelic-cli/issues/1621))

<a name="v0.87.1"></a>
## [v0.87.1] - 2024-06-19
<a name="v0.87.0"></a>
## [v0.87.0] - 2024-06-06
### Features
- **super:** Skip core on OHI for host with super agent installed ([#1617](https://github.com/newrelic/newrelic-cli/issues/1617))

<a name="v0.86.2"></a>
## [v0.86.2] - 2024-05-30
<a name="v0.86.1"></a>
## [v0.86.1] - 2024-05-27
### Bug Fixes
- upgrade newrelic-client-go version to 2.36.2 ([#1613](https://github.com/newrelic/newrelic-cli/issues/1613))

<a name="v0.86.0"></a>
## [v0.86.0] - 2024-05-23
### Bug Fixes
- **entity:** Entity guid validation ([#1611](https://github.com/newrelic/newrelic-cli/issues/1611))

### Features
- **super-agent:** revert changes from feat(super-agent) skip core bundle if installed ([#1604](https://github.com/newrelic/newrelic-cli/issues/1604)) ([#1612](https://github.com/newrelic/newrelic-cli/issues/1612))

<a name="v0.85.0"></a>
## [v0.85.0] - 2024-05-23
### Bug Fixes
- **change-tracking:** Entity guid validation ([#1605](https://github.com/newrelic/newrelic-cli/issues/1605))

### Features
- **super-agent:** Skip core bundle if installed ([#1604](https://github.com/newrelic/newrelic-cli/issues/1604))

<a name="v0.84.2"></a>
## [v0.84.2] - 2024-04-30
### Bug Fixes
- **release:** new PFX cert

<a name="v0.84.1"></a>
## [v0.84.1] - 2024-04-30
<a name="v0.84.0"></a>
## [v0.84.0] - 2024-04-30
### Features
- **build:** upgrade newrelic-client-go to 2.33.0 to fix install issues ([#1601](https://github.com/newrelic/newrelic-cli/issues/1601))

<a name="v0.83.0"></a>
## [v0.83.0] - 2024-04-22
### Features
- **build:** upgrade to Go v1.21 :sparkles:

<a name="v0.82.1"></a>
## [v0.82.1] - 2024-04-16
### Bug Fixes
- **install:** add AlmaLinux as valid OS platform type
- **install:** add Rocky as valid OS platform type

<a name="v0.82.0"></a>
## [v0.82.0] - 2024-04-11
### Features
- **entities:** implement case-sensitive search option
- **entities:** allow search with multiple tags
- **entities:** upgrade entity search to support more entity types and options

<a name="v0.81.0"></a>
## [v0.81.0] - 2024-03-28
### Features
- **regression-tests:** adding manually dispatched GHA for EU end-to-end testing

<a name="v0.80.3"></a>
## [v0.80.3] - 2024-03-28
<a name="v0.80.2"></a>
## [v0.80.2] - 2024-03-28
<a name="v0.80.1"></a>
## [v0.80.1] - 2024-03-27
<a name="v0.80.0"></a>
## [v0.80.0] - 2024-03-27
### Features
- **regression-tests:** adding manually dispatched GHA for US end-to-end testing

<a name="v0.79.0"></a>
## [v0.79.0] - 2024-03-26
### Bug Fixes
- **deps:** remove go-gitlint ([#1575](https://github.com/newrelic/newrelic-cli/issues/1575))
- **msi:** pass latest git tag as version
- **release:** Gitignore embedded files ([#1579](https://github.com/newrelic/newrelic-cli/issues/1579))

### Features
- **install:** Do not simultaneously install infra and super agents ([#1577](https://github.com/newrelic/newrelic-cli/issues/1577))
- **install:** Detect super-agent is already running on host ([#1572](https://github.com/newrelic/newrelic-cli/issues/1572))

<a name="v0.78.17"></a>
## [v0.78.17] - 2024-03-07
<a name="v0.78.16"></a>
## [v0.78.16] - 2024-03-01
### Bug Fixes
- Update newrelic-client-go v2.26.1 ([#1565](https://github.com/newrelic/newrelic-cli/issues/1565))

<a name="v0.78.15"></a>
## [v0.78.15] - 2024-02-29
<a name="v0.78.14"></a>
## [v0.78.14] - 2024-02-29
<a name="v0.78.13"></a>
## [v0.78.13] - 2024-02-27
<a name="v0.78.12"></a>
## [v0.78.12] - 2024-02-27
<a name="v0.78.11"></a>
## [v0.78.11] - 2024-02-27
<a name="v0.78.10"></a>
## [v0.78.10] - 2024-02-27
<a name="v0.78.9"></a>
## [v0.78.9] - 2024-02-26
<a name="v0.78.8"></a>
## [v0.78.8] - 2024-02-15
<a name="v0.78.7"></a>
## [v0.78.7] - 2024-02-12
<a name="v0.78.6"></a>
## [v0.78.6] - 2024-02-08
<a name="v0.78.5"></a>
## [v0.78.5] - 2024-01-31
### Bug Fixes
- Prevent panic in 'synthetics run' when client not initialized

<a name="v0.78.4"></a>
## [v0.78.4] - 2024-01-25
<a name="v0.78.3"></a>
## [v0.78.3] - 2024-01-04
<a name="v0.78.2"></a>
## [v0.78.2] - 2024-01-03
<a name="v0.78.1"></a>
## [v0.78.1] - 2023-12-21
<a name="v0.78.0"></a>
## [v0.78.0] - 2023-12-19
### Features
- **synth:** Update default isBlocking behavior ([#1538](https://github.com/newrelic/newrelic-cli/issues/1538))

<a name="v0.77.0"></a>
## [v0.77.0] - 2023-12-11
### Features
- **install:** add super-agent as infra-agent substitute dependency ([#1536](https://github.com/newrelic/newrelic-cli/issues/1536))

<a name="v0.76.4"></a>
## [v0.76.4] - 2023-12-07
### Bug Fixes
- **install:** Add complete install status for user-canceled execution ([#1537](https://github.com/newrelic/newrelic-cli/issues/1537))

<a name="v0.76.3"></a>
## [v0.76.3] - 2023-11-15
<a name="v0.76.2"></a>
## [v0.76.2] - 2023-11-14
<a name="v0.76.1"></a>
## [v0.76.1] - 2023-11-13
<a name="v0.76.0"></a>
## [v0.76.0] - 2023-11-08
### Features
- **entities:** Support custom attributes JSON (2) ([#1531](https://github.com/newrelic/newrelic-cli/issues/1531))

<a name="v0.75.2"></a>
## [v0.75.2] - 2023-11-07
<a name="v0.75.1"></a>
## [v0.75.1] - 2023-10-31
<a name="v0.75.0"></a>
## [v0.75.0] - 2023-10-30
### Bug Fixes
- Revert "feat(entities): Support custom attributes JSON ([#1526](https://github.com/newrelic/newrelic-cli/issues/1526))" ([#1529](https://github.com/newrelic/newrelic-cli/issues/1529))

### Features
- Add super-agent logging support ([#1528](https://github.com/newrelic/newrelic-cli/issues/1528))

<a name="v0.74.0"></a>
## [v0.74.0] - 2023-10-30
### Features
- Add attributes parameter to juint reporter command ([#1525](https://github.com/newrelic/newrelic-cli/issues/1525))
- **entities:** Support custom attributes JSON ([#1526](https://github.com/newrelic/newrelic-cli/issues/1526))

<a name="v0.73.6"></a>
## [v0.73.6] - 2023-10-26
<a name="v0.73.5"></a>
## [v0.73.5] - 2023-10-12
### Bug Fixes
- **install:** remove duplicate tracking event and simplify error message ([#1521](https://github.com/newrelic/newrelic-cli/issues/1521))

<a name="v0.73.4"></a>
## [v0.73.4] - 2023-10-06
### Bug Fixes
- Validation nrql backup functionality ([#1519](https://github.com/newrelic/newrelic-cli/issues/1519))

<a name="v0.73.3"></a>
## [v0.73.3] - 2023-10-05
<a name="v0.73.2"></a>
## [v0.73.2] - 2023-10-04
<a name="v0.73.1"></a>
## [v0.73.1] - 2023-10-04
<a name="v0.73.0"></a>
## [v0.73.0] - 2023-10-03
### Features
- **install:** local validation for OHI installations ([#1516](https://github.com/newrelic/newrelic-cli/issues/1516))

<a name="v0.72.3"></a>
## [v0.72.3] - 2023-10-02
<a name="v0.72.2"></a>
## [v0.72.2] - 2023-09-29
<a name="v0.72.1"></a>
## [v0.72.1] - 2023-09-28
<a name="v0.72.0"></a>
## [v0.72.0] - 2023-09-27
### Features
- **install:** validate user API key format ([#1510](https://github.com/newrelic/newrelic-cli/issues/1510))

<a name="v0.71.0"></a>
## [v0.71.0] - 2023-08-30
### Features
- **synthetics:** addition of a command to run automated tests on monitors ([#1508](https://github.com/newrelic/newrelic-cli/issues/1508))

<a name="v0.70.0"></a>
## [v0.70.0] - 2023-08-21
### Features
- Add support for DiscoveryMode Schema Update ([#1502](https://github.com/newrelic/newrelic-cli/issues/1502))

<a name="v0.69.0"></a>
## [v0.69.0] - 2023-08-03
### Features
- custom attributes via stringslicevar ([#1496](https://github.com/newrelic/newrelic-cli/issues/1496))
- entity deployment customattributes ([#1492](https://github.com/newrelic/newrelic-cli/issues/1492))

<a name="v0.68.25"></a>
## [v0.68.25] - 2023-07-31
<a name="v0.68.24"></a>
## [v0.68.24] - 2023-07-24
<a name="v0.68.23"></a>
## [v0.68.23] - 2023-07-11
<a name="v0.68.22"></a>
## [v0.68.22] - 2023-07-11
<a name="v0.68.21"></a>
## [v0.68.21] - 2023-07-11
<a name="v0.68.20"></a>
## [v0.68.20] - 2023-07-11
### Bug Fixes
- **nrql:** addition of a command to retrieve nrql droprules ([#1476](https://github.com/newrelic/newrelic-cli/issues/1476))

<a name="v0.68.19"></a>
## [v0.68.19] - 2023-07-10
<a name="v0.68.18"></a>
## [v0.68.18] - 2023-06-22
<a name="v0.68.17"></a>
## [v0.68.17] - 2023-06-21
<a name="v0.68.16"></a>
## [v0.68.16] - 2023-06-20
<a name="v0.68.15"></a>
## [v0.68.15] - 2023-06-09
<a name="v0.68.14"></a>
## [v0.68.14] - 2023-06-01
### Bug Fixes
- OTEL should not be recommended for target install ([#1474](https://github.com/newrelic/newrelic-cli/issues/1474))

<a name="v0.68.13"></a>
## [v0.68.13] - 2023-05-31
<a name="v0.68.12"></a>
## [v0.68.12] - 2023-05-30
<a name="v0.68.11"></a>
## [v0.68.11] - 2023-05-30
### Bug Fixes
- **install:** Segment complete report and nil error when segment file missing ([#1472](https://github.com/newrelic/newrelic-cli/issues/1472))
- **install:** Incorrect final recipe status if cancel during target install ([#1471](https://github.com/newrelic/newrelic-cli/issues/1471))

<a name="v0.68.10"></a>
## [v0.68.10] - 2023-05-24
<a name="v0.68.9"></a>
## [v0.68.9] - 2023-05-24
<a name="v0.68.8"></a>
## [v0.68.8] - 2023-05-24
### Bug Fixes
- **install:** swap segment client to use http api ([#1467](https://github.com/newrelic/newrelic-cli/issues/1467))

<a name="v0.68.7"></a>
## [v0.68.7] - 2023-05-18
<a name="v0.68.6"></a>
## [v0.68.6] - 2023-05-18
<a name="v0.68.5"></a>
## [v0.68.5] - 2023-05-18
<a name="v0.68.4"></a>
## [v0.68.4] - 2023-05-09
<a name="v0.68.3"></a>
## [v0.68.3] - 2023-05-09
### Bug Fixes
- **install:** segment flushing issue ([#1463](https://github.com/newrelic/newrelic-cli/issues/1463))

<a name="v0.68.2"></a>
## [v0.68.2] - 2023-05-08
<a name="v0.68.1"></a>
## [v0.68.1] - 2023-05-08
<a name="v0.68.0"></a>
## [v0.68.0] - 2023-05-08
### Features
- **install:** add event tracking with segment ([#1458](https://github.com/newrelic/newrelic-cli/issues/1458))

<a name="v0.67.27"></a>
## [v0.67.27] - 2023-05-03
<a name="v0.67.26"></a>
## [v0.67.26] - 2023-05-03
<a name="v0.67.25"></a>
## [v0.67.25] - 2023-05-03
<a name="v0.67.24"></a>
## [v0.67.24] - 2023-05-03
<a name="v0.67.23"></a>
## [v0.67.23] - 2023-05-03
<a name="v0.67.22"></a>
## [v0.67.22] - 2023-05-01
<a name="v0.67.21"></a>
## [v0.67.21] - 2023-04-27
<a name="v0.67.20"></a>
## [v0.67.20] - 2023-04-27
<a name="v0.67.19"></a>
## [v0.67.19] - 2023-04-27
<a name="v0.67.18"></a>
## [v0.67.18] - 2023-04-26
<a name="v0.67.17"></a>
## [v0.67.17] - 2023-04-26
<a name="v0.67.16"></a>
## [v0.67.16] - 2023-04-26
<a name="v0.67.15"></a>
## [v0.67.15] - 2023-04-26
<a name="v0.67.14"></a>
## [v0.67.14] - 2023-04-26
<a name="v0.67.13"></a>
## [v0.67.13] - 2023-04-26
<a name="v0.67.12"></a>
## [v0.67.12] - 2023-04-26
<a name="v0.67.11"></a>
## [v0.67.11] - 2023-04-26
<a name="v0.67.10"></a>
## [v0.67.10] - 2023-04-26
<a name="v0.67.9"></a>
## [v0.67.9] - 2023-04-25
<a name="v0.67.8"></a>
## [v0.67.8] - 2023-04-25
<a name="v0.67.7"></a>
## [v0.67.7] - 2023-04-25
<a name="v0.67.6"></a>
## [v0.67.6] - 2023-04-25
<a name="v0.67.5"></a>
## [v0.67.5] - 2023-04-24
### Bug Fixes
- **apm:** code correction to refactor error handling in apm 'search' ([#1452](https://github.com/newrelic/newrelic-cli/issues/1452))
- **dashboard:** addition of 'zero' to the dashboard HCL parser utility ([#1450](https://github.com/newrelic/newrelic-cli/issues/1450))

<a name="v0.67.4"></a>
## [v0.67.4] - 2023-04-18
<a name="v0.67.3"></a>
## [v0.67.3] - 2023-04-18
<a name="v0.67.2"></a>
## [v0.67.2] - 2023-04-18
<a name="v0.67.1"></a>
## [v0.67.1] - 2023-04-17
<a name="v0.67.0"></a>
## [v0.67.0] - 2023-04-13
### Bug Fixes
- Close metadata file and prevent file lock during recipe write ([#1445](https://github.com/newrelic/newrelic-cli/issues/1445))
- **dashboard:** addition to the utility to parse variables from the dashboard JSON ([#1444](https://github.com/newrelic/newrelic-cli/issues/1444))

### Features
- **install:** Pluralize installId url param ([#1443](https://github.com/newrelic/newrelic-cli/issues/1443))

<a name="v0.66.2"></a>
## [v0.66.2] - 2023-04-11
<a name="v0.66.1"></a>
## [v0.66.1] - 2023-04-11
<a name="v0.66.0"></a>
## [v0.66.0] - 2023-04-10
### Features
- **install:** Validate recipes with infrastructure agent key

<a name="v0.65.7"></a>
## [v0.65.7] - 2023-04-03
<a name="v0.65.6"></a>
## [v0.65.6] - 2023-04-03
<a name="v0.65.5"></a>
## [v0.65.5] - 2023-03-30
<a name="v0.65.4"></a>
## [v0.65.4] - 2023-03-27
<a name="v0.65.3"></a>
## [v0.65.3] - 2023-03-25
### Bug Fixes
- **install:** kick release

<a name="v0.65.2"></a>
## [v0.65.2] - 2023-03-23
<a name="v0.65.1"></a>
## [v0.65.1] - 2023-03-21
<a name="v0.65.0"></a>
## [v0.65.0] - 2023-03-20
### Features
- **NR-94773:** Add `installId` to platform links ([#1436](https://github.com/newrelic/newrelic-cli/issues/1436))

<a name="v0.64.3"></a>
## [v0.64.3] - 2023-03-16
<a name="v0.64.2"></a>
## [v0.64.2] - 2023-03-08
<a name="v0.64.1"></a>
## [v0.64.1] - 2023-03-07
### Bug Fixes
- Downgrade release runner to Ubuntu focal ([#1435](https://github.com/newrelic/newrelic-cli/issues/1435))
- Replace deprecated ubuntu version in release ([#1434](https://github.com/newrelic/newrelic-cli/issues/1434))

<a name="v0.64.0"></a>
## [v0.64.0] - 2023-02-27
### Features
- **proxy:** Improve proxy support for install scripts ([#1432](https://github.com/newrelic/newrelic-cli/issues/1432))
- **tags:** propagate cli tags to recipes via NEW_RELIC_CLI_TAGS

<a name="v0.63.0"></a>
## [v0.63.0] - 2023-02-23
### Bug Fixes
- **diagnostics:** Clear 403 error msg

### Features
- **events:** post events via file

<a name="v0.62.7"></a>
## [v0.62.7] - 2023-02-14
<a name="v0.62.6"></a>
## [v0.62.6] - 2023-02-13
<a name="v0.62.5"></a>
## [v0.62.5] - 2023-02-13
<a name="v0.62.4"></a>
## [v0.62.4] - 2023-02-09
<a name="v0.62.3"></a>
## [v0.62.3] - 2023-02-09
### Bug Fixes
- **scripts:** install dir check

<a name="v0.62.2"></a>
## [v0.62.2] - 2023-01-30
<a name="v0.62.1"></a>
## [v0.62.1] - 2023-01-30
<a name="v0.62.0"></a>
## [v0.62.0] - 2023-01-26
### Features
- **install:** wire deployedBy attribute when installing ([#1417](https://github.com/newrelic/newrelic-cli/issues/1417))

<a name="v0.61.4"></a>
## [v0.61.4] - 2023-01-23
### Documentation Updates
- add install tag flag documentation

<a name="v0.61.3"></a>
## [v0.61.3] - 2023-01-18
<a name="v0.61.2"></a>
## [v0.61.2] - 2023-01-05
<a name="v0.61.1"></a>
## [v0.61.1] - 2022-12-12
<a name="v0.61.0"></a>
## [v0.61.0] - 2022-12-12
### Features
- **metadata:** allow multiple metadata writes within a single recipe

<a name="v0.60.6"></a>
## [v0.60.6] - 2022-12-08
<a name="v0.60.5"></a>
## [v0.60.5] - 2022-12-07
<a name="v0.60.4"></a>
## [v0.60.4] - 2022-12-06
<a name="v0.60.3"></a>
## [v0.60.3] - 2022-11-30
<a name="v0.60.2"></a>
## [v0.60.2] - 2022-11-15
<a name="v0.60.1"></a>
## [v0.60.1] - 2022-11-15
<a name="v0.60.0"></a>
## [v0.60.0] - 2022-11-15
### Features
- add entity deployment command

<a name="v0.59.1"></a>
## [v0.59.1] - 2022-11-11
<a name="v0.59.0"></a>
## [v0.59.0] - 2022-11-10
### Features
- **install:** Built-int tags should prepend so can be overridden ([#1391](https://github.com/newrelic/newrelic-cli/issues/1391))

<a name="v0.58.0"></a>
## [v0.58.0] - 2022-11-07
### Features
- **install:** Allow --tag to be passed in via install command ([#1389](https://github.com/newrelic/newrelic-cli/issues/1389))
- **log-metadata:** adding SendLogsOptIn recipe metadata for querying VirtuosoInstallRecipe

<a name="v0.57.2"></a>
## [v0.57.2] - 2022-11-03
<a name="v0.57.1"></a>
## [v0.57.1] - 2022-11-03
<a name="v0.57.0"></a>
## [v0.57.0] - 2022-11-02
### Features
- **logs:** removed usage of temp file for log output

<a name="v0.56.1"></a>
## [v0.56.1] - 2022-10-25
<a name="v0.56.0"></a>
## [v0.56.0] - 2022-10-19
### Features
- **cli-logs:** Sending CLI output to LogsApi for infra agent recipe failures

<a name="v0.55.8"></a>
## [v0.55.8] - 2022-10-19
<a name="v0.55.7"></a>
## [v0.55.7] - 2022-10-17
<a name="v0.55.6"></a>
## [v0.55.6] - 2022-10-13
<a name="v0.55.5"></a>
## [v0.55.5] - 2022-10-11
<a name="v0.55.4"></a>
## [v0.55.4] - 2022-10-06
<a name="v0.55.3"></a>
## [v0.55.3] - 2022-10-06
<a name="v0.55.2"></a>
## [v0.55.2] - 2022-09-29
<a name="v0.55.2-abc"></a>
## [v0.55.2-abc] - 2022-10-06
<a name="v0.55.1"></a>
## [v0.55.1] - 2022-09-27
<a name="v0.55.0"></a>
## [v0.55.0] - 2022-09-22
### Features
- **utils:** add yq utility for embedded yaml editing

<a name="v0.54.1"></a>
## [v0.54.1] - 2022-09-14
### Bug Fixes
- **install:** Close output file so recipe can write ([#1361](https://github.com/newrelic/newrelic-cli/issues/1361))

<a name="v0.54.0"></a>
## [v0.54.0] - 2022-09-13
### Features
- **install:** allow the previous patch version to install ([#1358](https://github.com/newrelic/newrelic-cli/issues/1358))

<a name="v0.53.3"></a>
## [v0.53.3] - 2022-09-06
<a name="v0.53.2"></a>
## [v0.53.2] - 2022-08-29
<a name="v0.53.1"></a>
## [v0.53.1] - 2022-08-25
<a name="v0.53.0"></a>
## [v0.53.0] - 2022-08-22
### Features
- **client:** add logger.log-table-widget to widgetTypes

<a name="v0.52.8"></a>
## [v0.52.8] - 2022-08-18
<a name="v0.52.7"></a>
## [v0.52.7] - 2022-08-16
<a name="v0.52.6"></a>
## [v0.52.6] - 2022-08-16
### Bug Fixes
- **default config:** Reuse existing NRClient to assert valid profile

<a name="v0.52.5"></a>
## [v0.52.5] - 2022-07-27
### Bug Fixes
- **agent:** updated example command and spelling mistake ([#1340](https://github.com/newrelic/newrelic-cli/issues/1340))

<a name="v0.52.4"></a>
## [v0.52.4] - 2022-07-26
<a name="v0.52.3"></a>
## [v0.52.3] - 2022-07-21
<a name="v0.52.2"></a>
## [v0.52.2] - 2022-07-13
### Bug Fixes
- **install:** parse recipe output when failing execution too ([#1338](https://github.com/newrelic/newrelic-cli/issues/1338))

<a name="v0.52.1"></a>
## [v0.52.1] - 2022-07-12
### Bug Fixes
- **install:** ensure host has name for installations ([#1334](https://github.com/newrelic/newrelic-cli/issues/1334))

<a name="v0.52.0"></a>
## [v0.52.0] - 2022-07-11
### Bug Fixes
- **env-to-yaml:** fix indentation of passthrough_environment list

### Features
- **install:** wire recipe metadata to event ([#1331](https://github.com/newrelic/newrelic-cli/issues/1331))

<a name="v0.51.4"></a>
## [v0.51.4] - 2022-07-07
<a name="v0.51.3"></a>
## [v0.51.3] - 2022-07-05
<a name="v0.51.2"></a>
## [v0.51.2] - 2022-07-01
<a name="v0.51.1"></a>
## [v0.51.1] - 2022-06-30
### Bug Fixes
- **install:** fix serial install detection for windows ([#1326](https://github.com/newrelic/newrelic-cli/issues/1326))

<a name="v0.51.0"></a>
## [v0.51.0] - 2022-06-30
### Features
- **install:** ensure only 1 newrelic install is running at once

<a name="v0.50.14"></a>
## [v0.50.14] - 2022-06-29
<a name="v0.50.13"></a>
## [v0.50.13] - 2022-06-28
<a name="v0.50.12"></a>
## [v0.50.12] - 2022-06-27
<a name="v0.50.11"></a>
## [v0.50.11] - 2022-06-27
<a name="v0.50.10"></a>
## [v0.50.10] - 2022-06-27
<a name="v0.50.9"></a>
## [v0.50.9] - 2022-06-24
<a name="v0.50.8"></a>
## [v0.50.8] - 2022-06-23
<a name="v0.50.7"></a>
## [v0.50.7] - 2022-06-16
<a name="v0.50.6"></a>
## [v0.50.6] - 2022-06-16
<a name="v0.50.5"></a>
## [v0.50.5] - 2022-06-14
<a name="v0.50.4"></a>
## [v0.50.4] - 2022-06-13
<a name="v0.50.3"></a>
## [v0.50.3] - 2022-06-13
<a name="v0.50.2"></a>
## [v0.50.2] - 2022-06-08
<a name="v0.50.1"></a>
## [v0.50.1] - 2022-06-07
### Bug Fixes
- **install:** Remove changelog writing to bypass sidekick error ([#1314](https://github.com/newrelic/newrelic-cli/issues/1314))

<a name="v0.50.0"></a>
## [v0.50.0] - 2022-06-03
### Features
- **unsupported:** enhance messaging for unsupported systems

<a name="v0.49.13"></a>
## [v0.49.13] - 2022-06-02
<a name="v0.49.12"></a>
## [v0.49.12] - 2022-06-02
<a name="v0.49.11"></a>
## [v0.49.11] - 2022-06-01
### Bug Fixes
- **install:** Recommendation only needed for targeted none installed recipes ([#1308](https://github.com/newrelic/newrelic-cli/issues/1308))

<a name="v0.49.10"></a>
## [v0.49.10] - 2022-06-01
### Bug Fixes
- **install:** pre-install eval panic should return valid result ([#1309](https://github.com/newrelic/newrelic-cli/issues/1309))

<a name="v0.49.9"></a>
## [v0.49.9] - 2022-05-31
<a name="v0.49.8"></a>
## [v0.49.8] - 2022-05-31
<a name="v0.49.7"></a>
## [v0.49.7] - 2022-05-25
<a name="v0.49.6"></a>
## [v0.49.6] - 2022-05-25
### Bug Fixes
- **publish:** temporarily disabled e2e deps to allow cli publish

<a name="v0.49.5"></a>
## [v0.49.5] - 2022-05-25
<a name="v0.49.4"></a>
## [v0.49.4] - 2022-05-24
<a name="v0.49.3"></a>
## [v0.49.3] - 2022-05-23
<a name="v0.49.2"></a>
## [v0.49.2] - 2022-05-23
<a name="v0.49.1"></a>
## [v0.49.1] - 2022-05-23
<a name="v0.49.0"></a>
## [v0.49.0] - 2022-05-19
### Features
- **envars:** Pass NRIA_CUSTOM_ATTRIBUTES and NRIA_PASSTHROUGH_ENVIRONMENT cli args to recipe context
- **envars-to-recipe:**  Parsing/passing envars as yaml to recipe context
- **install:** add detection during targeted install ([#1291](https://github.com/newrelic/newrelic-cli/issues/1291))
- **unsupported:** create better messaging for unsupported recipes

<a name="v0.48.2"></a>
## [v0.48.2] - 2022-05-11
### Bug Fixes
- **release:** fix paths for releasing + publishing windows artifacts

<a name="v0.48.1"></a>
## [v0.48.1] - 2022-05-11
<a name="v0.48.0"></a>
## [v0.48.0] - 2022-05-11
<a name="v0.47.1"></a>
## [v0.47.1] - 2022-05-06
<a name="v0.47.0"></a>
## [v0.47.0] - 2022-05-04
### Features
- **install:** ability to get recipe output data back ([#1287](https://github.com/newrelic/newrelic-cli/issues/1287)) ([#1290](https://github.com/newrelic/newrelic-cli/issues/1290))

<a name="v0.46.4"></a>
## [v0.46.4] - 2022-05-02
### Bug Fixes
- **spelling:** Fix a typo on 'attempted'
- **targeted:** Fix targeted install of core recipe reporting status incorrectly

<a name="v0.46.3"></a>
## [v0.46.3] - 2022-04-27
<a name="v0.46.2"></a>
## [v0.46.2] - 2022-04-25
<a name="v0.46.1"></a>
## [v0.46.1] - 2022-04-25
<a name="v0.46.0"></a>
## [v0.46.0] - 2022-04-25
### Features
- **events:** handle data usage exceeded scenario
- **install:** handle data usage exceeded scenario

<a name="v0.45.2"></a>
## [v0.45.2] - 2022-04-21
### Bug Fixes
- **install:** tls13 not supported on older windows ([#1286](https://github.com/newrelic/newrelic-cli/issues/1286))

<a name="v0.45.1"></a>
## [v0.45.1] - 2022-04-20
<a name="v0.45.0"></a>
## [v0.45.0] - 2022-04-18
### Features
- **install:** add padding to highlighted text for better legibility

<a name="v0.44.10"></a>
## [v0.44.10] - 2022-04-07
<a name="v0.44.9"></a>
## [v0.44.9] - 2022-04-04
### Bug Fixes
- **install:** allow CLI installation on new Macs w/ M1 chip
- **readme:** use GitHub URL for downloading latest release binaries

<a name="v0.44.8"></a>
## [v0.44.8] - 2022-03-30
<a name="v0.44.7"></a>
## [v0.44.7] - 2022-03-29
<a name="v0.44.6"></a>
## [v0.44.6] - 2022-03-28
### Bug Fixes
- **release:** fix path to .pfx file in SignPS1.cmd file

<a name="v0.44.5"></a>
## [v0.44.5] - 2022-03-28
### Bug Fixes
- **release:** fix issue locating windows install.ps1 script

<a name="v0.44.4"></a>
## [v0.44.4] - 2022-03-28
### Bug Fixes
- **release:** digitally sign install.ps1 script to fix windows installations

<a name="v0.44.3"></a>
## [v0.44.3] - 2022-03-28
### Bug Fixes
- failed unmarshaling rawConfiguration for dataFormatters

<a name="v0.44.2"></a>
## [v0.44.2] - 2022-03-17
<a name="v0.44.1"></a>
## [v0.44.1] - 2022-03-17
<a name="v0.44.0"></a>
## [v0.44.0] - 2022-03-16
### Bug Fixes
- **install:** fix dependency on not available ([#1264](https://github.com/newrelic/newrelic-cli/issues/1264))

<a name="v0.43.5"></a>
## [v0.43.5] - 2022-03-15
### Bug Fixes
- **install:** fix release publish because of ubuntu latest focal having issue

<a name="v0.43.4"></a>
## [v0.43.4] - 2022-03-15
<a name="v0.43.3"></a>
## [v0.43.3] - 2022-03-10
### Bug Fixes
- **bundler:** do not bundle recipe if dependencies are not installable ([#1248](https://github.com/newrelic/newrelic-cli/issues/1248))
- **install:** nil pointer error when executing recipe ([#1249](https://github.com/newrelic/newrelic-cli/issues/1249))

<a name="v0.43.2"></a>
## [v0.43.2] - 2022-03-10
<a name="v0.43.1"></a>
## [v0.43.1] - 2022-03-10
<a name="v0.43.0"></a>
## [v0.43.0] - 2022-03-10
### Bug Fixes
- Avoid error if a label contains numbers

### Features
- **install:** Simplified CLI installation flow

<a name="v0.42.2"></a>
## [v0.42.2] - 2022-03-03
<a name="v0.42.1"></a>
## [v0.42.1] - 2022-03-03
<a name="v0.42.0"></a>
## [v0.42.0] - 2022-03-01
### Features
- **install:** specific go version requirement

<a name="v0.41.31"></a>
## [v0.41.31] - 2022-02-24
<a name="v0.41.30"></a>
## [v0.41.30] - 2022-02-23
<a name="v0.41.29"></a>
## [v0.41.29] - 2022-02-23
<a name="v0.41.28"></a>
## [v0.41.28] - 2022-02-23
<a name="v0.41.27"></a>
## [v0.41.27] - 2022-02-23
<a name="v0.41.26"></a>
## [v0.41.26] - 2022-02-23
<a name="v0.41.25"></a>
## [v0.41.25] - 2022-02-23
<a name="v0.41.24"></a>
## [v0.41.24] - 2022-02-15
<a name="v0.41.23"></a>
## [v0.41.23] - 2022-02-15
<a name="v0.41.22"></a>
## [v0.41.22] - 2022-02-14
<a name="v0.41.21"></a>
## [v0.41.21] - 2022-02-10
<a name="v0.41.20"></a>
## [v0.41.20] - 2022-02-03
<a name="v0.41.19"></a>
## [v0.41.19] - 2022-02-02
<a name="v0.41.18"></a>
## [v0.41.18] - 2022-02-01
<a name="v0.41.17"></a>
## [v0.41.17] - 2022-01-28
<a name="v0.41.16"></a>
## [v0.41.16] - 2022-01-27
<a name="v0.41.15"></a>
## [v0.41.15] - 2022-01-27
<a name="v0.41.14"></a>
## [v0.41.14] - 2022-01-20
<a name="v0.41.13"></a>
## [v0.41.13] - 2022-01-14
<a name="v0.41.12"></a>
## [v0.41.12] - 2022-01-13
<a name="v0.41.11"></a>
## [v0.41.11] - 2022-01-12
<a name="v0.41.10"></a>
## [v0.41.10] - 2022-01-11
<a name="v0.41.9"></a>
## [v0.41.9] - 2022-01-11
<a name="v0.41.8"></a>
## [v0.41.8] - 2022-01-10
<a name="v0.41.7"></a>
## [v0.41.7] - 2022-01-07
<a name="v0.41.6"></a>
## [v0.41.6] - 2022-01-06
<a name="v0.41.5"></a>
## [v0.41.5] - 2022-01-05
<a name="v0.41.4"></a>
## [v0.41.4] - 2022-01-04
<a name="v0.41.3"></a>
## [v0.41.3] - 2022-01-04
<a name="v0.41.2"></a>
## [v0.41.2] - 2022-01-03
<a name="v0.41.1"></a>
## [v0.41.1] - 2021-12-20
<a name="v0.41.0"></a>
## [v0.41.0] - 2021-12-16
### Bug Fixes
- Grammar/spelling fix

### Features
- **install:** Check for admin
- **install:** Require powershell to be run as admin

<a name="v0.40.4"></a>
## [v0.40.4] - 2021-12-14
<a name="v0.40.3"></a>
## [v0.40.3] - 2021-12-13
<a name="v0.40.2"></a>
## [v0.40.2] - 2021-12-09
<a name="v0.40.1"></a>
## [v0.40.1] - 2021-12-07
<a name="v0.40.0"></a>
## [v0.40.0] - 2021-12-04
### Bug Fixes
- **install:** reverting sh package because of windows 2016 powershell not found

### Features
- **nerdgraph query:** added support for file inputs

<a name="v0.39.2"></a>
## [v0.39.2] - 2021-12-01
<a name="v0.39.1"></a>
## [v0.39.1] - 2021-11-30
<a name="v0.39.0"></a>
## [v0.39.0] - 2021-11-30
### Features
- format
- add referrer param

<a name="v0.38.0"></a>
## [v0.38.0] - 2021-11-20
### Features
- update tests
- add new line
- updated entity guid
- update entity guid to refer to infra entity
- added logging launcher params
- added logging launcher params
- add logging link url
- fix tests
- added util for decoding account id
- add logging url

<a name="v0.37.19"></a>
## [v0.37.19] - 2021-11-16
<a name="v0.37.18"></a>
## [v0.37.18] - 2021-11-16
### Bug Fixes
- **install:** fix lint
- **install:** remove library version 'v' prefix

<a name="v0.37.17"></a>
## [v0.37.17] - 2021-11-15
### Bug Fixes
- **install:** set targeted install to true on status when recipe(s) provided in command

<a name="v0.37.16"></a>
## [v0.37.16] - 2021-11-15
### Bug Fixes
- **release:** include release notes per .goreleaser.yml config change from v0.180.0+

<a name="v0.37.15"></a>
## [v0.37.15] - 2021-11-15
### Bug Fixes
- **release:** need to use 'goreleaser release' command to add release notes

<a name="v0.37.14"></a>
## [v0.37.14] - 2021-11-15
### Bug Fixes
- **release:** add release notes back to GitHub release description

<a name="v0.37.13"></a>
## [v0.37.13] - 2021-11-12
<a name="v0.37.12"></a>
## [v0.37.12] - 2021-11-12
### Bug Fixes
- **release:** stupid typo

<a name="v0.37.11"></a>
## [v0.37.11] - 2021-11-12
<a name="v0.37.10"></a>
## [v0.37.10] - 2021-11-11
### Bug Fixes
- **install:** prevent duplicate DETECTED events when installation canceled

<a name="v0.37.9"></a>
## [v0.37.9] - 2021-11-10
<a name="v0.37.8"></a>
## [v0.37.8] - 2021-11-10
<a name="v0.37.7"></a>
## [v0.37.7] - 2021-11-09
### Bug Fixes
- **install:** kick release

<a name="v0.37.6"></a>
## [v0.37.6] - 2021-11-09
### Bug Fixes
- **release:** specify ref for checkout step in push job

<a name="v0.37.5"></a>
## [v0.37.5] - 2021-11-08
### Bug Fixes
- **release:** output latest tag version before publish

<a name="v0.37.4"></a>
## [v0.37.4] - 2021-11-08
### Bug Fixes
- **release:** output latest tag version before publish
- **release:** output latest tag version before publish

<a name="v0.37.3"></a>
## [v0.37.3] - 2021-11-08
### Bug Fixes
- **install:** move get latest tag

<a name="v0.37.2"></a>
## [v0.37.2] - 2021-11-08
### Bug Fixes
- **install:** fix publishing of a release by using actions-ecosystem to fetch latest tag

<a name="v0.37.1"></a>
## [v0.37.1] - 2021-11-08
### Bug Fixes
- **release:** test release

<a name="v0.37.0"></a>
## [v0.37.0] - 2021-11-08
### Bug Fixes
- **release:** use RELEASE_TOKEN to fetch assets and publish

### Features
- **install:** revert to use regex only when parenthesis is present on first char
- **install:** wire platformVersion evaluation to regex only
- **install:** allow recipe target to define a regular expression for matching

<a name="v0.36.30"></a>
## [v0.36.30] - 2021-11-08
### Bug Fixes
- **install:** add gpg key for e2e
- **nerdgraph:** enable Docs and RequestContext fields in QueryResponse ([#1167](https://github.com/newrelic/newrelic-cli/issues/1167))
- **release:** use go install command to avoid affecting go.mod file during release

<a name="v0.36.29"></a>
## [v0.36.29] - 2021-11-03
<a name="v0.36.28"></a>
## [v0.36.28] - 2021-11-01
<a name="v0.36.27"></a>
## [v0.36.27] - 2021-10-27
<a name="v0.36.26"></a>
## [v0.36.26] - 2021-10-26
<a name="v0.36.25"></a>
## [v0.36.25] - 2021-10-26
<a name="v0.36.24"></a>
## [v0.36.24] - 2021-10-25
<a name="v0.36.23"></a>
## [v0.36.23] - 2021-10-22
<a name="v0.36.22"></a>
## [v0.36.22] - 2021-10-21
<a name="v0.36.21"></a>
## [v0.36.21] - 2021-10-21
### Bug Fixes
- **install:** mod tidy

### Features
- synthetics api - fixed documentation
- synthetics api - fixed documentation
- synthetics api - update branch with main
- synthetics api

<a name="v0.36.20"></a>
## [v0.36.20] - 2021-10-21
<a name="v0.36.19"></a>
## [v0.36.19] - 2021-10-19
<a name="v0.36.18"></a>
## [v0.36.18] - 2021-10-19
### Bug Fixes
- **install:** DETECTED event must happen before AVAILABLE event
- **install:** remove detected status recipes from installation summary

<a name="v0.36.17"></a>
## [v0.36.17] - 2021-10-18
### Features
- detected status for targeted install

<a name="v0.36.16"></a>
## [v0.36.16] - 2021-10-12
<a name="v0.36.15"></a>
## [v0.36.15] - 2021-10-11
<a name="v0.36.14"></a>
## [v0.36.14] - 2021-10-08
<a name="v0.36.13"></a>
## [v0.36.13] - 2021-10-08
<a name="v0.36.12"></a>
## [v0.36.12] - 2021-10-07
<a name="v0.36.11"></a>
## [v0.36.11] - 2021-10-07
<a name="v0.36.10"></a>
## [v0.36.10] - 2021-10-07
### Features
- **install:** send DETECTED status when New Relic compatibility is detected

<a name="v0.36.9"></a>
## [v0.36.9] - 2021-10-05
<a name="v0.36.8"></a>
## [v0.36.8] - 2021-10-04
<a name="v0.36.7"></a>
## [v0.36.7] - 2021-10-04
### Bug Fixes
- **install:** skip chocolatey publish intermittent error

<a name="v0.36.6"></a>
## [v0.36.6] - 2021-09-29
<a name="v0.36.5"></a>
## [v0.36.5] - 2021-09-28
<a name="v0.36.4"></a>
## [v0.36.4] - 2021-09-27
<a name="v0.36.3"></a>
## [v0.36.3] - 2021-09-27
<a name="v0.36.2"></a>
## [v0.36.2] - 2021-09-24
### Bug Fixes
- **install:** handle canceled validation when nrql completes first

<a name="v0.36.1"></a>
## [v0.36.1] - 2021-09-23
<a name="v0.36.0"></a>
## [v0.36.0] - 2021-09-22
### Features
- **install:** add installation summary for newrelic install command
- **install:** provide redirect URL for fallback installation, add installation summary

<a name="v0.35.2"></a>
## [v0.35.2] - 2021-09-20
<a name="v0.35.1"></a>
## [v0.35.1] - 2021-09-16
### Bug Fixes
- **install:** add defensive code to trim whitespace from version string so version check works again

<a name="v0.35.0"></a>
## [v0.35.0] - 2021-09-15
### Bug Fixes
- **comment:** improved arg message
- **install:** remove redundant recipe validation progress messages
- **integration:** managing paths in windows
- **lint:** removed superflus package name
- **refactor:** fixed test and improve code structure
- **refactor:** removed integration old link
- **refactor:** moved command to be a subcommand of agent

### Features
- **onHost:** added command to help migrate config

<a name="v0.34.39"></a>
## [v0.34.39] - 2021-09-14
### Bug Fixes
- **install:** fix release

<a name="v0.34.38"></a>
## [v0.34.38] - 2021-09-14
### Bug Fixes
- **install:** merge branch main
- **install:** fix release

<a name="v0.34.37"></a>
## [v0.34.37] - 2021-09-14
### Bug Fixes
- remove deprecated goreleaser config

### Features
- post event to install events service
- capture start event

<a name="v0.34.36"></a>
## [v0.34.36] - 2021-09-10
<a name="v0.34.35"></a>
## [v0.34.35] - 2021-09-09
### Bug Fixes
- **install:** wire log writer for sh and posix executor
- **install:** wire stdin, out, err when executing sh and posix script

<a name="v0.34.34"></a>
## [v0.34.34] - 2021-09-09
### Bug Fixes
- **install:** fix loading of a local recipe file on windows

### Features
- **install:** bypass fastly when fetching recipes
- **install:** validate recipes in parallel with all available methods

<a name="v0.34.33"></a>
## [v0.34.33] - 2021-09-07
<a name="v0.34.32"></a>
## [v0.34.32] - 2021-09-02
<a name="v0.34.31"></a>
## [v0.34.31] - 2021-09-02
<a name="v0.34.30"></a>
## [v0.34.30] - 2021-09-02
### Bug Fixes
- do not cache the current version file in s3

<a name="v0.34.29"></a>
## [v0.34.29] - 2021-09-02
### Bug Fixes
- get chocolatey publish pipeline working

<a name="v0.34.28"></a>
## [v0.34.28] - 2021-09-02
### Bug Fixes
- get chocolatey publish pipeline working

<a name="v0.34.27"></a>
## [v0.34.27] - 2021-09-01
<a name="v0.34.26"></a>
## [v0.34.26] - 2021-08-30
<a name="v0.34.25"></a>
## [v0.34.25] - 2021-08-30
### Documentation Updates
- updating inline accountID help text

<a name="v0.34.24"></a>
## [v0.34.24] - 2021-08-30
<a name="v0.34.23"></a>
## [v0.34.23] - 2021-08-27
<a name="v0.34.22"></a>
## [v0.34.22] - 2021-08-27
<a name="v0.34.21"></a>
## [v0.34.21] - 2021-08-27
### Bug Fixes
- **install:** fix version file

<a name="v0.34.20"></a>
## [v0.34.20] - 2021-08-27
### Bug Fixes
- **install:** filter go build publish and fix download asset

<a name="v0.34.19"></a>
## [v0.34.19] - 2021-08-27
### Bug Fixes
- **install:** upload after build

<a name="v0.34.18"></a>
## [v0.34.18] - 2021-08-26
### Bug Fixes
- **install:** gh init fix

<a name="v0.34.17"></a>
## [v0.34.17] - 2021-08-26
### Bug Fixes
- **install:** gh init

<a name="v0.34.16"></a>
## [v0.34.16] - 2021-08-26
### Bug Fixes
- **install:** remove gh init

<a name="v0.34.15"></a>
## [v0.34.15] - 2021-08-26
### Bug Fixes
- **install:** fix gh install

<a name="v0.34.14"></a>
## [v0.34.14] - 2021-08-26
### Bug Fixes
- **install:** download release assets

<a name="v0.34.13"></a>
## [v0.34.13] - 2021-08-26
### Bug Fixes
- **install:** fix artifacts publish

<a name="v0.34.12"></a>
## [v0.34.12] - 2021-08-26
### Features
- **install:** add install script to publish
- **install:** publish to s3

<a name="v0.34.11"></a>
## [v0.34.11] - 2021-08-26
<a name="v0.34.10"></a>
## [v0.34.10] - 2021-08-26
<a name="v0.34.9"></a>
## [v0.34.9] - 2021-08-24
### Bug Fixes
- **build:** use correct ldflags for CLI version during goreleaser build and release

<a name="v0.34.8"></a>
## [v0.34.8] - 2021-08-24
<a name="v0.34.7"></a>
## [v0.34.7] - 2021-08-23
### Features
- **install:** fix windows install

<a name="v0.34.6"></a>
## [v0.34.6] - 2021-08-23
<a name="v0.34.5"></a>
## [v0.34.5] - 2021-08-23
### Bug Fixes
- **install:** remove publish from goreleaser

<a name="v0.34.4"></a>
## [v0.34.4] - 2021-08-23
<a name="v0.34.3"></a>
## [v0.34.3] - 2021-08-23
### Bug Fixes
- **install:** attempt to fix region for goreleaser
- **install:** put back go releaser

<a name="v0.34.2"></a>
## [v0.34.2] - 2021-08-23
### Bug Fixes
- **install:** temp disable publish release

<a name="v0.34.1"></a>
## [v0.34.1] - 2021-08-23
### Bug Fixes
- **install:** fix bucket region

<a name="v0.34.0"></a>
## [v0.34.0] - 2021-08-23
### Features
- publish release artifacts to S3
- **cli:** add internal cli package for cli version

<a name="v0.33.1"></a>
## [v0.33.1] - 2021-08-18
<a name="v0.33.0"></a>
## [v0.33.0] - 2021-08-18
### Features
- add split.io service
- **install:** add split service test commented out
- **install:** allow darwin OS 10.14 and later
- **utils:** add context to retry helper

<a name="v0.32.6"></a>
## [v0.32.6] - 2021-08-06
<a name="v0.32.5"></a>
## [v0.32.5] - 2021-08-05
<a name="v0.32.4"></a>
## [v0.32.4] - 2021-08-05
<a name="v0.32.3"></a>
## [v0.32.3] - 2021-08-03
<a name="v0.32.2"></a>
## [v0.32.2] - 2021-08-02
<a name="v0.32.1"></a>
## [v0.32.1] - 2021-07-30
### Bug Fixes
- **install:** add comment
- **install:** fix nrql validation when no guid is returned

<a name="v0.32.0"></a>
## [v0.32.0] - 2021-07-29
### Features
- **install:** validate infra agent install directly via the agent server

<a name="v0.31.4"></a>
## [v0.31.4] - 2021-07-26
<a name="v0.31.3"></a>
## [v0.31.3] - 2021-07-23
### Bug Fixes
- failure events

<a name="v0.31.2"></a>
## [v0.31.2] - 2021-07-22
### Bug Fixes
- emit canceled status correctly
- install tutone before generating
- increase retries when fetching license key
- **install:** lower log level to debug when retry failures occur during validation
- **logging:** pass logrus instance to NR client

<a name="v0.31.1"></a>
## [v0.31.1] - 2021-07-21
### Bug Fixes
- **execution:** use better interface contract to match nerdgraph API

### Features
- **install:** update log level to debug when failing to update status

<a name="v0.31.0"></a>
## [v0.31.0] - 2021-07-21
### Bug Fixes
- **install:** fix loading embedded files on windows
- **install:** suppress spinner output during verbose logging
- **install:** remove spinner suppression during debug logging
- **install:** obfuscate license key
- **install:** decrease debug log
- **install:** continue on spinner fix
- **install:** WIP checking for data spinner
- **install:** wire debug log to file
- **install:** fix build by embedding .keep file

### Documentation Updates
- **install:** update README
- **install:** update README with directions for recipe make targets

### Features
- **install:** log recipe output

<a name="v0.30.5"></a>
## [v0.30.5] - 2021-07-14
### Bug Fixes
- remove windows arm build until go-ole supports 64 bit

<a name="v0.30.4"></a>
## [v0.30.4] - 2021-07-14
### Bug Fixes
- **main:** fix release and snapshot

<a name="v0.30.3"></a>
## [v0.30.3] - 2021-07-14
### Bug Fixes
- **install:** move prompting of discovered log file to the recipe

### Documentation Updates
- add homebrew release badge

### Features
- add fish completion support and update doc

<a name="v0.30.2"></a>
## [v0.30.2] - 2021-07-13
### Bug Fixes
- **install:** use filepath.join for creating file path
- **install:** provide cli log file path to recipe
- **install:** ensure the newrelic-cli.log file is created for install

<a name="v0.30.1"></a>
## [v0.30.1] - 2021-07-12
### Bug Fixes
- **install:** add insight insert key so recipe can diagnose validate

<a name="v0.30.0"></a>
## [v0.30.0] - 2021-07-12
### Bug Fixes
- **install:** do not use deprecated api to fetch license key

### Documentation Updates
- **profile:** fix command flag names

<a name="v0.29.5"></a>
## [v0.29.5] - 2021-07-09
### Bug Fixes
- **install:** update downloadURL access list to remove aws s3 bucket region
- **install:** ami_name is optional
- **install:** skip snapcraft error when building
- **install:** pin E2E test to go version
- **install:** remove release notes from snapshop
- **install:** fix mount for EU tests
- **install:** fix E2E tests to work with ARM64

<a name="v0.29.4"></a>
## [v0.29.4] - 2021-07-08
<a name="v0.29.3"></a>
## [v0.29.3] - 2021-07-01
<a name="v0.29.2"></a>
## [v0.29.2] - 2021-06-30
### Bug Fixes
- **install:** add regex to process detection to skip newrelic install process
- **install:** merge for simplified logic
- **install:** simplified logic
- **install:** skipping infra agent during a targeted install should yield an error
- **install:** update error message when failing detection
- **install:** targeted install uses process detection
- **install:** skipping infra agent during a targeted install should yield an error
- **install:** update error message when failing detection
- **install:** targeted install uses process detection
- **packs:** use structured error message

### Features
- **entities:** use context-aware methods for entity tag commands

<a name="v0.29.1"></a>
## [v0.29.1] - 2021-06-28
### Bug Fixes
- **packs:** include packs in the graphql query fragment

<a name="v0.29.0"></a>
## [v0.29.0] - 2021-06-28
### Bug Fixes
- **install:** append each pack status event
- **install:** update status when there's an existing packStatus
- **install:** use queryBuilder instead of query string
- **install:** use entitySearch to check for existing dashboards
- **install:** fail progress indicator when dashboard creation fails
- **install:** check for existing dashboards before creating

### Features
- **install:** track final status for packs
- **install:** add status reporting for pack installation
- **install:** create observability pack dashboards when installing recipe

<a name="v0.28.14"></a>
## [v0.28.14] - 2021-06-25
### Bug Fixes
- **install:** ensure cache is refreshed for debian
- **install:** fix syntax
- **install:** fix syntax
- **install:** handle prompt answer for case insensitive and blank

<a name="v0.28.13"></a>
## [v0.28.13] - 2021-06-24
<a name="v0.28.12"></a>
## [v0.28.12] - 2021-06-23
### Bug Fixes
- **install:** temp disable of the newrelic validation on start until default profile is fixed

<a name="v0.28.11"></a>
## [v0.28.11] - 2021-06-17
### Bug Fixes
- **install:** keep cancel on available
- **install:** dont mark failed recipes that are not installing

### Features
- **install:** add UNSUPPORTED status

<a name="v0.28.10"></a>
## [v0.28.10] - 2021-06-17
### Bug Fixes
- **install:** fix error url
- **install:** fix error url
- **install:** fix error url

<a name="v0.28.9"></a>
## [v0.28.9] - 2021-06-17
<a name="v0.28.8"></a>
## [v0.28.8] - 2021-06-16
### Bug Fixes
- **install:** install infra when skip all

<a name="v0.28.7"></a>
## [v0.28.7] - 2021-06-15
### Bug Fixes
- **install:** fix snyk
- **install:** --localRecipes was not unmarshalling preinstall requireAtDiscovery script

<a name="v0.28.6"></a>
## [v0.28.6] - 2021-06-15
### Bug Fixes
- **install:** skip terminated process when matching

<a name="v0.28.5"></a>
## [v0.28.5] - 2021-06-14
<a name="v0.28.4"></a>
## [v0.28.4] - 2021-06-11
### Bug Fixes
- **install:** remove not needed default value
- **install:** fix test
- **install:** sort recipe to have infra/log first and consistent order for other recipes
- **install:** capture error in tessen infra, log and targeted and any last error
- **install:** capture first error and report in tessen

<a name="v0.28.3"></a>
## [v0.28.3] - 2021-06-09
### Bug Fixes
- **install:** infra should not show up in guided install multi selecti

<a name="v0.28.2"></a>
## [v0.28.2] - 2021-06-09
### Bug Fixes
- **install:** remove not needed assignment
- **install:** remove debug
- **install:** remove debug
- **install:** fix recipe matching, ensure recipe with most match count is selected

<a name="v0.28.1"></a>
## [v0.28.1] - 2021-06-09
<a name="v0.28.0"></a>
## [v0.28.0] - 2021-06-09
### Bug Fixes
- **cmd:** avoid nil pointer for license key fetching
- **install:** suppress preInstall script stderr/stdout streams

### Features
- **install:** ensure no dup in dependencies
- **install:** add requireAtDiscovery to preInstall yaml unmarshal
- **install:** ensure dependencies are added ahead
- **install:** add dependency ahead
- **install:** ensure dependency dont add dup
- **install:** fix fetching of recipes from searchRecipes service
- **install:** fix faulty debug message
- **install:** decrease debug output verbosity
- **install:** wire targeted install with -n option
- **install:** remove dedup logic duplicated in repository, mark recipes available, skip prompting for targeted install
- **install:** non-interactive mode support with guided install path
- **install:** add sh and shell recipe executors
- **install:** add shRecipeExecutor

<a name="v0.27.5"></a>
## [v0.27.5] - 2021-06-01
<a name="v0.27.4"></a>
## [v0.27.4] - 2021-05-24
### Bug Fixes
- **install:** update eu insights api key url

<a name="v0.27.3"></a>
## [v0.27.3] - 2021-05-21
### Bug Fixes
- **diagnose:** increase retry and move output to the last attempt
- **install:** UnmarshalYAML toStringByFieldName() should handle multiple types when converting interface

<a name="v0.27.2"></a>
## [v0.27.2] - 2021-05-20
### Bug Fixes
- **diagnose:** validate license and insight keys in a retry loop
- **install:** fix task path field name and support nested tasks

<a name="v0.27.1"></a>
## [v0.27.1] - 2021-05-20
### Bug Fixes
- **diagnose:** add few more retry tests
- **diagnose:** retry config validation on 403

<a name="v0.27.0"></a>
## [v0.27.0] - 2021-05-19
### Features
- **install:** update integration tests to delete account scoped nerd store document
- **install:** update tests to check for account scoped nerdstore write
- **install:** Add an account scoped write to nerdstore when we write recipes

<a name="v0.26.2"></a>
## [v0.26.2] - 2021-05-18
### Bug Fixes
- **install:** only display completion message when something has gone right

### Features
- **diagnose:** improve config validation errors
- **install:** run config validation at the beginning of the install command

<a name="v0.26.1"></a>
## [v0.26.1] - 2021-05-14
### Bug Fixes
- **chore:** add validation rule for minimum version of ubuntu
- **chore:** update windows minimum required version

<a name="v0.26.0"></a>
## [v0.26.0] - 2021-05-13
### Bug Fixes
- **install:** replace AddVar() with SetRecipeVar() after types refactor

### Features
- **diagnose:** add validate subcommand
- **newrelic:** bootstrap an insights insert key on first use

<a name="v0.25.0"></a>
## [v0.25.0] - 2021-05-07
### Bug Fixes
- get machine hardware name

### Features
- **utils:** add a command to generate dashboard HCL

<a name="v0.24.1"></a>
## [v0.24.1] - 2021-05-04
### Bug Fixes
- **build:** drop arm6 support to avoid "arm" name conflict in snapcraft

<a name="v0.24.0"></a>
## [v0.24.0] - 2021-05-04
### Bug Fixes
- **install:** address PR review feedback
- **utils:** read from stdin in a backwards compatible manner

### Features
- **build:** add arm support
- **build:** add arm64 support
- **recipes:** introduce new flag to use local recipe directory
- **utils:** add semver check command
- **utils:** add jq command

<a name="v0.23.2"></a>
## [v0.23.2] - 2021-04-29
### Bug Fixes
- **chore:** detect error code 130 and set outcome as canceled

<a name="v0.23.1"></a>
## [v0.23.1] - 2021-04-28
<a name="v0.23.0"></a>
## [v0.23.0] - 2021-04-27
### Bug Fixes
- **install:** remove hardcoded OS
- **install:** retain new fields when recipe is fetched

### Features
- **install:** resolve dependencies and remove infra enforcement
- **install:** support dependencies, priority, and quickstarts in recipe

<a name="v0.22.0"></a>
## [v0.22.0] - 2021-04-15
### Bug Fixes
- init the file logger only for the install command
- **install:** allow apm recipes in guided install
- **install:** fix lint and test
- **install:** update user message when failing to find a valid infra or logging recipe for the host

### Features
- **apm:** fix lint
- **apm:** fix lint
- **apm:** fix bug to compare all entries
- **install:** add skip apm option and skip any APM recipe when set
- **install:** add skip apm option and skip any APM recipe when set

<a name="v0.21.1"></a>
## [v0.21.1] - 2021-04-08
### Bug Fixes
- **install:** discovered log files needs to be a string to work with within our recipe

<a name="v0.21.0"></a>
## [v0.21.0] - 2021-04-01
### Bug Fixes
- **targeted-install:** include successLinkConfig when returning new Recipe

<a name="v0.20.28"></a>
## [v0.20.28] - 2021-04-01
<a name="v0.20.7"></a>
## [v0.20.7] - 2021-03-31
### Bug Fixes
- **install:** update entity URL with region

<a name="v0.20.6"></a>
## [v0.20.6] - 2021-03-31
### Bug Fixes
- **install:** fetch license key when installing
- **install:** fetch license key when installing
- **install:** fetch license key when installing

<a name="v0.20.5"></a>
## [v0.20.5] - 2021-03-29
### Features
- **install:** additional queryable fields for InstallStatus event

<a name="v0.20.4"></a>
## [v0.20.4] - 2021-03-24
### Bug Fixes
- avoid nil pointer when fetching a license key

<a name="v0.20.3"></a>
## [v0.20.3] - 2021-03-23
### Features
- **install:** enable stdin piping for install command

<a name="v0.20.2"></a>
## [v0.20.2] - 2021-03-18
### Bug Fixes
- **install:** change help URL when failing to install any recipe

<a name="v0.20.1"></a>
## [v0.20.1] - 2021-03-18
### Bug Fixes
- **install:** fix lint
- **install:** capture time when validating and timing out

<a name="v0.20.0"></a>
## [v0.20.0] - 2021-03-17
### Bug Fixes
- **execution:** ensure recipe GUID is updated on status
- **install:** add a better error for 404s when loading recipe files
- **install:** ensure that cancelations are still handled
- **install:** avoid error return when OHI recipe fails
- **install:** remove commit
- **install:** ensure grep sed awk are installed

### Features
- **install:** display filtered explorer link

<a name="v0.19.2"></a>
## [v0.19.2] - 2021-03-11
### Bug Fixes
- **install:** only add infra agent for targeted install when not already specified
- **install:** revert on master
- **install:** only add infra agent for targeted install when not already specified

<a name="v0.19.1"></a>
## [v0.19.1] - 2021-03-05
### Bug Fixes
- Replace Detected observability gaps by Data Gaps

<a name="v0.19.0"></a>
## [v0.19.0] - 2021-03-02
### Bug Fixes
- **install:** allow skipDiscovery and skipLoggingInstall flags to work together

<a name="v0.18.32"></a>
## [v0.18.32] - 2021-02-25
<a name="v0.18.31"></a>
## [v0.18.31] - 2021-02-25
<a name="v0.18.30"></a>
## [v0.18.30] - 2021-02-24
<a name="v0.18.29"></a>
## [v0.18.29] - 2021-02-23
### Bug Fixes
- remove host filtering from InstallTarget
- **install:** tweak message
- **install:** fix lint
- **install:** Change fatal error message when failing to install

<a name="v0.18.28"></a>
## [v0.18.28] - 2021-02-19
### Bug Fixes
- update mock names
- simplify to use OpenInstallationPreInstallConfiguration from types package
- add PreInstall to the output Recipe

<a name="v0.18.27"></a>
## [v0.18.27] - 2021-02-19
<a name="v0.18.26"></a>
## [v0.18.26] - 2021-02-18
<a name="v0.18.25"></a>
## [v0.18.25] - 2021-02-17
### Bug Fixes
- use updated field

<a name="v0.18.24"></a>
## [v0.18.24] - 2021-02-12
### Bug Fixes
- **install:** Ensure error bubbles up when executing only 1 recipe and failing

<a name="v0.18.23"></a>
## [v0.18.23] - 2021-02-11
### Bug Fixes
- **install:** make ctrl-c exit reliably

### Features
- **install:** remove buffer of stdout/stderr when executing go-task
- **install:** allow recipe to display output messages

<a name="v0.18.22"></a>
## [v0.18.22] - 2021-02-05
### Bug Fixes
- **install:** suppress prompts during e2e tests

<a name="v0.18.21"></a>
## [v0.18.21] - 2021-02-05
### Bug Fixes
- **install:** prefer to prompt only when advanced mode is enabled
- **install:** include displayName in the recipeFile struct
- **install:** remove redundant [y/n] from prompts
- **install:** mask secret variables

### Features
- **decode:** NR CLI Translate base64 encoded urls command
- **decode:** NR CLI Translate base64 encoded urls command
- **decode:** NR CLI Translate base64 encoded urls command
- **decode:** NR CLI Translate base64 encoded urls command

<a name="v0.18.20"></a>
## [v0.18.20] - 2021-01-27
<a name="v0.18.19"></a>
## [v0.18.19] - 2021-01-27
### Bug Fixes
- **install:** ensure prompt response are handled correctly

<a name="v0.18.18"></a>
## [v0.18.18] - 2021-01-25
### Bug Fixes
- **install:** capture guid from validation when alternate format

<a name="v0.18.17"></a>
## [v0.18.17] - 2021-01-22
### Bug Fixes
- **install:** avoid duplicate results when fetching recommendations
- **install:** switch to confirmation for post-question visibility

<a name="v0.18.16"></a>
## [v0.18.16] - 2021-01-20
<a name="v0.18.15"></a>
## [v0.18.15] - 2021-01-20
<a name="v0.18.14"></a>
## [v0.18.14] - 2021-01-20
<a name="v0.18.13"></a>
## [v0.18.13] - 2021-01-20
### Bug Fixes
- **install:** avoid duplicate recipes from service results

<a name="v0.18.12"></a>
## [v0.18.12] - 2021-01-14
### Bug Fixes
- **install:** avoid newline in prompt message
- **install:** fetch and report logging before starting install
- **logging:** set client logger level

<a name="v0.18.11"></a>
## [v0.18.11] - 2021-01-14
### Bug Fixes
- **install:** report available recipes as soon as we know the list
- **install:** use the received name when fetching the recipe
- **install:** lint for else condition
- **install:** avoid newline in prompt message
- **install:** fix few lint issues
- **spinner:** drop duplicate spinner from output

<a name="v0.18.10"></a>
## [v0.18.10] - 2021-01-06
### Bug Fixes
- **install:** return error when default value is needed and not provided
- **install:** skip linting maligned struct
- **install:** set better default value when running automatic
- **install:** print newline after banner

### Features
- **install:** add -y flag

<a name="v0.18.9"></a>
## [v0.18.9] - 2020-12-29
### Bug Fixes
- **install:** avoid duplicate installs for logging and infra
- **install:** include displayName in request and recipe constructor
- **install:** avoid prompting when user has specified a named recipe
- **install:** capture task output and print only when debug logging
- **install:** avoid nil pointer and extra matches for service results
- **install:** update recipe spec to support displayName

<a name="v0.18.8"></a>
## [v0.18.8] - 2020-12-23
### Bug Fixes
- **install:** ensure secret input is hidden
- **install:** skip account-based link if default profile does not exist

<a name="v0.18.7"></a>
## [v0.18.7] - 2020-12-18
### Bug Fixes
- **install:** fixes for end to end flow
- **install:** tidy up the permissions on new files

<a name="v0.18.6"></a>
## [v0.18.6] - 2020-12-18
<a name="v0.18.5"></a>
## [v0.18.5] - 2020-12-17
### Bug Fixes
- **install:** replace package ID with default value
- **install:** create default log folder if not exists

<a name="v0.18.4"></a>
## [v0.18.4] - 2020-12-17
### Bug Fixes
- **build:** skip go generate as part of build process
- **install:** ignore region string case when checking profile
- **install:** reduce sudo requirement of install.sh
- **install:** detect and warn for empty NRQL validation
- **install:** let dead processes stay dead
- **install:** use string type for ID returned from the API

<a name="v0.18.3"></a>
## [v0.18.3] - 2020-12-11
<a name="v0.18.2"></a>
## [v0.18.2] - 2020-12-09
### Bug Fixes
- **install:** update logMatch type to list
- **install:** update logMatch type to list

<a name="v0.18.1"></a>
## [v0.18.1] - 2020-12-08
### Bug Fixes
- **install:** wire up all installContext fields

<a name="v0.18.0"></a>
## [v0.18.0] - 2020-12-08
### Features
- **install:** sketching out recipe validation
- **install:** fetch recipes from recipe service

<a name="v0.17.1"></a>
## [v0.17.1] - 2020-11-24
### Bug Fixes
- **diagnostics:** update download URL

<a name="v0.17.0"></a>
## [v0.17.0] - 2020-11-23
### Bug Fixes
- **install:** fix meltMatch struct to match spec

### Features
- **apiaccess:** add generated apiAccess commands (prerelease)
- **install:** prompt for variable input
- **install:** implement a mock server for process-based task selection
- **install:** wire up process discovery with cloned nri-process-discovery code

<a name="v0.16.0"></a>
## [v0.16.0] - 2020-11-04
### Bug Fixes
- **internal/diagnose:** download udpates via https!

### Features
- **internal/diagnose:** lint command; break out commands & helpers
- **internal/diagnose:** add minimal command line options
- **newrelic:** integrate with nrdiag (prototype)

<a name="v0.15.2"></a>
## [v0.15.2] - 2020-10-29
### Bug Fixes
- duplicitous task running
- **linting:** remove unused function

<a name="v0.15.1"></a>
## [v0.15.1] - 2020-10-28
<a name="v0.15.0"></a>
## [v0.15.0] - 2020-10-28
### Features
- **profiles:** create a profile automatically if it's possible

<a name="v0.14.1"></a>
## [v0.14.1] - 2020-10-15
### Bug Fixes
- **build:** update changelog action for improved standards

### Documentation Updates
- update changelog

<a name="v0.14.0"></a>
## [v0.14.0] - 2020-09-30
### Features
- **nerdgraph:** implement tutone-generated mutation command alertsPolicyCreate
- **release:** [#45](https://github.com/newrelic/newrelic-cli/issues/45) add support for command chaining

<a name="v0.13.0"></a>
## [v0.13.0] - 2020-08-27
### Documentation Updates
- **readme:** include installation notes for Chocolatey users

<a name="v0.12.0"></a>
## [v0.12.0] - 2020-07-24
### Features
- **reporting:** add junit reporting

<a name="v0.11.0"></a>
## [v0.11.0] - 2020-07-24
### Features
- release edge command
- add a command for posting custom events

<a name="v0.10.0"></a>
## [v0.10.0] - 2020-07-10
### Bug Fixes
- **config:** remove extra comment
- **config:** compatible case with any loglevel value
- **config:** ensure compatible case with nr1
- **release:** need to use https URL for upstream homebrew-core
- **release:** generate correct sha256 for homebrew release
- **scoop:** fix bot email address

### Documentation Updates
- **README:** Correct Building section

### Features
- **release:** attempt to automate syncing our homebrew-core fork with upstream
- **release:** add step to update newrelic-forks/homebrew-core with latest from upstream homebrew-code
- **release:** update master branch with latest code from upstream

<a name="v0.9.0"></a>
## [v0.9.0] - 2020-06-16
<a name="v0.8.12"></a>
## [v0.8.12] - 2021-01-12
### Bug Fixes
- **install:** avoid newline in prompt message

<a name="v0.8.11"></a>
## [v0.8.11] - 2021-01-08
### Bug Fixes
- duplicitous task running
- **build:** skip go generate as part of build process
- **build:** update changelog action for improved standards
- **config:** ensure compatible case with nr1
- **config:** compatible case with any loglevel value
- **config:** remove extra comment
- **diagnostics:** update download URL
- **install:** avoid nil pointer and extra matches for service results
- **install:** update logMatch type to list
- **install:** capture task output and print only when debug logging
- **install:** fix few lint issues
- **install:** update recipe spec to support displayName
- **install:** ensure secret input is hidden
- **install:** skip account-based link if default profile does not exist
- **install:** fixes for end to end flow
- **install:** tidy up the permissions on new files
- **install:** replace package ID with default value
- **install:** create default log folder if not exists
- **install:** ignore region string case when checking profile
- **install:** reduce sudo requirement of install.sh
- **install:** detect and warn for empty NRQL validation
- **install:** include displayName in request and recipe constructor
- **install:** let dead processes stay dead
- **install:** use string type for ID returned from the API
- **install:** avoid prompting when user has specified a named recipe
- **install:** update logMatch type to list
- **install:** wire up all installContext fields
- **install:** avoid duplicate installs for logging and infra
- **install:** fix meltMatch struct to match spec
- **install:** return error when default value is needed and not provided
- **install:** print newline after banner
- **install:** skip linting maligned struct
- **install:** set better default value when running automatic
- **internal/diagnose:** download udpates via https!
- **linting:** remove unused function
- **output:** Fix FormatText to do more than just tables
- **release:** need to use https URL for upstream homebrew-core
- **release:** generate correct sha256 for homebrew release
- **scoop:** fix bot email address
- **spinner:** drop duplicate spinner from output

### Documentation Updates
- update changelog
- **README:** Correct Building section
- **readme:** include installation notes for Chocolatey users

### Features
- release edge command
- add a command for posting custom events
- **apiaccess:** add generated apiAccess commands (prerelease)
- **config:** Add config option to show Pre-Release Features (resolves [#274](https://github.com/newrelic/newrelic-cli/issues/274))
- **edge:** mark as pre-release
- **edge:** add infinite tracing support
- **install:** wire up process discovery with cloned nri-process-discovery code
- **install:** implement a mock server for process-based task selection
- **install:** prompt for variable input
- **install:** fetch recipes from recipe service
- **install:** add -y flag
- **install:** sketching out recipe validation
- **internal/diagnose:** lint command; break out commands & helpers
- **internal/diagnose:** add minimal command line options
- **nerdgraph:** implement tutone-generated mutation command alertsPolicyCreate
- **newrelic:** integrate with nrdiag (prototype)
- **nrql:** Add NRQL Query and History commands
- **output:** Add text output formatter to general package
- **profiles:** create a profile automatically if it's possible
- **release:** attempt to automate syncing our homebrew-core fork with upstream
- **release:** add step to update newrelic-forks/homebrew-core with latest from upstream homebrew-code
- **release:** update master branch with latest code from upstream
- **release:** [#45](https://github.com/newrelic/newrelic-cli/issues/45) add support for command chaining
- **reporting:** add junit reporting

<a name="v0.8.5"></a>
## [v0.8.5] - 2020-05-27
### Bug Fixes
- **build:** Docker makefile was missing binary name
- **build:** ignore Scoop commits during commit linting
- **chocolatey:** fix typo in chocolatey verfication.txt

<a name="v0.8.4"></a>
## [v0.8.4] - 2020-05-11
### Bug Fixes
- **build:** Fix linting in Github actions

### Documentation Updates
- update community support information
- add the OSS category header
- **extensions:** add cli extension documentation

<a name="v0.8.3"></a>
## [v0.8.3] - 2020-04-24
### Bug Fixes
- **build:** Ignore scoop commit messages
- **release:** fix relative path in WiX project

<a name="v0.8.2"></a>
## [v0.8.2] - 2020-04-24
### Bug Fixes
- **release:** perform a stricter find when searching published assets

<a name="v0.8.1"></a>
## [v0.8.1] - 2020-04-24
### Bug Fixes
- **release:** use new token for publishing

<a name="v0.8.0"></a>
## [v0.8.0] - 2020-04-24
### Bug Fixes
- **chocolatey:** use copyright longer than four characters
- **chocolatey:** use better path for msi placement
- **chocolatey:** start packaging duing in main build process
- **chocolatey:** continue cleaning template files
- **chocolatey:** clean up comments from template files

### Documentation Updates
- update command examples in Getting Started guide to reflect recent updates
- **installation:** update installation guide with more options
- **readme:** fix typo in pgp key URL
- **releases:** add link to the DTK public PGP key

### Features
- **build:** provide installation via Scoop (Windows)
- **chocolatey:** begin chocolatey build
- **packaging:** include rpm and deb builds in goreleaser
- **release:** add code signing for artifacts

<a name="v0.7.0"></a>
## [v0.7.0] - 2020-04-20
### Bug Fixes
- **build:** Goreleaser was running `make clean` which broke things when run from `make release-publish`
- **ci:** wrap git config values in quotes
- **ci:** pass git config a global option
- **ci:** chmod +x the brew PR script
- **ci:** update the snap app name to match the binary
- **ci:** revert snapcraft binary name
- **ci:** update the snap name to match the binary
- **ci:** upgrade snapcraft grade
- **ci:** add a step to install snapcraft
- **ci:** wire snapcraft token into publish step
- **ci:** wire docker creds into publish step
- **ci:** fix yaml indentation

### Features
- **ci:** automate updating of homebrew formula
- **docs:** Custom release notes for goreleaser
- **install:** include install script
- **installer:** add code signing for Win installer
- **installers:** add a WiX-based MSI
- **newrelic-cli:** create a PS1 installer for Windows
- **newrelic-cli:** create a PS1 installer for Windows
- **output:** Enable format selection globally, also plain/pretty printing
- **output:** Support YAML output
- **output:** Output package for central output handling
- **snapcraft:** include goreleaser config for snaps

<a name="v0.6.2"></a>
## [v0.6.2] - 2020-04-08
<a name="v0.6.2-test"></a>
## [v0.6.2-test] - 2020-04-09
### Bug Fixes
- **region:** Add custom decoder for region for NR1 compatibility

<a name="v0.6.1"></a>
## [v0.6.1] - 2020-04-07
### Bug Fixes
- **newrelic:** Fix command name replacement on build
- **region:** Region parsing from config did not allow lowercase which is required for backwards compat

<a name="v0.6.0"></a>
## [v0.6.0] - 2020-04-03
### Features
- **nerdstorage:** add command for managing nerdstorage documents

<a name="v0.5.0"></a>
## [v0.5.0] - 2020-03-27
### Bug Fixes
- **credentials:** Change profiles => profile, remove => delete (with aliases)
- **documentation:** Unhide documentation generation command

### Features
- **docs:** Add auto-generated CLI documentation
- **docs:** Add cobra generated documentation command (hidden)
- **workloads:** add a command to list workloads
- **workloads:** add a command to get a workload
- **workloads:** add a command to duplicate workloads
- **workloads:** add a command to update workloads
- **workloads:** add a command to delete workloads
- **workloads:** add a command to create workloads

<a name="v0.4.1"></a>
## [v0.4.1] - 2020-03-11
### Bug Fixes
- **apm:** Fix apm command flag parsing for accountId, applicationId
- **apm/application:** Fix search params to accept accountId
- **credentials:** Lowercase region on storage for compatibility with nr1 cli

<a name="v0.4.0"></a>
## [v0.4.0] - 2020-03-10
### Bug Fixes
- **apm:** required params should result in help display
- **build:** Force tag fetch on CI checkout
- **lint:** skip spellcheck on the output/ directory
- **release:** include / in regex parising for commit messages

### Features
- **apm/deployment:** Add all user defined fields to the deployment creation
- **entities/search:** Return single object instead of array on single value result

<a name="v0.3.0"></a>
## [v0.3.0] - 2020-03-06
### Bug Fixes
- **newrelic:** Do not log fatal error if Cobra is printing out the help screen
- **newrelic:** avoid duplicate error message output

### Documentation Updates
- include information on getting started
- **newrelic:** update the help screens for consistency

### Features
- **entities:** add ability to map entity search result fields via flag
- **nerdgraph:** add nerdgraph command with query subcommand

<a name="v0.2.3"></a>
## [v0.2.3] - 2020-03-04
### Bug Fixes
- **build:** Allow overriding the version on make (needed for Homebrew local build)

<a name="v0.2.2"></a>
## [v0.2.2] - 2020-03-04
### Bug Fixes
- **build:** Enable remote docker for CircleCI
- **build:** Remove version.go generation from make release
- **build:** Add docker login to release-push process

<a name="v0.2.1"></a>
## [v0.2.1] - 2020-03-03
### Bug Fixes
- **docker:** Use Entrypoint so binary is assumed

<a name="v0.2.0"></a>
## [v0.2.0] - 2020-03-03
### Bug Fixes
- **client:** Fix ENV var prefix to be consistent with NR standards
- **config:** set user agent and service name, add version package
- **credentials:** proper handling when removing default profile
- **docs:** Fix release badge link

### Documentation Updates
- **command:** improve short help text

### Features
- **apm:** include get command for APM applications
- **docker:** Add docker image building / push to make system

<a name="v0.1.0"></a>
## v0.1.0 - 2020-02-27
### Bug Fixes
- load additional API key from environment
- Set correct module in go.mod
- **client:** resolve api key env var collision
- **config:** set defaults before validating config
- **config:** invert conditional for determining default fields
- **credentials:** allow setting profile if directory doesn't exist

### Documentation Updates
- Include overview documentation
- **entities:** include some examples and longer help

### Features
- **apm:** implement apm deployment create/delete
- **apm:** implement apm deployment marker retrieval
- **build:** Add docker handling to make system (build/clean/run)
- **build:** Create basic Dockerfile
- **completion:** include completion command for shell completion
- **config:** write config file if none exists
- **config:** Add basic config loading
- **config:** add remaining config methods
- **config:** add list method
- **config:** Add log level configuration
- **credentials:** allow overriding api keys via env vars
- **credentials:** set default profile if adding one for the first time
- **credentials:** implement initial credential management
- **entities:** implement add/replace tags
- **entities:** implement entities tag and tag value deletion
- **entities:** add entity tag retrieval
- **entities:** add ability to filter entities search by entity type, tag, alert severity, domain, and reporting
- **entities:** add entity search
- **profile:** Add listing of profiles to command
- **profile:** Enable reading of profiles and use Region/APIKey from default profile

[Unreleased]: https://github.com/newrelic/newrelic-cli/compare/v0.118.0...HEAD
[v0.118.0]: https://github.com/newrelic/newrelic-cli/compare/v0.117.11...v0.118.0
[v0.117.11]: https://github.com/newrelic/newrelic-cli/compare/v0.117.10...v0.117.11
[v0.117.10]: https://github.com/newrelic/newrelic-cli/compare/v0.117.9...v0.117.10
[v0.117.9]: https://github.com/newrelic/newrelic-cli/compare/v0.117.8...v0.117.9
[v0.117.8]: https://github.com/newrelic/newrelic-cli/compare/v0.117.7...v0.117.8
[v0.117.7]: https://github.com/newrelic/newrelic-cli/compare/v0.117.6...v0.117.7
[v0.117.6]: https://github.com/newrelic/newrelic-cli/compare/v0.117.5...v0.117.6
[v0.117.5]: https://github.com/newrelic/newrelic-cli/compare/v0.117.4...v0.117.5
[v0.117.4]: https://github.com/newrelic/newrelic-cli/compare/v0.117.3...v0.117.4
[v0.117.3]: https://github.com/newrelic/newrelic-cli/compare/v0.117.2...v0.117.3
[v0.117.2]: https://github.com/newrelic/newrelic-cli/compare/v0.117.1...v0.117.2
[v0.117.1]: https://github.com/newrelic/newrelic-cli/compare/v0.117.0...v0.117.1
[v0.117.0]: https://github.com/newrelic/newrelic-cli/compare/v0.116.4...v0.117.0
[v0.116.4]: https://github.com/newrelic/newrelic-cli/compare/v0.116.3...v0.116.4
[v0.116.3]: https://github.com/newrelic/newrelic-cli/compare/v0.116.2...v0.116.3
[v0.116.2]: https://github.com/newrelic/newrelic-cli/compare/v0.116.1...v0.116.2
[v0.116.1]: https://github.com/newrelic/newrelic-cli/compare/v0.116.0...v0.116.1
[v0.116.0]: https://github.com/newrelic/newrelic-cli/compare/v0.115.11...v0.116.0
[v0.115.11]: https://github.com/newrelic/newrelic-cli/compare/v0.115.10...v0.115.11
[v0.115.10]: https://github.com/newrelic/newrelic-cli/compare/v0.115.9...v0.115.10
[v0.115.9]: https://github.com/newrelic/newrelic-cli/compare/v0.115.8...v0.115.9
[v0.115.8]: https://github.com/newrelic/newrelic-cli/compare/v0.115.7...v0.115.8
[v0.115.7]: https://github.com/newrelic/newrelic-cli/compare/v0.115.6...v0.115.7
[v0.115.6]: https://github.com/newrelic/newrelic-cli/compare/v0.115.5...v0.115.6
[v0.115.5]: https://github.com/newrelic/newrelic-cli/compare/v0.115.4...v0.115.5
[v0.115.4]: https://github.com/newrelic/newrelic-cli/compare/v0.115.3...v0.115.4
[v0.115.3]: https://github.com/newrelic/newrelic-cli/compare/v0.115.2...v0.115.3
[v0.115.2]: https://github.com/newrelic/newrelic-cli/compare/v0.115.1...v0.115.2
[v0.115.1]: https://github.com/newrelic/newrelic-cli/compare/v0.115.0...v0.115.1
[v0.115.0]: https://github.com/newrelic/newrelic-cli/compare/v0.114.6...v0.115.0
[v0.114.6]: https://github.com/newrelic/newrelic-cli/compare/v0.114.5...v0.114.6
[v0.114.5]: https://github.com/newrelic/newrelic-cli/compare/v0.114.4...v0.114.5
[v0.114.4]: https://github.com/newrelic/newrelic-cli/compare/v0.114.3...v0.114.4
[v0.114.3]: https://github.com/newrelic/newrelic-cli/compare/v0.114.2...v0.114.3
[v0.114.2]: https://github.com/newrelic/newrelic-cli/compare/v0.114.1...v0.114.2
[v0.114.1]: https://github.com/newrelic/newrelic-cli/compare/v0.114.0...v0.114.1
[v0.114.0]: https://github.com/newrelic/newrelic-cli/compare/v0.113.19...v0.114.0
[v0.113.19]: https://github.com/newrelic/newrelic-cli/compare/v0.113.18...v0.113.19
[v0.113.18]: https://github.com/newrelic/newrelic-cli/compare/v0.113.17...v0.113.18
[v0.113.17]: https://github.com/newrelic/newrelic-cli/compare/v0.113.16...v0.113.17
[v0.113.16]: https://github.com/newrelic/newrelic-cli/compare/v0.113.15...v0.113.16
[v0.113.15]: https://github.com/newrelic/newrelic-cli/compare/v0.113.14...v0.113.15
[v0.113.14]: https://github.com/newrelic/newrelic-cli/compare/v0.113.13...v0.113.14
[v0.113.13]: https://github.com/newrelic/newrelic-cli/compare/v0.113.12...v0.113.13
[v0.113.12]: https://github.com/newrelic/newrelic-cli/compare/v0.113.11...v0.113.12
[v0.113.11]: https://github.com/newrelic/newrelic-cli/compare/v0.113.10...v0.113.11
[v0.113.10]: https://github.com/newrelic/newrelic-cli/compare/v0.113.9...v0.113.10
[v0.113.9]: https://github.com/newrelic/newrelic-cli/compare/v0.113.8...v0.113.9
[v0.113.8]: https://github.com/newrelic/newrelic-cli/compare/v0.113.7...v0.113.8
[v0.113.7]: https://github.com/newrelic/newrelic-cli/compare/v0.113.6...v0.113.7
[v0.113.6]: https://github.com/newrelic/newrelic-cli/compare/v0.113.5...v0.113.6
[v0.113.5]: https://github.com/newrelic/newrelic-cli/compare/v0.113.4...v0.113.5
[v0.113.4]: https://github.com/newrelic/newrelic-cli/compare/v0.113.3...v0.113.4
[v0.113.3]: https://github.com/newrelic/newrelic-cli/compare/v0.113.2...v0.113.3
[v0.113.2]: https://github.com/newrelic/newrelic-cli/compare/v0.113.1...v0.113.2
[v0.113.1]: https://github.com/newrelic/newrelic-cli/compare/v0.113.0...v0.113.1
[v0.113.0]: https://github.com/newrelic/newrelic-cli/compare/v0.112.18...v0.113.0
[v0.112.18]: https://github.com/newrelic/newrelic-cli/compare/v0.112.17...v0.112.18
[v0.112.17]: https://github.com/newrelic/newrelic-cli/compare/v0.112.16...v0.112.17
[v0.112.16]: https://github.com/newrelic/newrelic-cli/compare/v0.112.15...v0.112.16
[v0.112.15]: https://github.com/newrelic/newrelic-cli/compare/v0.112.14...v0.112.15
[v0.112.14]: https://github.com/newrelic/newrelic-cli/compare/v0.112.13...v0.112.14
[v0.112.13]: https://github.com/newrelic/newrelic-cli/compare/v0.112.12...v0.112.13
[v0.112.12]: https://github.com/newrelic/newrelic-cli/compare/v0.112.11...v0.112.12
[v0.112.11]: https://github.com/newrelic/newrelic-cli/compare/v0.112.10...v0.112.11
[v0.112.10]: https://github.com/newrelic/newrelic-cli/compare/v0.112.9...v0.112.10
[v0.112.9]: https://github.com/newrelic/newrelic-cli/compare/v0.112.8...v0.112.9
[v0.112.8]: https://github.com/newrelic/newrelic-cli/compare/v0.112.7...v0.112.8
[v0.112.7]: https://github.com/newrelic/newrelic-cli/compare/v0.112.6...v0.112.7
[v0.112.6]: https://github.com/newrelic/newrelic-cli/compare/v0.112.5...v0.112.6
[v0.112.5]: https://github.com/newrelic/newrelic-cli/compare/v0.112.4...v0.112.5
[v0.112.4]: https://github.com/newrelic/newrelic-cli/compare/v0.112.3...v0.112.4
[v0.112.3]: https://github.com/newrelic/newrelic-cli/compare/v0.112.2...v0.112.3
[v0.112.2]: https://github.com/newrelic/newrelic-cli/compare/v0.112.1...v0.112.2
[v0.112.1]: https://github.com/newrelic/newrelic-cli/compare/v0.112.0...v0.112.1
[v0.112.0]: https://github.com/newrelic/newrelic-cli/compare/v0.111.7...v0.112.0
[v0.111.7]: https://github.com/newrelic/newrelic-cli/compare/v0.111.6...v0.111.7
[v0.111.6]: https://github.com/newrelic/newrelic-cli/compare/v0.111.5...v0.111.6
[v0.111.5]: https://github.com/newrelic/newrelic-cli/compare/v0.111.4...v0.111.5
[v0.111.4]: https://github.com/newrelic/newrelic-cli/compare/v0.111.3...v0.111.4
[v0.111.3]: https://github.com/newrelic/newrelic-cli/compare/v0.111.2...v0.111.3
[v0.111.2]: https://github.com/newrelic/newrelic-cli/compare/v0.111.1...v0.111.2
[v0.111.1]: https://github.com/newrelic/newrelic-cli/compare/v0.111.0...v0.111.1
[v0.111.0]: https://github.com/newrelic/newrelic-cli/compare/v0.110.0...v0.111.0
[v0.110.0]: https://github.com/newrelic/newrelic-cli/compare/v0.109.0...v0.110.0
[v0.109.0]: https://github.com/newrelic/newrelic-cli/compare/v0.108.1...v0.109.0
[v0.108.1]: https://github.com/newrelic/newrelic-cli/compare/v0.108.0...v0.108.1
[v0.108.0]: https://github.com/newrelic/newrelic-cli/compare/v0.107.2...v0.108.0
[v0.107.2]: https://github.com/newrelic/newrelic-cli/compare/v0.107.1...v0.107.2
[v0.107.1]: https://github.com/newrelic/newrelic-cli/compare/v0.107.0...v0.107.1
[v0.107.0]: https://github.com/newrelic/newrelic-cli/compare/v0.106.23...v0.107.0
[v0.106.23]: https://github.com/newrelic/newrelic-cli/compare/v0.106.22...v0.106.23
[v0.106.22]: https://github.com/newrelic/newrelic-cli/compare/v0.106.21...v0.106.22
[v0.106.21]: https://github.com/newrelic/newrelic-cli/compare/v0.106.20...v0.106.21
[v0.106.20]: https://github.com/newrelic/newrelic-cli/compare/v0.106.19...v0.106.20
[v0.106.19]: https://github.com/newrelic/newrelic-cli/compare/v0.106.18...v0.106.19
[v0.106.18]: https://github.com/newrelic/newrelic-cli/compare/v0.106.17...v0.106.18
[v0.106.17]: https://github.com/newrelic/newrelic-cli/compare/v0.106.16...v0.106.17
[v0.106.16]: https://github.com/newrelic/newrelic-cli/compare/v0.106.15...v0.106.16
[v0.106.15]: https://github.com/newrelic/newrelic-cli/compare/v0.106.14...v0.106.15
[v0.106.14]: https://github.com/newrelic/newrelic-cli/compare/v0.106.13...v0.106.14
[v0.106.13]: https://github.com/newrelic/newrelic-cli/compare/v0.106.12...v0.106.13
[v0.106.12]: https://github.com/newrelic/newrelic-cli/compare/v0.106.11...v0.106.12
[v0.106.11]: https://github.com/newrelic/newrelic-cli/compare/v0.106.10...v0.106.11
[v0.106.10]: https://github.com/newrelic/newrelic-cli/compare/v0.106.9...v0.106.10
[v0.106.9]: https://github.com/newrelic/newrelic-cli/compare/v0.106.8...v0.106.9
[v0.106.8]: https://github.com/newrelic/newrelic-cli/compare/v0.106.7...v0.106.8
[v0.106.7]: https://github.com/newrelic/newrelic-cli/compare/v0.106.6...v0.106.7
[v0.106.6]: https://github.com/newrelic/newrelic-cli/compare/v0.106.5...v0.106.6
[v0.106.5]: https://github.com/newrelic/newrelic-cli/compare/v0.106.4...v0.106.5
[v0.106.4]: https://github.com/newrelic/newrelic-cli/compare/v0.106.3...v0.106.4
[v0.106.3]: https://github.com/newrelic/newrelic-cli/compare/v0.106.2...v0.106.3
[v0.106.2]: https://github.com/newrelic/newrelic-cli/compare/v0.106.1...v0.106.2
[v0.106.1]: https://github.com/newrelic/newrelic-cli/compare/v0.106.0...v0.106.1
[v0.106.0]: https://github.com/newrelic/newrelic-cli/compare/v0.105.2...v0.106.0
[v0.105.2]: https://github.com/newrelic/newrelic-cli/compare/v0.105.1...v0.105.2
[v0.105.1]: https://github.com/newrelic/newrelic-cli/compare/v0.105.0...v0.105.1
[v0.105.0]: https://github.com/newrelic/newrelic-cli/compare/v0.104.6...v0.105.0
[v0.104.6]: https://github.com/newrelic/newrelic-cli/compare/v0.104.5...v0.104.6
[v0.104.5]: https://github.com/newrelic/newrelic-cli/compare/v0.104.4...v0.104.5
[v0.104.4]: https://github.com/newrelic/newrelic-cli/compare/v0.104.3...v0.104.4
[v0.104.3]: https://github.com/newrelic/newrelic-cli/compare/v0.104.2...v0.104.3
[v0.104.2]: https://github.com/newrelic/newrelic-cli/compare/v0.104.1...v0.104.2
[v0.104.1]: https://github.com/newrelic/newrelic-cli/compare/v0.104.0...v0.104.1
[v0.104.0]: https://github.com/newrelic/newrelic-cli/compare/v0.103.3...v0.104.0
[v0.103.3]: https://github.com/newrelic/newrelic-cli/compare/v0.103.2...v0.103.3
[v0.103.2]: https://github.com/newrelic/newrelic-cli/compare/v0.103.1...v0.103.2
[v0.103.1]: https://github.com/newrelic/newrelic-cli/compare/v0.103.0...v0.103.1
[v0.103.0]: https://github.com/newrelic/newrelic-cli/compare/v0.102.0...v0.103.0
[v0.102.0]: https://github.com/newrelic/newrelic-cli/compare/v0.101.0...v0.102.0
[v0.101.0]: https://github.com/newrelic/newrelic-cli/compare/v0.100.6...v0.101.0
[v0.100.6]: https://github.com/newrelic/newrelic-cli/compare/v0.100.5...v0.100.6
[v0.100.5]: https://github.com/newrelic/newrelic-cli/compare/v0.100.4...v0.100.5
[v0.100.4]: https://github.com/newrelic/newrelic-cli/compare/v0.100.3...v0.100.4
[v0.100.3]: https://github.com/newrelic/newrelic-cli/compare/v0.100.2...v0.100.3
[v0.100.2]: https://github.com/newrelic/newrelic-cli/compare/v0.100.1...v0.100.2
[v0.100.1]: https://github.com/newrelic/newrelic-cli/compare/v0.100.0...v0.100.1
[v0.100.0]: https://github.com/newrelic/newrelic-cli/compare/v0.99.8...v0.100.0
[v0.99.8]: https://github.com/newrelic/newrelic-cli/compare/v0.99.7...v0.99.8
[v0.99.7]: https://github.com/newrelic/newrelic-cli/compare/v0.99.6...v0.99.7
[v0.99.6]: https://github.com/newrelic/newrelic-cli/compare/v0.99.5...v0.99.6
[v0.99.5]: https://github.com/newrelic/newrelic-cli/compare/v0.99.4...v0.99.5
[v0.99.4]: https://github.com/newrelic/newrelic-cli/compare/v0.99.3...v0.99.4
[v0.99.3]: https://github.com/newrelic/newrelic-cli/compare/v0.99.2...v0.99.3
[v0.99.2]: https://github.com/newrelic/newrelic-cli/compare/v0.99.1...v0.99.2
[v0.99.1]: https://github.com/newrelic/newrelic-cli/compare/v0.99.0...v0.99.1
[v0.99.0]: https://github.com/newrelic/newrelic-cli/compare/v0.98.4...v0.99.0
[v0.98.4]: https://github.com/newrelic/newrelic-cli/compare/v0.98.3...v0.98.4
[v0.98.3]: https://github.com/newrelic/newrelic-cli/compare/v0.98.2...v0.98.3
[v0.98.2]: https://github.com/newrelic/newrelic-cli/compare/v0.98.1...v0.98.2
[v0.98.1]: https://github.com/newrelic/newrelic-cli/compare/v0.98.0...v0.98.1
[v0.98.0]: https://github.com/newrelic/newrelic-cli/compare/v0.97.18...v0.98.0
[v0.97.18]: https://github.com/newrelic/newrelic-cli/compare/v0.97.17...v0.97.18
[v0.97.17]: https://github.com/newrelic/newrelic-cli/compare/v0.97.16...v0.97.17
[v0.97.16]: https://github.com/newrelic/newrelic-cli/compare/v0.97.15...v0.97.16
[v0.97.15]: https://github.com/newrelic/newrelic-cli/compare/v0.97.14...v0.97.15
[v0.97.14]: https://github.com/newrelic/newrelic-cli/compare/v0.97.13...v0.97.14
[v0.97.13]: https://github.com/newrelic/newrelic-cli/compare/v0.97.12...v0.97.13
[v0.97.12]: https://github.com/newrelic/newrelic-cli/compare/v0.97.11...v0.97.12
[v0.97.11]: https://github.com/newrelic/newrelic-cli/compare/v0.97.10...v0.97.11
[v0.97.10]: https://github.com/newrelic/newrelic-cli/compare/v0.97.9...v0.97.10
[v0.97.9]: https://github.com/newrelic/newrelic-cli/compare/v0.97.8...v0.97.9
[v0.97.8]: https://github.com/newrelic/newrelic-cli/compare/v0.97.7...v0.97.8
[v0.97.7]: https://github.com/newrelic/newrelic-cli/compare/v0.97.6...v0.97.7
[v0.97.6]: https://github.com/newrelic/newrelic-cli/compare/v0.97.5...v0.97.6
[v0.97.5]: https://github.com/newrelic/newrelic-cli/compare/v0.97.4...v0.97.5
[v0.97.4]: https://github.com/newrelic/newrelic-cli/compare/v0.97.3...v0.97.4
[v0.97.3]: https://github.com/newrelic/newrelic-cli/compare/v0.97.2...v0.97.3
[v0.97.2]: https://github.com/newrelic/newrelic-cli/compare/v0.97.1...v0.97.2
[v0.97.1]: https://github.com/newrelic/newrelic-cli/compare/v0.97.0...v0.97.1
[v0.97.0]: https://github.com/newrelic/newrelic-cli/compare/v0.96.3...v0.97.0
[v0.96.3]: https://github.com/newrelic/newrelic-cli/compare/v0.96.2...v0.96.3
[v0.96.2]: https://github.com/newrelic/newrelic-cli/compare/v0.96.1...v0.96.2
[v0.96.1]: https://github.com/newrelic/newrelic-cli/compare/v0.96.0...v0.96.1
[v0.96.0]: https://github.com/newrelic/newrelic-cli/compare/v0.95.0...v0.96.0
[v0.95.0]: https://github.com/newrelic/newrelic-cli/compare/v0.94.3...v0.95.0
[v0.94.3]: https://github.com/newrelic/newrelic-cli/compare/v0.94.2...v0.94.3
[v0.94.2]: https://github.com/newrelic/newrelic-cli/compare/v0.94.1...v0.94.2
[v0.94.1]: https://github.com/newrelic/newrelic-cli/compare/v0.94.0...v0.94.1
[v0.94.0]: https://github.com/newrelic/newrelic-cli/compare/v0.93.8...v0.94.0
[v0.93.8]: https://github.com/newrelic/newrelic-cli/compare/v0.93.7...v0.93.8
[v0.93.7]: https://github.com/newrelic/newrelic-cli/compare/v0.93.6...v0.93.7
[v0.93.6]: https://github.com/newrelic/newrelic-cli/compare/v0.93.5...v0.93.6
[v0.93.5]: https://github.com/newrelic/newrelic-cli/compare/v0.93.4...v0.93.5
[v0.93.4]: https://github.com/newrelic/newrelic-cli/compare/v0.93.3...v0.93.4
[v0.93.3]: https://github.com/newrelic/newrelic-cli/compare/v0.93.2...v0.93.3
[v0.93.2]: https://github.com/newrelic/newrelic-cli/compare/v0.93.1...v0.93.2
[v0.93.1]: https://github.com/newrelic/newrelic-cli/compare/v0.93.0...v0.93.1
[v0.93.0]: https://github.com/newrelic/newrelic-cli/compare/v0.92.1...v0.93.0
[v0.92.1]: https://github.com/newrelic/newrelic-cli/compare/v0.92.0...v0.92.1
[v0.92.0]: https://github.com/newrelic/newrelic-cli/compare/v0.91.1...v0.92.0
[v0.91.1]: https://github.com/newrelic/newrelic-cli/compare/v0.91.0...v0.91.1
[v0.91.0]: https://github.com/newrelic/newrelic-cli/compare/v0.90.0...v0.91.0
[v0.90.0]: https://github.com/newrelic/newrelic-cli/compare/v0.89.1...v0.90.0
[v0.89.1]: https://github.com/newrelic/newrelic-cli/compare/v0.89.0...v0.89.1
[v0.89.0]: https://github.com/newrelic/newrelic-cli/compare/v0.88.2...v0.89.0
[v0.88.2]: https://github.com/newrelic/newrelic-cli/compare/v0.88.1...v0.88.2
[v0.88.1]: https://github.com/newrelic/newrelic-cli/compare/v0.88.0...v0.88.1
[v0.88.0]: https://github.com/newrelic/newrelic-cli/compare/v0.87.1...v0.88.0
[v0.87.1]: https://github.com/newrelic/newrelic-cli/compare/v0.87.0...v0.87.1
[v0.87.0]: https://github.com/newrelic/newrelic-cli/compare/v0.86.2...v0.87.0
[v0.86.2]: https://github.com/newrelic/newrelic-cli/compare/v0.86.1...v0.86.2
[v0.86.1]: https://github.com/newrelic/newrelic-cli/compare/v0.86.0...v0.86.1
[v0.86.0]: https://github.com/newrelic/newrelic-cli/compare/v0.85.0...v0.86.0
[v0.85.0]: https://github.com/newrelic/newrelic-cli/compare/v0.84.2...v0.85.0
[v0.84.2]: https://github.com/newrelic/newrelic-cli/compare/v0.84.1...v0.84.2
[v0.84.1]: https://github.com/newrelic/newrelic-cli/compare/v0.84.0...v0.84.1
[v0.84.0]: https://github.com/newrelic/newrelic-cli/compare/v0.83.0...v0.84.0
[v0.83.0]: https://github.com/newrelic/newrelic-cli/compare/v0.82.1...v0.83.0
[v0.82.1]: https://github.com/newrelic/newrelic-cli/compare/v0.82.0...v0.82.1
[v0.82.0]: https://github.com/newrelic/newrelic-cli/compare/v0.81.0...v0.82.0
[v0.81.0]: https://github.com/newrelic/newrelic-cli/compare/v0.80.3...v0.81.0
[v0.80.3]: https://github.com/newrelic/newrelic-cli/compare/v0.80.2...v0.80.3
[v0.80.2]: https://github.com/newrelic/newrelic-cli/compare/v0.80.1...v0.80.2
[v0.80.1]: https://github.com/newrelic/newrelic-cli/compare/v0.80.0...v0.80.1
[v0.80.0]: https://github.com/newrelic/newrelic-cli/compare/v0.79.0...v0.80.0
[v0.79.0]: https://github.com/newrelic/newrelic-cli/compare/v0.78.17...v0.79.0
[v0.78.17]: https://github.com/newrelic/newrelic-cli/compare/v0.78.16...v0.78.17
[v0.78.16]: https://github.com/newrelic/newrelic-cli/compare/v0.78.15...v0.78.16
[v0.78.15]: https://github.com/newrelic/newrelic-cli/compare/v0.78.14...v0.78.15
[v0.78.14]: https://github.com/newrelic/newrelic-cli/compare/v0.78.13...v0.78.14
[v0.78.13]: https://github.com/newrelic/newrelic-cli/compare/v0.78.12...v0.78.13
[v0.78.12]: https://github.com/newrelic/newrelic-cli/compare/v0.78.11...v0.78.12
[v0.78.11]: https://github.com/newrelic/newrelic-cli/compare/v0.78.10...v0.78.11
[v0.78.10]: https://github.com/newrelic/newrelic-cli/compare/v0.78.9...v0.78.10
[v0.78.9]: https://github.com/newrelic/newrelic-cli/compare/v0.78.8...v0.78.9
[v0.78.8]: https://github.com/newrelic/newrelic-cli/compare/v0.78.7...v0.78.8
[v0.78.7]: https://github.com/newrelic/newrelic-cli/compare/v0.78.6...v0.78.7
[v0.78.6]: https://github.com/newrelic/newrelic-cli/compare/v0.78.5...v0.78.6
[v0.78.5]: https://github.com/newrelic/newrelic-cli/compare/v0.78.4...v0.78.5
[v0.78.4]: https://github.com/newrelic/newrelic-cli/compare/v0.78.3...v0.78.4
[v0.78.3]: https://github.com/newrelic/newrelic-cli/compare/v0.78.2...v0.78.3
[v0.78.2]: https://github.com/newrelic/newrelic-cli/compare/v0.78.1...v0.78.2
[v0.78.1]: https://github.com/newrelic/newrelic-cli/compare/v0.78.0...v0.78.1
[v0.78.0]: https://github.com/newrelic/newrelic-cli/compare/v0.77.0...v0.78.0
[v0.77.0]: https://github.com/newrelic/newrelic-cli/compare/v0.76.4...v0.77.0
[v0.76.4]: https://github.com/newrelic/newrelic-cli/compare/v0.76.3...v0.76.4
[v0.76.3]: https://github.com/newrelic/newrelic-cli/compare/v0.76.2...v0.76.3
[v0.76.2]: https://github.com/newrelic/newrelic-cli/compare/v0.76.1...v0.76.2
[v0.76.1]: https://github.com/newrelic/newrelic-cli/compare/v0.76.0...v0.76.1
[v0.76.0]: https://github.com/newrelic/newrelic-cli/compare/v0.75.2...v0.76.0
[v0.75.2]: https://github.com/newrelic/newrelic-cli/compare/v0.75.1...v0.75.2
[v0.75.1]: https://github.com/newrelic/newrelic-cli/compare/v0.75.0...v0.75.1
[v0.75.0]: https://github.com/newrelic/newrelic-cli/compare/v0.74.0...v0.75.0
[v0.74.0]: https://github.com/newrelic/newrelic-cli/compare/v0.73.6...v0.74.0
[v0.73.6]: https://github.com/newrelic/newrelic-cli/compare/v0.73.5...v0.73.6
[v0.73.5]: https://github.com/newrelic/newrelic-cli/compare/v0.73.4...v0.73.5
[v0.73.4]: https://github.com/newrelic/newrelic-cli/compare/v0.73.3...v0.73.4
[v0.73.3]: https://github.com/newrelic/newrelic-cli/compare/v0.73.2...v0.73.3
[v0.73.2]: https://github.com/newrelic/newrelic-cli/compare/v0.73.1...v0.73.2
[v0.73.1]: https://github.com/newrelic/newrelic-cli/compare/v0.73.0...v0.73.1
[v0.73.0]: https://github.com/newrelic/newrelic-cli/compare/v0.72.3...v0.73.0
[v0.72.3]: https://github.com/newrelic/newrelic-cli/compare/v0.72.2...v0.72.3
[v0.72.2]: https://github.com/newrelic/newrelic-cli/compare/v0.72.1...v0.72.2
[v0.72.1]: https://github.com/newrelic/newrelic-cli/compare/v0.72.0...v0.72.1
[v0.72.0]: https://github.com/newrelic/newrelic-cli/compare/v0.71.0...v0.72.0
[v0.71.0]: https://github.com/newrelic/newrelic-cli/compare/v0.70.0...v0.71.0
[v0.70.0]: https://github.com/newrelic/newrelic-cli/compare/v0.69.0...v0.70.0
[v0.69.0]: https://github.com/newrelic/newrelic-cli/compare/v0.68.25...v0.69.0
[v0.68.25]: https://github.com/newrelic/newrelic-cli/compare/v0.68.24...v0.68.25
[v0.68.24]: https://github.com/newrelic/newrelic-cli/compare/v0.68.23...v0.68.24
[v0.68.23]: https://github.com/newrelic/newrelic-cli/compare/v0.68.22...v0.68.23
[v0.68.22]: https://github.com/newrelic/newrelic-cli/compare/v0.68.21...v0.68.22
[v0.68.21]: https://github.com/newrelic/newrelic-cli/compare/v0.68.20...v0.68.21
[v0.68.20]: https://github.com/newrelic/newrelic-cli/compare/v0.68.19...v0.68.20
[v0.68.19]: https://github.com/newrelic/newrelic-cli/compare/v0.68.18...v0.68.19
[v0.68.18]: https://github.com/newrelic/newrelic-cli/compare/v0.68.17...v0.68.18
[v0.68.17]: https://github.com/newrelic/newrelic-cli/compare/v0.68.16...v0.68.17
[v0.68.16]: https://github.com/newrelic/newrelic-cli/compare/v0.68.15...v0.68.16
[v0.68.15]: https://github.com/newrelic/newrelic-cli/compare/v0.68.14...v0.68.15
[v0.68.14]: https://github.com/newrelic/newrelic-cli/compare/v0.68.13...v0.68.14
[v0.68.13]: https://github.com/newrelic/newrelic-cli/compare/v0.68.12...v0.68.13
[v0.68.12]: https://github.com/newrelic/newrelic-cli/compare/v0.68.11...v0.68.12
[v0.68.11]: https://github.com/newrelic/newrelic-cli/compare/v0.68.10...v0.68.11
[v0.68.10]: https://github.com/newrelic/newrelic-cli/compare/v0.68.9...v0.68.10
[v0.68.9]: https://github.com/newrelic/newrelic-cli/compare/v0.68.8...v0.68.9
[v0.68.8]: https://github.com/newrelic/newrelic-cli/compare/v0.68.7...v0.68.8
[v0.68.7]: https://github.com/newrelic/newrelic-cli/compare/v0.68.6...v0.68.7
[v0.68.6]: https://github.com/newrelic/newrelic-cli/compare/v0.68.5...v0.68.6
[v0.68.5]: https://github.com/newrelic/newrelic-cli/compare/v0.68.4...v0.68.5
[v0.68.4]: https://github.com/newrelic/newrelic-cli/compare/v0.68.3...v0.68.4
[v0.68.3]: https://github.com/newrelic/newrelic-cli/compare/v0.68.2...v0.68.3
[v0.68.2]: https://github.com/newrelic/newrelic-cli/compare/v0.68.1...v0.68.2
[v0.68.1]: https://github.com/newrelic/newrelic-cli/compare/v0.68.0...v0.68.1
[v0.68.0]: https://github.com/newrelic/newrelic-cli/compare/v0.67.27...v0.68.0
[v0.67.27]: https://github.com/newrelic/newrelic-cli/compare/v0.67.26...v0.67.27
[v0.67.26]: https://github.com/newrelic/newrelic-cli/compare/v0.67.25...v0.67.26
[v0.67.25]: https://github.com/newrelic/newrelic-cli/compare/v0.67.24...v0.67.25
[v0.67.24]: https://github.com/newrelic/newrelic-cli/compare/v0.67.23...v0.67.24
[v0.67.23]: https://github.com/newrelic/newrelic-cli/compare/v0.67.22...v0.67.23
[v0.67.22]: https://github.com/newrelic/newrelic-cli/compare/v0.67.21...v0.67.22
[v0.67.21]: https://github.com/newrelic/newrelic-cli/compare/v0.67.20...v0.67.21
[v0.67.20]: https://github.com/newrelic/newrelic-cli/compare/v0.67.19...v0.67.20
[v0.67.19]: https://github.com/newrelic/newrelic-cli/compare/v0.67.18...v0.67.19
[v0.67.18]: https://github.com/newrelic/newrelic-cli/compare/v0.67.17...v0.67.18
[v0.67.17]: https://github.com/newrelic/newrelic-cli/compare/v0.67.16...v0.67.17
[v0.67.16]: https://github.com/newrelic/newrelic-cli/compare/v0.67.15...v0.67.16
[v0.67.15]: https://github.com/newrelic/newrelic-cli/compare/v0.67.14...v0.67.15
[v0.67.14]: https://github.com/newrelic/newrelic-cli/compare/v0.67.13...v0.67.14
[v0.67.13]: https://github.com/newrelic/newrelic-cli/compare/v0.67.12...v0.67.13
[v0.67.12]: https://github.com/newrelic/newrelic-cli/compare/v0.67.11...v0.67.12
[v0.67.11]: https://github.com/newrelic/newrelic-cli/compare/v0.67.10...v0.67.11
[v0.67.10]: https://github.com/newrelic/newrelic-cli/compare/v0.67.9...v0.67.10
[v0.67.9]: https://github.com/newrelic/newrelic-cli/compare/v0.67.8...v0.67.9
[v0.67.8]: https://github.com/newrelic/newrelic-cli/compare/v0.67.7...v0.67.8
[v0.67.7]: https://github.com/newrelic/newrelic-cli/compare/v0.67.6...v0.67.7
[v0.67.6]: https://github.com/newrelic/newrelic-cli/compare/v0.67.5...v0.67.6
[v0.67.5]: https://github.com/newrelic/newrelic-cli/compare/v0.67.4...v0.67.5
[v0.67.4]: https://github.com/newrelic/newrelic-cli/compare/v0.67.3...v0.67.4
[v0.67.3]: https://github.com/newrelic/newrelic-cli/compare/v0.67.2...v0.67.3
[v0.67.2]: https://github.com/newrelic/newrelic-cli/compare/v0.67.1...v0.67.2
[v0.67.1]: https://github.com/newrelic/newrelic-cli/compare/v0.67.0...v0.67.1
[v0.67.0]: https://github.com/newrelic/newrelic-cli/compare/v0.66.2...v0.67.0
[v0.66.2]: https://github.com/newrelic/newrelic-cli/compare/v0.66.1...v0.66.2
[v0.66.1]: https://github.com/newrelic/newrelic-cli/compare/v0.66.0...v0.66.1
[v0.66.0]: https://github.com/newrelic/newrelic-cli/compare/v0.65.7...v0.66.0
[v0.65.7]: https://github.com/newrelic/newrelic-cli/compare/v0.65.6...v0.65.7
[v0.65.6]: https://github.com/newrelic/newrelic-cli/compare/v0.65.5...v0.65.6
[v0.65.5]: https://github.com/newrelic/newrelic-cli/compare/v0.65.4...v0.65.5
[v0.65.4]: https://github.com/newrelic/newrelic-cli/compare/v0.65.3...v0.65.4
[v0.65.3]: https://github.com/newrelic/newrelic-cli/compare/v0.65.2...v0.65.3
[v0.65.2]: https://github.com/newrelic/newrelic-cli/compare/v0.65.1...v0.65.2
[v0.65.1]: https://github.com/newrelic/newrelic-cli/compare/v0.65.0...v0.65.1
[v0.65.0]: https://github.com/newrelic/newrelic-cli/compare/v0.64.3...v0.65.0
[v0.64.3]: https://github.com/newrelic/newrelic-cli/compare/v0.64.2...v0.64.3
[v0.64.2]: https://github.com/newrelic/newrelic-cli/compare/v0.64.1...v0.64.2
[v0.64.1]: https://github.com/newrelic/newrelic-cli/compare/v0.64.0...v0.64.1
[v0.64.0]: https://github.com/newrelic/newrelic-cli/compare/v0.63.0...v0.64.0
[v0.63.0]: https://github.com/newrelic/newrelic-cli/compare/v0.62.7...v0.63.0
[v0.62.7]: https://github.com/newrelic/newrelic-cli/compare/v0.62.6...v0.62.7
[v0.62.6]: https://github.com/newrelic/newrelic-cli/compare/v0.62.5...v0.62.6
[v0.62.5]: https://github.com/newrelic/newrelic-cli/compare/v0.62.4...v0.62.5
[v0.62.4]: https://github.com/newrelic/newrelic-cli/compare/v0.62.3...v0.62.4
[v0.62.3]: https://github.com/newrelic/newrelic-cli/compare/v0.62.2...v0.62.3
[v0.62.2]: https://github.com/newrelic/newrelic-cli/compare/v0.62.1...v0.62.2
[v0.62.1]: https://github.com/newrelic/newrelic-cli/compare/v0.62.0...v0.62.1
[v0.62.0]: https://github.com/newrelic/newrelic-cli/compare/v0.61.4...v0.62.0
[v0.61.4]: https://github.com/newrelic/newrelic-cli/compare/v0.61.3...v0.61.4
[v0.61.3]: https://github.com/newrelic/newrelic-cli/compare/v0.61.2...v0.61.3
[v0.61.2]: https://github.com/newrelic/newrelic-cli/compare/v0.61.1...v0.61.2
[v0.61.1]: https://github.com/newrelic/newrelic-cli/compare/v0.61.0...v0.61.1
[v0.61.0]: https://github.com/newrelic/newrelic-cli/compare/v0.60.6...v0.61.0
[v0.60.6]: https://github.com/newrelic/newrelic-cli/compare/v0.60.5...v0.60.6
[v0.60.5]: https://github.com/newrelic/newrelic-cli/compare/v0.60.4...v0.60.5
[v0.60.4]: https://github.com/newrelic/newrelic-cli/compare/v0.60.3...v0.60.4
[v0.60.3]: https://github.com/newrelic/newrelic-cli/compare/v0.60.2...v0.60.3
[v0.60.2]: https://github.com/newrelic/newrelic-cli/compare/v0.60.1...v0.60.2
[v0.60.1]: https://github.com/newrelic/newrelic-cli/compare/v0.60.0...v0.60.1
[v0.60.0]: https://github.com/newrelic/newrelic-cli/compare/v0.59.1...v0.60.0
[v0.59.1]: https://github.com/newrelic/newrelic-cli/compare/v0.59.0...v0.59.1
[v0.59.0]: https://github.com/newrelic/newrelic-cli/compare/v0.58.0...v0.59.0
[v0.58.0]: https://github.com/newrelic/newrelic-cli/compare/v0.57.2...v0.58.0
[v0.57.2]: https://github.com/newrelic/newrelic-cli/compare/v0.57.1...v0.57.2
[v0.57.1]: https://github.com/newrelic/newrelic-cli/compare/v0.57.0...v0.57.1
[v0.57.0]: https://github.com/newrelic/newrelic-cli/compare/v0.56.1...v0.57.0
[v0.56.1]: https://github.com/newrelic/newrelic-cli/compare/v0.56.0...v0.56.1
[v0.56.0]: https://github.com/newrelic/newrelic-cli/compare/v0.55.8...v0.56.0
[v0.55.8]: https://github.com/newrelic/newrelic-cli/compare/v0.55.7...v0.55.8
[v0.55.7]: https://github.com/newrelic/newrelic-cli/compare/v0.55.6...v0.55.7
[v0.55.6]: https://github.com/newrelic/newrelic-cli/compare/v0.55.5...v0.55.6
[v0.55.5]: https://github.com/newrelic/newrelic-cli/compare/v0.55.4...v0.55.5
[v0.55.4]: https://github.com/newrelic/newrelic-cli/compare/v0.55.3...v0.55.4
[v0.55.3]: https://github.com/newrelic/newrelic-cli/compare/v0.55.2...v0.55.3
[v0.55.2]: https://github.com/newrelic/newrelic-cli/compare/v0.55.2-abc...v0.55.2
[v0.55.2-abc]: https://github.com/newrelic/newrelic-cli/compare/v0.55.1...v0.55.2-abc
[v0.55.1]: https://github.com/newrelic/newrelic-cli/compare/v0.55.0...v0.55.1
[v0.55.0]: https://github.com/newrelic/newrelic-cli/compare/v0.54.1...v0.55.0
[v0.54.1]: https://github.com/newrelic/newrelic-cli/compare/v0.54.0...v0.54.1
[v0.54.0]: https://github.com/newrelic/newrelic-cli/compare/v0.53.3...v0.54.0
[v0.53.3]: https://github.com/newrelic/newrelic-cli/compare/v0.53.2...v0.53.3
[v0.53.2]: https://github.com/newrelic/newrelic-cli/compare/v0.53.1...v0.53.2
[v0.53.1]: https://github.com/newrelic/newrelic-cli/compare/v0.53.0...v0.53.1
[v0.53.0]: https://github.com/newrelic/newrelic-cli/compare/v0.52.8...v0.53.0
[v0.52.8]: https://github.com/newrelic/newrelic-cli/compare/v0.52.7...v0.52.8
[v0.52.7]: https://github.com/newrelic/newrelic-cli/compare/v0.52.6...v0.52.7
[v0.52.6]: https://github.com/newrelic/newrelic-cli/compare/v0.52.5...v0.52.6
[v0.52.5]: https://github.com/newrelic/newrelic-cli/compare/v0.52.4...v0.52.5
[v0.52.4]: https://github.com/newrelic/newrelic-cli/compare/v0.52.3...v0.52.4
[v0.52.3]: https://github.com/newrelic/newrelic-cli/compare/v0.52.2...v0.52.3
[v0.52.2]: https://github.com/newrelic/newrelic-cli/compare/v0.52.1...v0.52.2
[v0.52.1]: https://github.com/newrelic/newrelic-cli/compare/v0.52.0...v0.52.1
[v0.52.0]: https://github.com/newrelic/newrelic-cli/compare/v0.51.4...v0.52.0
[v0.51.4]: https://github.com/newrelic/newrelic-cli/compare/v0.51.3...v0.51.4
[v0.51.3]: https://github.com/newrelic/newrelic-cli/compare/v0.51.2...v0.51.3
[v0.51.2]: https://github.com/newrelic/newrelic-cli/compare/v0.51.1...v0.51.2
[v0.51.1]: https://github.com/newrelic/newrelic-cli/compare/v0.51.0...v0.51.1
[v0.51.0]: https://github.com/newrelic/newrelic-cli/compare/v0.50.14...v0.51.0
[v0.50.14]: https://github.com/newrelic/newrelic-cli/compare/v0.50.13...v0.50.14
[v0.50.13]: https://github.com/newrelic/newrelic-cli/compare/v0.50.12...v0.50.13
[v0.50.12]: https://github.com/newrelic/newrelic-cli/compare/v0.50.11...v0.50.12
[v0.50.11]: https://github.com/newrelic/newrelic-cli/compare/v0.50.10...v0.50.11
[v0.50.10]: https://github.com/newrelic/newrelic-cli/compare/v0.50.9...v0.50.10
[v0.50.9]: https://github.com/newrelic/newrelic-cli/compare/v0.50.8...v0.50.9
[v0.50.8]: https://github.com/newrelic/newrelic-cli/compare/v0.50.7...v0.50.8
[v0.50.7]: https://github.com/newrelic/newrelic-cli/compare/v0.50.6...v0.50.7
[v0.50.6]: https://github.com/newrelic/newrelic-cli/compare/v0.50.5...v0.50.6
[v0.50.5]: https://github.com/newrelic/newrelic-cli/compare/v0.50.4...v0.50.5
[v0.50.4]: https://github.com/newrelic/newrelic-cli/compare/v0.50.3...v0.50.4
[v0.50.3]: https://github.com/newrelic/newrelic-cli/compare/v0.50.2...v0.50.3
[v0.50.2]: https://github.com/newrelic/newrelic-cli/compare/v0.50.1...v0.50.2
[v0.50.1]: https://github.com/newrelic/newrelic-cli/compare/v0.50.0...v0.50.1
[v0.50.0]: https://github.com/newrelic/newrelic-cli/compare/v0.49.13...v0.50.0
[v0.49.13]: https://github.com/newrelic/newrelic-cli/compare/v0.49.12...v0.49.13
[v0.49.12]: https://github.com/newrelic/newrelic-cli/compare/v0.49.11...v0.49.12
[v0.49.11]: https://github.com/newrelic/newrelic-cli/compare/v0.49.10...v0.49.11
[v0.49.10]: https://github.com/newrelic/newrelic-cli/compare/v0.49.9...v0.49.10
[v0.49.9]: https://github.com/newrelic/newrelic-cli/compare/v0.49.8...v0.49.9
[v0.49.8]: https://github.com/newrelic/newrelic-cli/compare/v0.49.7...v0.49.8
[v0.49.7]: https://github.com/newrelic/newrelic-cli/compare/v0.49.6...v0.49.7
[v0.49.6]: https://github.com/newrelic/newrelic-cli/compare/v0.49.5...v0.49.6
[v0.49.5]: https://github.com/newrelic/newrelic-cli/compare/v0.49.4...v0.49.5
[v0.49.4]: https://github.com/newrelic/newrelic-cli/compare/v0.49.3...v0.49.4
[v0.49.3]: https://github.com/newrelic/newrelic-cli/compare/v0.49.2...v0.49.3
[v0.49.2]: https://github.com/newrelic/newrelic-cli/compare/v0.49.1...v0.49.2
[v0.49.1]: https://github.com/newrelic/newrelic-cli/compare/v0.49.0...v0.49.1
[v0.49.0]: https://github.com/newrelic/newrelic-cli/compare/v0.48.2...v0.49.0
[v0.48.2]: https://github.com/newrelic/newrelic-cli/compare/v0.48.1...v0.48.2
[v0.48.1]: https://github.com/newrelic/newrelic-cli/compare/v0.48.0...v0.48.1
[v0.48.0]: https://github.com/newrelic/newrelic-cli/compare/v0.47.1...v0.48.0
[v0.47.1]: https://github.com/newrelic/newrelic-cli/compare/v0.47.0...v0.47.1
[v0.47.0]: https://github.com/newrelic/newrelic-cli/compare/v0.46.4...v0.47.0
[v0.46.4]: https://github.com/newrelic/newrelic-cli/compare/v0.46.3...v0.46.4
[v0.46.3]: https://github.com/newrelic/newrelic-cli/compare/v0.46.2...v0.46.3
[v0.46.2]: https://github.com/newrelic/newrelic-cli/compare/v0.46.1...v0.46.2
[v0.46.1]: https://github.com/newrelic/newrelic-cli/compare/v0.46.0...v0.46.1
[v0.46.0]: https://github.com/newrelic/newrelic-cli/compare/v0.45.2...v0.46.0
[v0.45.2]: https://github.com/newrelic/newrelic-cli/compare/v0.45.1...v0.45.2
[v0.45.1]: https://github.com/newrelic/newrelic-cli/compare/v0.45.0...v0.45.1
[v0.45.0]: https://github.com/newrelic/newrelic-cli/compare/v0.44.10...v0.45.0
[v0.44.10]: https://github.com/newrelic/newrelic-cli/compare/v0.44.9...v0.44.10
[v0.44.9]: https://github.com/newrelic/newrelic-cli/compare/v0.44.8...v0.44.9
[v0.44.8]: https://github.com/newrelic/newrelic-cli/compare/v0.44.7...v0.44.8
[v0.44.7]: https://github.com/newrelic/newrelic-cli/compare/v0.44.6...v0.44.7
[v0.44.6]: https://github.com/newrelic/newrelic-cli/compare/v0.44.5...v0.44.6
[v0.44.5]: https://github.com/newrelic/newrelic-cli/compare/v0.44.4...v0.44.5
[v0.44.4]: https://github.com/newrelic/newrelic-cli/compare/v0.44.3...v0.44.4
[v0.44.3]: https://github.com/newrelic/newrelic-cli/compare/v0.44.2...v0.44.3
[v0.44.2]: https://github.com/newrelic/newrelic-cli/compare/v0.44.1...v0.44.2
[v0.44.1]: https://github.com/newrelic/newrelic-cli/compare/v0.44.0...v0.44.1
[v0.44.0]: https://github.com/newrelic/newrelic-cli/compare/v0.43.5...v0.44.0
[v0.43.5]: https://github.com/newrelic/newrelic-cli/compare/v0.43.4...v0.43.5
[v0.43.4]: https://github.com/newrelic/newrelic-cli/compare/v0.43.3...v0.43.4
[v0.43.3]: https://github.com/newrelic/newrelic-cli/compare/v0.43.2...v0.43.3
[v0.43.2]: https://github.com/newrelic/newrelic-cli/compare/v0.43.1...v0.43.2
[v0.43.1]: https://github.com/newrelic/newrelic-cli/compare/v0.43.0...v0.43.1
[v0.43.0]: https://github.com/newrelic/newrelic-cli/compare/v0.42.2...v0.43.0
[v0.42.2]: https://github.com/newrelic/newrelic-cli/compare/v0.42.1...v0.42.2
[v0.42.1]: https://github.com/newrelic/newrelic-cli/compare/v0.42.0...v0.42.1
[v0.42.0]: https://github.com/newrelic/newrelic-cli/compare/v0.41.31...v0.42.0
[v0.41.31]: https://github.com/newrelic/newrelic-cli/compare/v0.41.30...v0.41.31
[v0.41.30]: https://github.com/newrelic/newrelic-cli/compare/v0.41.29...v0.41.30
[v0.41.29]: https://github.com/newrelic/newrelic-cli/compare/v0.41.28...v0.41.29
[v0.41.28]: https://github.com/newrelic/newrelic-cli/compare/v0.41.27...v0.41.28
[v0.41.27]: https://github.com/newrelic/newrelic-cli/compare/v0.41.26...v0.41.27
[v0.41.26]: https://github.com/newrelic/newrelic-cli/compare/v0.41.25...v0.41.26
[v0.41.25]: https://github.com/newrelic/newrelic-cli/compare/v0.41.24...v0.41.25
[v0.41.24]: https://github.com/newrelic/newrelic-cli/compare/v0.41.23...v0.41.24
[v0.41.23]: https://github.com/newrelic/newrelic-cli/compare/v0.41.22...v0.41.23
[v0.41.22]: https://github.com/newrelic/newrelic-cli/compare/v0.41.21...v0.41.22
[v0.41.21]: https://github.com/newrelic/newrelic-cli/compare/v0.41.20...v0.41.21
[v0.41.20]: https://github.com/newrelic/newrelic-cli/compare/v0.41.19...v0.41.20
[v0.41.19]: https://github.com/newrelic/newrelic-cli/compare/v0.41.18...v0.41.19
[v0.41.18]: https://github.com/newrelic/newrelic-cli/compare/v0.41.17...v0.41.18
[v0.41.17]: https://github.com/newrelic/newrelic-cli/compare/v0.41.16...v0.41.17
[v0.41.16]: https://github.com/newrelic/newrelic-cli/compare/v0.41.15...v0.41.16
[v0.41.15]: https://github.com/newrelic/newrelic-cli/compare/v0.41.14...v0.41.15
[v0.41.14]: https://github.com/newrelic/newrelic-cli/compare/v0.41.13...v0.41.14
[v0.41.13]: https://github.com/newrelic/newrelic-cli/compare/v0.41.12...v0.41.13
[v0.41.12]: https://github.com/newrelic/newrelic-cli/compare/v0.41.11...v0.41.12
[v0.41.11]: https://github.com/newrelic/newrelic-cli/compare/v0.41.10...v0.41.11
[v0.41.10]: https://github.com/newrelic/newrelic-cli/compare/v0.41.9...v0.41.10
[v0.41.9]: https://github.com/newrelic/newrelic-cli/compare/v0.41.8...v0.41.9
[v0.41.8]: https://github.com/newrelic/newrelic-cli/compare/v0.41.7...v0.41.8
[v0.41.7]: https://github.com/newrelic/newrelic-cli/compare/v0.41.6...v0.41.7
[v0.41.6]: https://github.com/newrelic/newrelic-cli/compare/v0.41.5...v0.41.6
[v0.41.5]: https://github.com/newrelic/newrelic-cli/compare/v0.41.4...v0.41.5
[v0.41.4]: https://github.com/newrelic/newrelic-cli/compare/v0.41.3...v0.41.4
[v0.41.3]: https://github.com/newrelic/newrelic-cli/compare/v0.41.2...v0.41.3
[v0.41.2]: https://github.com/newrelic/newrelic-cli/compare/v0.41.1...v0.41.2
[v0.41.1]: https://github.com/newrelic/newrelic-cli/compare/v0.41.0...v0.41.1
[v0.41.0]: https://github.com/newrelic/newrelic-cli/compare/v0.40.4...v0.41.0
[v0.40.4]: https://github.com/newrelic/newrelic-cli/compare/v0.40.3...v0.40.4
[v0.40.3]: https://github.com/newrelic/newrelic-cli/compare/v0.40.2...v0.40.3
[v0.40.2]: https://github.com/newrelic/newrelic-cli/compare/v0.40.1...v0.40.2
[v0.40.1]: https://github.com/newrelic/newrelic-cli/compare/v0.40.0...v0.40.1
[v0.40.0]: https://github.com/newrelic/newrelic-cli/compare/v0.39.2...v0.40.0
[v0.39.2]: https://github.com/newrelic/newrelic-cli/compare/v0.39.1...v0.39.2
[v0.39.1]: https://github.com/newrelic/newrelic-cli/compare/v0.39.0...v0.39.1
[v0.39.0]: https://github.com/newrelic/newrelic-cli/compare/v0.38.0...v0.39.0
[v0.38.0]: https://github.com/newrelic/newrelic-cli/compare/v0.37.19...v0.38.0
[v0.37.19]: https://github.com/newrelic/newrelic-cli/compare/v0.37.18...v0.37.19
[v0.37.18]: https://github.com/newrelic/newrelic-cli/compare/v0.37.17...v0.37.18
[v0.37.17]: https://github.com/newrelic/newrelic-cli/compare/v0.37.16...v0.37.17
[v0.37.16]: https://github.com/newrelic/newrelic-cli/compare/v0.37.15...v0.37.16
[v0.37.15]: https://github.com/newrelic/newrelic-cli/compare/v0.37.14...v0.37.15
[v0.37.14]: https://github.com/newrelic/newrelic-cli/compare/v0.37.13...v0.37.14
[v0.37.13]: https://github.com/newrelic/newrelic-cli/compare/v0.37.12...v0.37.13
[v0.37.12]: https://github.com/newrelic/newrelic-cli/compare/v0.37.11...v0.37.12
[v0.37.11]: https://github.com/newrelic/newrelic-cli/compare/v0.37.10...v0.37.11
[v0.37.10]: https://github.com/newrelic/newrelic-cli/compare/v0.37.9...v0.37.10
[v0.37.9]: https://github.com/newrelic/newrelic-cli/compare/v0.37.8...v0.37.9
[v0.37.8]: https://github.com/newrelic/newrelic-cli/compare/v0.37.7...v0.37.8
[v0.37.7]: https://github.com/newrelic/newrelic-cli/compare/v0.37.6...v0.37.7
[v0.37.6]: https://github.com/newrelic/newrelic-cli/compare/v0.37.5...v0.37.6
[v0.37.5]: https://github.com/newrelic/newrelic-cli/compare/v0.37.4...v0.37.5
[v0.37.4]: https://github.com/newrelic/newrelic-cli/compare/v0.37.3...v0.37.4
[v0.37.3]: https://github.com/newrelic/newrelic-cli/compare/v0.37.2...v0.37.3
[v0.37.2]: https://github.com/newrelic/newrelic-cli/compare/v0.37.1...v0.37.2
[v0.37.1]: https://github.com/newrelic/newrelic-cli/compare/v0.37.0...v0.37.1
[v0.37.0]: https://github.com/newrelic/newrelic-cli/compare/v0.36.30...v0.37.0
[v0.36.30]: https://github.com/newrelic/newrelic-cli/compare/v0.36.29...v0.36.30
[v0.36.29]: https://github.com/newrelic/newrelic-cli/compare/v0.36.28...v0.36.29
[v0.36.28]: https://github.com/newrelic/newrelic-cli/compare/v0.36.27...v0.36.28
[v0.36.27]: https://github.com/newrelic/newrelic-cli/compare/v0.36.26...v0.36.27
[v0.36.26]: https://github.com/newrelic/newrelic-cli/compare/v0.36.25...v0.36.26
[v0.36.25]: https://github.com/newrelic/newrelic-cli/compare/v0.36.24...v0.36.25
[v0.36.24]: https://github.com/newrelic/newrelic-cli/compare/v0.36.23...v0.36.24
[v0.36.23]: https://github.com/newrelic/newrelic-cli/compare/v0.36.22...v0.36.23
[v0.36.22]: https://github.com/newrelic/newrelic-cli/compare/v0.36.21...v0.36.22
[v0.36.21]: https://github.com/newrelic/newrelic-cli/compare/v0.36.20...v0.36.21
[v0.36.20]: https://github.com/newrelic/newrelic-cli/compare/v0.36.19...v0.36.20
[v0.36.19]: https://github.com/newrelic/newrelic-cli/compare/v0.36.18...v0.36.19
[v0.36.18]: https://github.com/newrelic/newrelic-cli/compare/v0.36.17...v0.36.18
[v0.36.17]: https://github.com/newrelic/newrelic-cli/compare/v0.36.16...v0.36.17
[v0.36.16]: https://github.com/newrelic/newrelic-cli/compare/v0.36.15...v0.36.16
[v0.36.15]: https://github.com/newrelic/newrelic-cli/compare/v0.36.14...v0.36.15
[v0.36.14]: https://github.com/newrelic/newrelic-cli/compare/v0.36.13...v0.36.14
[v0.36.13]: https://github.com/newrelic/newrelic-cli/compare/v0.36.12...v0.36.13
[v0.36.12]: https://github.com/newrelic/newrelic-cli/compare/v0.36.11...v0.36.12
[v0.36.11]: https://github.com/newrelic/newrelic-cli/compare/v0.36.10...v0.36.11
[v0.36.10]: https://github.com/newrelic/newrelic-cli/compare/v0.36.9...v0.36.10
[v0.36.9]: https://github.com/newrelic/newrelic-cli/compare/v0.36.8...v0.36.9
[v0.36.8]: https://github.com/newrelic/newrelic-cli/compare/v0.36.7...v0.36.8
[v0.36.7]: https://github.com/newrelic/newrelic-cli/compare/v0.36.6...v0.36.7
[v0.36.6]: https://github.com/newrelic/newrelic-cli/compare/v0.36.5...v0.36.6
[v0.36.5]: https://github.com/newrelic/newrelic-cli/compare/v0.36.4...v0.36.5
[v0.36.4]: https://github.com/newrelic/newrelic-cli/compare/v0.36.3...v0.36.4
[v0.36.3]: https://github.com/newrelic/newrelic-cli/compare/v0.36.2...v0.36.3
[v0.36.2]: https://github.com/newrelic/newrelic-cli/compare/v0.36.1...v0.36.2
[v0.36.1]: https://github.com/newrelic/newrelic-cli/compare/v0.36.0...v0.36.1
[v0.36.0]: https://github.com/newrelic/newrelic-cli/compare/v0.35.2...v0.36.0
[v0.35.2]: https://github.com/newrelic/newrelic-cli/compare/v0.35.1...v0.35.2
[v0.35.1]: https://github.com/newrelic/newrelic-cli/compare/v0.35.0...v0.35.1
[v0.35.0]: https://github.com/newrelic/newrelic-cli/compare/v0.34.39...v0.35.0
[v0.34.39]: https://github.com/newrelic/newrelic-cli/compare/v0.34.38...v0.34.39
[v0.34.38]: https://github.com/newrelic/newrelic-cli/compare/v0.34.37...v0.34.38
[v0.34.37]: https://github.com/newrelic/newrelic-cli/compare/v0.34.36...v0.34.37
[v0.34.36]: https://github.com/newrelic/newrelic-cli/compare/v0.34.35...v0.34.36
[v0.34.35]: https://github.com/newrelic/newrelic-cli/compare/v0.34.34...v0.34.35
[v0.34.34]: https://github.com/newrelic/newrelic-cli/compare/v0.34.33...v0.34.34
[v0.34.33]: https://github.com/newrelic/newrelic-cli/compare/v0.34.32...v0.34.33
[v0.34.32]: https://github.com/newrelic/newrelic-cli/compare/v0.34.31...v0.34.32
[v0.34.31]: https://github.com/newrelic/newrelic-cli/compare/v0.34.30...v0.34.31
[v0.34.30]: https://github.com/newrelic/newrelic-cli/compare/v0.34.29...v0.34.30
[v0.34.29]: https://github.com/newrelic/newrelic-cli/compare/v0.34.28...v0.34.29
[v0.34.28]: https://github.com/newrelic/newrelic-cli/compare/v0.34.27...v0.34.28
[v0.34.27]: https://github.com/newrelic/newrelic-cli/compare/v0.34.26...v0.34.27
[v0.34.26]: https://github.com/newrelic/newrelic-cli/compare/v0.34.25...v0.34.26
[v0.34.25]: https://github.com/newrelic/newrelic-cli/compare/v0.34.24...v0.34.25
[v0.34.24]: https://github.com/newrelic/newrelic-cli/compare/v0.34.23...v0.34.24
[v0.34.23]: https://github.com/newrelic/newrelic-cli/compare/v0.34.22...v0.34.23
[v0.34.22]: https://github.com/newrelic/newrelic-cli/compare/v0.34.21...v0.34.22
[v0.34.21]: https://github.com/newrelic/newrelic-cli/compare/v0.34.20...v0.34.21
[v0.34.20]: https://github.com/newrelic/newrelic-cli/compare/v0.34.19...v0.34.20
[v0.34.19]: https://github.com/newrelic/newrelic-cli/compare/v0.34.18...v0.34.19
[v0.34.18]: https://github.com/newrelic/newrelic-cli/compare/v0.34.17...v0.34.18
[v0.34.17]: https://github.com/newrelic/newrelic-cli/compare/v0.34.16...v0.34.17
[v0.34.16]: https://github.com/newrelic/newrelic-cli/compare/v0.34.15...v0.34.16
[v0.34.15]: https://github.com/newrelic/newrelic-cli/compare/v0.34.14...v0.34.15
[v0.34.14]: https://github.com/newrelic/newrelic-cli/compare/v0.34.13...v0.34.14
[v0.34.13]: https://github.com/newrelic/newrelic-cli/compare/v0.34.12...v0.34.13
[v0.34.12]: https://github.com/newrelic/newrelic-cli/compare/v0.34.11...v0.34.12
[v0.34.11]: https://github.com/newrelic/newrelic-cli/compare/v0.34.10...v0.34.11
[v0.34.10]: https://github.com/newrelic/newrelic-cli/compare/v0.34.9...v0.34.10
[v0.34.9]: https://github.com/newrelic/newrelic-cli/compare/v0.34.8...v0.34.9
[v0.34.8]: https://github.com/newrelic/newrelic-cli/compare/v0.34.7...v0.34.8
[v0.34.7]: https://github.com/newrelic/newrelic-cli/compare/v0.34.6...v0.34.7
[v0.34.6]: https://github.com/newrelic/newrelic-cli/compare/v0.34.5...v0.34.6
[v0.34.5]: https://github.com/newrelic/newrelic-cli/compare/v0.34.4...v0.34.5
[v0.34.4]: https://github.com/newrelic/newrelic-cli/compare/v0.34.3...v0.34.4
[v0.34.3]: https://github.com/newrelic/newrelic-cli/compare/v0.34.2...v0.34.3
[v0.34.2]: https://github.com/newrelic/newrelic-cli/compare/v0.34.1...v0.34.2
[v0.34.1]: https://github.com/newrelic/newrelic-cli/compare/v0.34.0...v0.34.1
[v0.34.0]: https://github.com/newrelic/newrelic-cli/compare/v0.33.1...v0.34.0
[v0.33.1]: https://github.com/newrelic/newrelic-cli/compare/v0.33.0...v0.33.1
[v0.33.0]: https://github.com/newrelic/newrelic-cli/compare/v0.32.6...v0.33.0
[v0.32.6]: https://github.com/newrelic/newrelic-cli/compare/v0.32.5...v0.32.6
[v0.32.5]: https://github.com/newrelic/newrelic-cli/compare/v0.32.4...v0.32.5
[v0.32.4]: https://github.com/newrelic/newrelic-cli/compare/v0.32.3...v0.32.4
[v0.32.3]: https://github.com/newrelic/newrelic-cli/compare/v0.32.2...v0.32.3
[v0.32.2]: https://github.com/newrelic/newrelic-cli/compare/v0.32.1...v0.32.2
[v0.32.1]: https://github.com/newrelic/newrelic-cli/compare/v0.32.0...v0.32.1
[v0.32.0]: https://github.com/newrelic/newrelic-cli/compare/v0.31.4...v0.32.0
[v0.31.4]: https://github.com/newrelic/newrelic-cli/compare/v0.31.3...v0.31.4
[v0.31.3]: https://github.com/newrelic/newrelic-cli/compare/v0.31.2...v0.31.3
[v0.31.2]: https://github.com/newrelic/newrelic-cli/compare/v0.31.1...v0.31.2
[v0.31.1]: https://github.com/newrelic/newrelic-cli/compare/v0.31.0...v0.31.1
[v0.31.0]: https://github.com/newrelic/newrelic-cli/compare/v0.30.5...v0.31.0
[v0.30.5]: https://github.com/newrelic/newrelic-cli/compare/v0.30.4...v0.30.5
[v0.30.4]: https://github.com/newrelic/newrelic-cli/compare/v0.30.3...v0.30.4
[v0.30.3]: https://github.com/newrelic/newrelic-cli/compare/v0.30.2...v0.30.3
[v0.30.2]: https://github.com/newrelic/newrelic-cli/compare/v0.30.1...v0.30.2
[v0.30.1]: https://github.com/newrelic/newrelic-cli/compare/v0.30.0...v0.30.1
[v0.30.0]: https://github.com/newrelic/newrelic-cli/compare/v0.29.5...v0.30.0
[v0.29.5]: https://github.com/newrelic/newrelic-cli/compare/v0.29.4...v0.29.5
[v0.29.4]: https://github.com/newrelic/newrelic-cli/compare/v0.29.3...v0.29.4
[v0.29.3]: https://github.com/newrelic/newrelic-cli/compare/v0.29.2...v0.29.3
[v0.29.2]: https://github.com/newrelic/newrelic-cli/compare/v0.29.1...v0.29.2
[v0.29.1]: https://github.com/newrelic/newrelic-cli/compare/v0.29.0...v0.29.1
[v0.29.0]: https://github.com/newrelic/newrelic-cli/compare/v0.28.14...v0.29.0
[v0.28.14]: https://github.com/newrelic/newrelic-cli/compare/v0.28.13...v0.28.14
[v0.28.13]: https://github.com/newrelic/newrelic-cli/compare/v0.28.12...v0.28.13
[v0.28.12]: https://github.com/newrelic/newrelic-cli/compare/v0.28.11...v0.28.12
[v0.28.11]: https://github.com/newrelic/newrelic-cli/compare/v0.28.10...v0.28.11
[v0.28.10]: https://github.com/newrelic/newrelic-cli/compare/v0.28.9...v0.28.10
[v0.28.9]: https://github.com/newrelic/newrelic-cli/compare/v0.28.8...v0.28.9
[v0.28.8]: https://github.com/newrelic/newrelic-cli/compare/v0.28.7...v0.28.8
[v0.28.7]: https://github.com/newrelic/newrelic-cli/compare/v0.28.6...v0.28.7
[v0.28.6]: https://github.com/newrelic/newrelic-cli/compare/v0.28.5...v0.28.6
[v0.28.5]: https://github.com/newrelic/newrelic-cli/compare/v0.28.4...v0.28.5
[v0.28.4]: https://github.com/newrelic/newrelic-cli/compare/v0.28.3...v0.28.4
[v0.28.3]: https://github.com/newrelic/newrelic-cli/compare/v0.28.2...v0.28.3
[v0.28.2]: https://github.com/newrelic/newrelic-cli/compare/v0.28.1...v0.28.2
[v0.28.1]: https://github.com/newrelic/newrelic-cli/compare/v0.28.0...v0.28.1
[v0.28.0]: https://github.com/newrelic/newrelic-cli/compare/v0.27.5...v0.28.0
[v0.27.5]: https://github.com/newrelic/newrelic-cli/compare/v0.27.4...v0.27.5
[v0.27.4]: https://github.com/newrelic/newrelic-cli/compare/v0.27.3...v0.27.4
[v0.27.3]: https://github.com/newrelic/newrelic-cli/compare/v0.27.2...v0.27.3
[v0.27.2]: https://github.com/newrelic/newrelic-cli/compare/v0.27.1...v0.27.2
[v0.27.1]: https://github.com/newrelic/newrelic-cli/compare/v0.27.0...v0.27.1
[v0.27.0]: https://github.com/newrelic/newrelic-cli/compare/v0.26.2...v0.27.0
[v0.26.2]: https://github.com/newrelic/newrelic-cli/compare/v0.26.1...v0.26.2
[v0.26.1]: https://github.com/newrelic/newrelic-cli/compare/v0.26.0...v0.26.1
[v0.26.0]: https://github.com/newrelic/newrelic-cli/compare/v0.25.0...v0.26.0
[v0.25.0]: https://github.com/newrelic/newrelic-cli/compare/v0.24.1...v0.25.0
[v0.24.1]: https://github.com/newrelic/newrelic-cli/compare/v0.24.0...v0.24.1
[v0.24.0]: https://github.com/newrelic/newrelic-cli/compare/v0.23.2...v0.24.0
[v0.23.2]: https://github.com/newrelic/newrelic-cli/compare/v0.23.1...v0.23.2
[v0.23.1]: https://github.com/newrelic/newrelic-cli/compare/v0.23.0...v0.23.1
[v0.23.0]: https://github.com/newrelic/newrelic-cli/compare/v0.22.0...v0.23.0
[v0.22.0]: https://github.com/newrelic/newrelic-cli/compare/v0.21.1...v0.22.0
[v0.21.1]: https://github.com/newrelic/newrelic-cli/compare/v0.21.0...v0.21.1
[v0.21.0]: https://github.com/newrelic/newrelic-cli/compare/v0.20.28...v0.21.0
[v0.20.28]: https://github.com/newrelic/newrelic-cli/compare/v0.20.7...v0.20.28
[v0.20.7]: https://github.com/newrelic/newrelic-cli/compare/v0.20.6...v0.20.7
[v0.20.6]: https://github.com/newrelic/newrelic-cli/compare/v0.20.5...v0.20.6
[v0.20.5]: https://github.com/newrelic/newrelic-cli/compare/v0.20.4...v0.20.5
[v0.20.4]: https://github.com/newrelic/newrelic-cli/compare/v0.20.3...v0.20.4
[v0.20.3]: https://github.com/newrelic/newrelic-cli/compare/v0.20.2...v0.20.3
[v0.20.2]: https://github.com/newrelic/newrelic-cli/compare/v0.20.1...v0.20.2
[v0.20.1]: https://github.com/newrelic/newrelic-cli/compare/v0.20.0...v0.20.1
[v0.20.0]: https://github.com/newrelic/newrelic-cli/compare/v0.19.2...v0.20.0
[v0.19.2]: https://github.com/newrelic/newrelic-cli/compare/v0.19.1...v0.19.2
[v0.19.1]: https://github.com/newrelic/newrelic-cli/compare/v0.19.0...v0.19.1
[v0.19.0]: https://github.com/newrelic/newrelic-cli/compare/v0.18.32...v0.19.0
[v0.18.32]: https://github.com/newrelic/newrelic-cli/compare/v0.18.31...v0.18.32
[v0.18.31]: https://github.com/newrelic/newrelic-cli/compare/v0.18.30...v0.18.31
[v0.18.30]: https://github.com/newrelic/newrelic-cli/compare/v0.18.29...v0.18.30
[v0.18.29]: https://github.com/newrelic/newrelic-cli/compare/v0.18.28...v0.18.29
[v0.18.28]: https://github.com/newrelic/newrelic-cli/compare/v0.18.27...v0.18.28
[v0.18.27]: https://github.com/newrelic/newrelic-cli/compare/v0.18.26...v0.18.27
[v0.18.26]: https://github.com/newrelic/newrelic-cli/compare/v0.18.25...v0.18.26
[v0.18.25]: https://github.com/newrelic/newrelic-cli/compare/v0.18.24...v0.18.25
[v0.18.24]: https://github.com/newrelic/newrelic-cli/compare/v0.18.23...v0.18.24
[v0.18.23]: https://github.com/newrelic/newrelic-cli/compare/v0.18.22...v0.18.23
[v0.18.22]: https://github.com/newrelic/newrelic-cli/compare/v0.18.21...v0.18.22
[v0.18.21]: https://github.com/newrelic/newrelic-cli/compare/v0.18.20...v0.18.21
[v0.18.20]: https://github.com/newrelic/newrelic-cli/compare/v0.18.19...v0.18.20
[v0.18.19]: https://github.com/newrelic/newrelic-cli/compare/v0.18.18...v0.18.19
[v0.18.18]: https://github.com/newrelic/newrelic-cli/compare/v0.18.17...v0.18.18
[v0.18.17]: https://github.com/newrelic/newrelic-cli/compare/v0.18.16...v0.18.17
[v0.18.16]: https://github.com/newrelic/newrelic-cli/compare/v0.18.15...v0.18.16
[v0.18.15]: https://github.com/newrelic/newrelic-cli/compare/v0.18.14...v0.18.15
[v0.18.14]: https://github.com/newrelic/newrelic-cli/compare/v0.18.13...v0.18.14
[v0.18.13]: https://github.com/newrelic/newrelic-cli/compare/v0.18.12...v0.18.13
[v0.18.12]: https://github.com/newrelic/newrelic-cli/compare/v0.18.11...v0.18.12
[v0.18.11]: https://github.com/newrelic/newrelic-cli/compare/v0.18.10...v0.18.11
[v0.18.10]: https://github.com/newrelic/newrelic-cli/compare/v0.18.9...v0.18.10
[v0.18.9]: https://github.com/newrelic/newrelic-cli/compare/v0.18.8...v0.18.9
[v0.18.8]: https://github.com/newrelic/newrelic-cli/compare/v0.18.7...v0.18.8
[v0.18.7]: https://github.com/newrelic/newrelic-cli/compare/v0.18.6...v0.18.7
[v0.18.6]: https://github.com/newrelic/newrelic-cli/compare/v0.18.5...v0.18.6
[v0.18.5]: https://github.com/newrelic/newrelic-cli/compare/v0.18.4...v0.18.5
[v0.18.4]: https://github.com/newrelic/newrelic-cli/compare/v0.18.3...v0.18.4
[v0.18.3]: https://github.com/newrelic/newrelic-cli/compare/v0.18.2...v0.18.3
[v0.18.2]: https://github.com/newrelic/newrelic-cli/compare/v0.18.1...v0.18.2
[v0.18.1]: https://github.com/newrelic/newrelic-cli/compare/v0.18.0...v0.18.1
[v0.18.0]: https://github.com/newrelic/newrelic-cli/compare/v0.17.1...v0.18.0
[v0.17.1]: https://github.com/newrelic/newrelic-cli/compare/v0.17.0...v0.17.1
[v0.17.0]: https://github.com/newrelic/newrelic-cli/compare/v0.16.0...v0.17.0
[v0.16.0]: https://github.com/newrelic/newrelic-cli/compare/v0.15.2...v0.16.0
[v0.15.2]: https://github.com/newrelic/newrelic-cli/compare/v0.15.1...v0.15.2
[v0.15.1]: https://github.com/newrelic/newrelic-cli/compare/v0.15.0...v0.15.1
[v0.15.0]: https://github.com/newrelic/newrelic-cli/compare/v0.14.1...v0.15.0
[v0.14.1]: https://github.com/newrelic/newrelic-cli/compare/v0.14.0...v0.14.1
[v0.14.0]: https://github.com/newrelic/newrelic-cli/compare/v0.13.0...v0.14.0
[v0.13.0]: https://github.com/newrelic/newrelic-cli/compare/v0.12.0...v0.13.0
[v0.12.0]: https://github.com/newrelic/newrelic-cli/compare/v0.11.0...v0.12.0
[v0.11.0]: https://github.com/newrelic/newrelic-cli/compare/v0.10.0...v0.11.0
[v0.10.0]: https://github.com/newrelic/newrelic-cli/compare/v0.9.0...v0.10.0
[v0.9.0]: https://github.com/newrelic/newrelic-cli/compare/v0.8.12...v0.9.0
[v0.8.12]: https://github.com/newrelic/newrelic-cli/compare/v0.8.11...v0.8.12
[v0.8.11]: https://github.com/newrelic/newrelic-cli/compare/v0.8.5...v0.8.11
[v0.8.5]: https://github.com/newrelic/newrelic-cli/compare/v0.8.4...v0.8.5
[v0.8.4]: https://github.com/newrelic/newrelic-cli/compare/v0.8.3...v0.8.4
[v0.8.3]: https://github.com/newrelic/newrelic-cli/compare/v0.8.2...v0.8.3
[v0.8.2]: https://github.com/newrelic/newrelic-cli/compare/v0.8.1...v0.8.2
[v0.8.1]: https://github.com/newrelic/newrelic-cli/compare/v0.8.0...v0.8.1
[v0.8.0]: https://github.com/newrelic/newrelic-cli/compare/v0.7.0...v0.8.0
[v0.7.0]: https://github.com/newrelic/newrelic-cli/compare/v0.6.2...v0.7.0
[v0.6.2]: https://github.com/newrelic/newrelic-cli/compare/v0.6.2-test...v0.6.2
[v0.6.2-test]: https://github.com/newrelic/newrelic-cli/compare/v0.6.1...v0.6.2-test
[v0.6.1]: https://github.com/newrelic/newrelic-cli/compare/v0.6.0...v0.6.1
[v0.6.0]: https://github.com/newrelic/newrelic-cli/compare/v0.5.0...v0.6.0
[v0.5.0]: https://github.com/newrelic/newrelic-cli/compare/v0.4.1...v0.5.0
[v0.4.1]: https://github.com/newrelic/newrelic-cli/compare/v0.4.0...v0.4.1
[v0.4.0]: https://github.com/newrelic/newrelic-cli/compare/v0.3.0...v0.4.0
[v0.3.0]: https://github.com/newrelic/newrelic-cli/compare/v0.2.3...v0.3.0
[v0.2.3]: https://github.com/newrelic/newrelic-cli/compare/v0.2.2...v0.2.3
[v0.2.2]: https://github.com/newrelic/newrelic-cli/compare/v0.2.1...v0.2.2
[v0.2.1]: https://github.com/newrelic/newrelic-cli/compare/v0.2.0...v0.2.1
[v0.2.0]: https://github.com/newrelic/newrelic-cli/compare/v0.1.0...v0.2.0
