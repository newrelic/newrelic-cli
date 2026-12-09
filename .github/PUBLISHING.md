# Inventory Published and Ownership

All assets published from this repository and from `newrelic/open-install-library` are
owned by Team Virtuoso (`@newrelic/virtuoso`), which is accountable for every published
artifact, its integrity, and its publish path.

---

## New Relic CLI

| Asset | Destinations |
|-------|-------------|
| `newrelic-linux-amd64.tar.gz` and other Linux tarballs | S3 (`nr-downloads-main/install/newrelic-cli/`), GitHub Releases |
| `newrelic-darwin-amd64.tar.gz` and other macOS tarballs | S3, GitHub Releases, Homebrew (`newrelic/newrelic-cli`) |
| `NewRelicCLIInstaller.msi` (Windows installer) | S3, GitHub Releases, Chocolatey (`newrelic-cli`) |
| `newrelic-cli_<version>_Windows_x86_64.zip` (contains the Authenticode-signed `newrelic.exe`) | S3, GitHub Releases, Scoop (`newrelic-cli.json` in this repository) |
| `newrelic-cli_linux_amd64.deb` and other DEB packages | S3, GitHub Releases |
| `newrelic-cli_linux_amd64.rpm` and other RPM packages | S3, GitHub Releases |
| Docker image `newrelic/cli` | Docker Hub |
| `install.sh` (Linux/macOS installer script) | S3 (`nr-downloads-main/install/newrelic-cli/scripts/install.sh`) |
| `install.ps1` (Windows installer script) | S3 (`nr-downloads-main/install/newrelic-cli/scripts/install.ps1`) |
| `checksums.txt` | S3, GitHub Releases |
| `checksums.txt.sig` (GPG signature, key `4F9A9B5B96EC30B9`) | S3, GitHub Releases |
| `NewRelicCLIInstaller.msi.sha256` | S3, GitHub Releases |

`newrelic.exe` is Authenticode-signed inside goreleaser (`scripts/sign-windows.sh`, a post-build hook),
before goreleaser creates the zip, `checksums.txt` and the `.sig` files, publishes the release and writes
the Scoop manifest. All of them therefore describe the signed exe; the exe and the zip are not signed,
repacked or replaced after goreleaser has run.

---

## Open Install Library

| Asset | Destinations |
|-------|-------------|
| `recipes.zip` | S3 (`nr-downloads-main/install/open-install-library/`), GitHub Releases |
| `recipes.zip.sha256` | S3, GitHub Releases |

The CLI build (`make recipes`, `build/recipes.mk`) downloads `recipes.zip` from S3 but checks
it against the `recipes.zip.sha256` published on the open-install-library GitHub Release for
the same version, and fails if that file is missing or does not match.

---

## Access Control

Write access to all S3 paths and GitHub Release assets is restricted to the release
workflow via GitHub OIDC (short-lived role assumption — no long-lived AWS credentials).
The release workflow is gated to the `production` GitHub Environment, which requires
approval from a named reviewer before any release job proceeds.

`CODEOWNERS` (`.github/CODEOWNERS`) ensures that any PR touching release-critical paths
requires review from `@newrelic/virtuoso`.

---

## If a release fails part-way

A release writes its files into S3 folders named after its tag (`install/newrelic-cli/<tag>/` and, when
open-install-library is included, `install/open-install-library/<tag>/`). A version is published once:

- `release-publish.yml` stops before its first upload if either folder already holds files.
- The uploads into those folders use `aws s3 cp --no-overwrite`, so S3 itself refuses to replace a file that is
  already there.

If a publish fails after it has uploaded something, do not re-run it. Cut a new version. The files that change on
every release (`currentVersion.txt`, `scripts/install.sh`, `scripts/install.ps1`) sit outside the version folders
and are meant to be replaced.
