#!/usr/bin/env bash
#
# Authenticode-signs the Windows newrelic.exe in place.
#
# Run by goreleaser as a post-build hook (builds[].hooks.post in .goreleaser.yml),
# so goreleaser archives, hashes, GPG-signs and publishes the signed exe.
#
# Usage: sign-windows.sh <binary-path> <goreleaser-target>   (e.g. windows_amd64_v1)
#
# Environment:
#   WINDOWS_SIGN_PFX       path to the PKCS#12 code-signing certificate
#   WINDOWS_SIGN_PASSWORD  password of that certificate
#   WINDOWS_SIGN_REQUIRED  "1" = fail when no certificate is configured (set by the
#                          release workflow so a release can never ship unsigned)
#
# Non-Windows targets are ignored. Without WINDOWS_SIGN_PFX (local and pull-request
# builds) the exe is left unsigned.

set -euo pipefail

BIN="${1:?usage: sign-windows.sh <binary-path> <goreleaser-target>}"
TARGET="${2:?usage: sign-windows.sh <binary-path> <goreleaser-target>}"

case "${TARGET}" in
  windows*) ;;
  *) exit 0 ;;
esac

if [ -z "${WINDOWS_SIGN_PFX:-}" ]; then
  if [ "${WINDOWS_SIGN_REQUIRED:-}" = "1" ]; then
    echo "WINDOWS_SIGN_REQUIRED=1 but WINDOWS_SIGN_PFX is not set" >&2
    exit 1
  fi
  echo "sign-windows: WINDOWS_SIGN_PFX not set, leaving ${BIN} unsigned"
  exit 0
fi

# osslsigncode will not overwrite its output file, so sign to a new name and move it into place.
rm -f "${BIN}.signed"
osslsigncode sign -pkcs12 "${WINDOWS_SIGN_PFX}" -pass "${WINDOWS_SIGN_PASSWORD:?WINDOWS_SIGN_PASSWORD is not set}" \
  -h sha256 -t http://timestamp.digicert.com \
  -in "${BIN}" -out "${BIN}.signed"
mv -f "${BIN}.signed" "${BIN}"
echo "sign-windows: signed ${BIN}"
