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

- The "Guard" step of `release-publish.yml` stops the run before its first write if either S3 folder already has
  files.
- Every file in those folders is written with `aws s3api put-object --if-none-match '*'`, so S3 itself refuses to
  replace an existing object, even when two runs race, and the refusal fails the step.
- The files that change on every release (`currentVersion.txt`, `scripts/install.sh`, `scripts/install.ps1`) sit
  outside the version folders and are meant to be replaced. `release-publish.yml` writes them after the release
  artifacts, so `install.sh` never finds a pointer to a version whose tarballs are still being uploaded. The Windows
  installer (`NewRelicCLIInstaller.msi`) is uploaded by a later job, so until that job finishes the pointer names a
  version whose MSI is not there yet, and it stays that way if that job fails; the later job writes
  `currentVersion.txt` again after the MSI.

If a release job fails after it has written anything, do not re-run it: cut a new version. Never delete the tag of a
failed release: the next version is computed from the tags, and a deleted tag makes the next run reuse the same
version, which the Guard refuses.

What this does not stop: the rules above are in the workflow files, and a run always executes the workflow file of its
own commit. Re-running a run created before this change, or re-pushing an older tag, executes the older workflow, which
has no Guard and writes with plain `aws s3 cp`. Only the release role's permissions and the bucket stop that.
GitHub release assets cannot be replaced by an upload (GitHub answers 422 for an existing name), and Docker image tags
are replaced if goreleaser runs again.
