#!/usr/bin/env bash
#
# Authenticode-signs the Windows newrelic.exe in place.
#
# Called by goreleaser as a post-build hook (builds[].hooks.post in
# .goreleaser.yml) with the freshly built binary path and the build target.
# Because goreleaser archives, hashes, GPG-signs, publishes and writes the Scoop
# manifest only AFTER the build hooks have run, every one of those artifacts is
# derived from the signed bytes. Nothing has to be repaired after publishing.
#
# Usage: sign-windows.sh <binary-path> <build-target>
#   <build-target> is goreleaser's {{ .Target }}, e.g. windows_amd64_v1.
#   Non-Windows targets are ignored (exit 0).
#
# Environment:
#   WINDOWS_SIGN_PFX           path to the PKCS#12 code-signing certificate
#   WINDOWS_SIGN_PASSWORD      password of that certificate
#   WINDOWS_SIGN_REQUIRED      "1" = fail if no certificate is configured
#                              (set by the release workflow; unset for local and
#                              pull-request snapshot builds, which stay unsigned)
#   WINDOWS_SIGN_TIMESTAMP_URL RFC 3161 timestamp server
#                              (default http://timestamp.digicert.com;
#                              "none" disables timestamping, used by CI tests)

set -euo pipefail
set +x # never trace: the certificate password is in the environment

BIN="${1:?usage: sign-windows.sh <binary-path> <build-target>}"
TARGET="${2:?usage: sign-windows.sh <binary-path> <build-target>}"

case "${TARGET}" in
  windows*) ;;
  *) exit 0 ;;
esac

PFX="${WINDOWS_SIGN_PFX:-}"
if [ -z "${PFX}" ]; then
  if [ "${WINDOWS_SIGN_REQUIRED:-0}" = "1" ]; then
    echo "::error::WINDOWS_SIGN_REQUIRED=1 but WINDOWS_SIGN_PFX is not set; refusing to build an unsigned Windows binary" >&2
    exit 1
  fi
  echo "sign-windows: WINDOWS_SIGN_PFX not set; leaving ${BIN} unsigned (local or pull-request build)"
  exit 0
fi

[ -f "${PFX}" ] || { echo "::error::certificate not found: ${PFX}" >&2; exit 1; }
[ -f "${BIN}" ] || { echo "::error::binary not found: ${BIN}" >&2; exit 1; }
command -v osslsigncode >/dev/null || { echo "::error::osslsigncode is not installed" >&2; exit 1; }

TS_URL="${WINDOWS_SIGN_TIMESTAMP_URL:-http://timestamp.digicert.com}"
TS_ARGS=()
if [ "${TS_URL}" != "none" ]; then
  TS_ARGS=(-t "${TS_URL}")
fi

SIGNED="${BIN}.signed"
# osslsigncode refuses to overwrite an existing output file, so hand it a path
# inside a fresh directory rather than a pre-created mktemp file.
WORKDIR="$(mktemp -d)"
SIGDER="${WORKDIR}/signature.der"
trap 'rm -rf "${SIGNED}" "${WORKDIR}"' EXIT

# The timestamp server is a network dependency; retry transient failures but
# never fall back to an unsigned or untimestamped binary.
attempt=1
until osslsigncode sign -pkcs12 "${PFX}" -pass "${WINDOWS_SIGN_PASSWORD:-}" -h sha256 \
      ${TS_ARGS[@]+"${TS_ARGS[@]}"} -in "${BIN}" -out "${SIGNED}"; do
  if [ "${attempt}" -ge 3 ]; then
    echo "::error::osslsigncode failed after ${attempt} attempts" >&2
    exit 1
  fi
  attempt=$((attempt + 1))
  echo "sign-windows: signing failed, retrying (${attempt}/3)..." >&2
  sleep 5
done

# Prove an Authenticode signature is actually embedded before replacing the binary.
osslsigncode extract-signature -in "${SIGNED}" -out "${SIGDER}" >/dev/null
mv -f "${SIGNED}" "${BIN}"
echo "sign-windows: signed ${BIN}"
