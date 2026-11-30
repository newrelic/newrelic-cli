#!/usr/bin/env bash
#
# Verifies that every Windows artifact goreleaser produced is derived from the
# same, correctly packaged, Authenticode-signed binary:
#
#   1. the zip has newrelic.exe at its root together with LICENSE and README.md
#      (not a nested dist/... path)
#   2. newrelic.exe inside the zip carries an Authenticode signature and is
#      byte-identical to the binary goreleaser built in dist/
#   3. the Windows line of newrelic-cli_<version>_checksums.txt equals sha256(zip)
#   4. the Scoop manifest hash equals sha256(zip) and its bin is newrelic.exe
#   5. every detached GPG signature present (zip .sig, checksums .sig) verifies
#
# Usage: verify-windows-release.sh [dist-dir]   (default: dist)
#
# Environment:
#   REQUIRE_SIGNED  1 (default) = fail if the exe is not Authenticode-signed;
#                   0 = skip that check (unsigned local builds)
#   REQUIRE_SCOOP   1 = fail if dist/scoop/newrelic-cli.json is missing;
#                   unset/0 = warn and skip (goreleaser may not keep it after a
#                   real release)

set -uo pipefail

DIST="${1:-dist}"
REQUIRE_SIGNED="${REQUIRE_SIGNED:-1}"
REQUIRE_SCOOP="${REQUIRE_SCOOP:-0}"
FAILED=0
TMP="$(mktemp -d)"
trap 'rm -rf "${TMP}"' EXIT

pass() { echo "PASS  $*"; }
fail() { echo "FAIL  $*"; FAILED=1; }
warn() { echo "WARN  $*"; }

shopt -s nullglob
zips=("${DIST}"/newrelic-cli_*_Windows_x86_64.zip)
if [ "${#zips[@]}" -ne 1 ]; then
  echo "FAIL  expected exactly one ${DIST}/newrelic-cli_*_Windows_x86_64.zip, found ${#zips[@]}"
  exit 1
fi
ZIP="${zips[0]}"
ZIP_NAME="$(basename "${ZIP}")"
ZIP_SHA="$(sha256sum "${ZIP}" | awk '{print $1}')"
echo "Verifying ${ZIP_NAME} (sha256 ${ZIP_SHA})"

# 1. zip layout
entries="$(unzip -Z1 "${ZIP}")"
for want in newrelic.exe LICENSE README.md; do
  if printf '%s\n' "${entries}" | grep -qx "${want}"; then
    pass "zip contains ${want} at its root"
  else
    fail "zip does not contain ${want} at its root"
  fi
done
if printf '%s\n' "${entries}" | grep -q '^dist/'; then
  fail "zip contains nested dist/ paths: $(printf '%s\n' "${entries}" | grep '^dist/' | head -3 | tr '\n' ' ')"
fi

# 2. signature and identity of the exe
unzip -p "${ZIP}" newrelic.exe >"${TMP}/newrelic.exe" 2>/dev/null || fail "could not extract newrelic.exe from the zip"
if [ "${REQUIRE_SIGNED}" = "1" ]; then
  if ! command -v osslsigncode >/dev/null; then
    fail "osslsigncode is not installed; cannot check the Authenticode signature"
  elif osslsigncode extract-signature -in "${TMP}/newrelic.exe" -out "${TMP}/sig.der" >/dev/null 2>&1; then
    pass "newrelic.exe in the zip carries an Authenticode signature"
  else
    fail "newrelic.exe in the zip is NOT Authenticode-signed"
  fi
else
  warn "REQUIRE_SIGNED=0: Authenticode signature not checked"
fi
BUILT=("${DIST}"/newrelic_windows_amd64_v1/newrelic.exe)
if [ "${#BUILT[@]}" -eq 1 ]; then
  if [ "$(sha256sum "${BUILT[0]}" | awk '{print $1}')" = "$(sha256sum "${TMP}/newrelic.exe" | awk '{print $1}')" ]; then
    pass "zip exe is byte-identical to the binary built in dist/"
  else
    fail "zip exe differs from ${BUILT[0]}"
  fi
fi

# 3. checksums file
sums=("${DIST}"/newrelic-cli_*_checksums.txt)
if [ "${#sums[@]}" -eq 1 ]; then
  want="$(grep -E "[[:space:]]${ZIP_NAME}\$" "${sums[0]}" | awk '{print $1}' | head -1)"
  if [ "${want}" = "${ZIP_SHA}" ]; then
    pass "checksums.txt line for the zip equals sha256(zip)"
  else
    fail "checksums.txt has '${want:-<none>}' for ${ZIP_NAME}, zip is ${ZIP_SHA}"
  fi
else
  fail "expected one newrelic-cli_*_checksums.txt in ${DIST}, found ${#sums[@]}"
fi

# 4. Scoop manifest
MANIFEST="${DIST}/scoop/newrelic-cli.json"
if [ -f "${MANIFEST}" ]; then
  mhash="$(jq -r '.architecture["64bit"].hash' "${MANIFEST}")"
  murl="$(jq -r '.architecture["64bit"].url' "${MANIFEST}")"
  if [ "${mhash}" = "${ZIP_SHA}" ]; then
    pass "Scoop manifest hash equals sha256(zip)"
  else
    fail "Scoop manifest hash ${mhash} != sha256(zip) ${ZIP_SHA}"
  fi
  case "${murl}" in
    */"${ZIP_NAME}") pass "Scoop manifest url points at ${ZIP_NAME}" ;;
    *) fail "Scoop manifest url '${murl}' does not end with ${ZIP_NAME}" ;;
  esac
  if jq -e '.architecture["64bit"].bin | index("newrelic.exe")' "${MANIFEST}" >/dev/null; then
    pass "Scoop manifest bin is newrelic.exe (matches the zip root)"
  else
    fail "Scoop manifest bin does not list newrelic.exe"
  fi
elif [ "${REQUIRE_SCOOP}" = "1" ]; then
  fail "${MANIFEST} not found"
else
  warn "${MANIFEST} not found; Scoop manifest not checked"
fi

# 5. detached GPG signatures (present only when goreleaser signed them)
for f in "${ZIP}" "${sums[@]:-}"; do
  [ -n "${f}" ] && [ -f "${f}.sig" ] || continue
  if command -v gpg >/dev/null && gpg --verify "${f}.sig" "${f}" >/dev/null 2>&1; then
    pass "GPG signature verifies for $(basename "${f}")"
  else
    fail "GPG signature does not verify for $(basename "${f}")"
  fi
done

if [ "${FAILED}" -ne 0 ]; then
  echo "Windows release verification FAILED"
  exit 1
fi
echo "Windows release verification passed"
