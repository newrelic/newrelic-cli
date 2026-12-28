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
| Docker image `newrelic/newrelic-cli` | Docker Hub |
| `install.sh` (Linux/macOS installer script) | S3 (`nr-downloads-main/install/newrelic-cli/install.sh`) |
| `install.ps1` (Windows installer script) | S3 (`nr-downloads-main/install/newrelic-cli/install.ps1`) |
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

- The "Guard" step of `release-publish.yml` stops the run before its first write if either folder already has files.
- Every file in those folders is written with `aws s3api put-object --if-none-match '*'`, so S3 refuses to replace an
  existing object, even when two runs race, and the refusal fails the step.
- The files that change on every release (`currentVersion.txt`, `scripts/install.sh`, `scripts/install.ps1`) sit outside
  the version folders and are replaced on purpose. The CLI `currentVersion.txt` is written once, by `release-publish.yml`,
  right after the S3 artifacts are uploaded and read back, and by no other step, so it never names a version whose
  artifacts are missing. The Windows installer is uploaded by the later jobs.

If a release job fails after it has written anything, do not re-run it: cut a new version. Never delete the tag of a
failed release: the next version is computed from the tags, and a deleted tag makes the next run reuse the same version,
which the Guard refuses.

The rollback steps of `release-orchestrate.yml` do not run once the push of the CLI tag has started. If "Release CLI: Push
Tag" fails, first check on GitHub whether the tag exists. If it does, a publish run is in progress: do not delete the tag.
If it does not, revert the CHANGELOG commit on `main` and delete the OIL tag and release that the run created.

These rules apply to releases cut from the commit that introduced them.
