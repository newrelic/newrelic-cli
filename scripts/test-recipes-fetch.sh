#!/usr/bin/env bash
#
# Offline test: `make recipes-fetch` (build/recipes.mk) must fail closed.
#
# recipes.zip is embedded into the CLI binary. The build must refuse to embed it unless the zip
# matches the SHA-256 published on the open-install-library GitHub Release for the same version.
# This script runs the real build/recipes.mk against a stand-in `curl` that serves local fixtures
# by URL, so it needs no network and never contacts S3 or GitHub. It checks that every way of
# going wrong ends in a non-zero exit with nothing left in the embedded directory.
#
# Usage: scripts/test-recipes-fetch.sh
#   RECIPES_MK=<file>  run the test against another copy of recipes.mk (used to check that the
#                      test itself fails when the build is weakened)
#
set -u

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
RECIPES_MK=${RECIPES_MK:-$ROOT/build/recipes.mk}
MAKE_BIN=${MAKE:-make}

WORK=$(mktemp -d "${TMPDIR:-/tmp}/recipes-fetch-test.XXXXXX") || exit 1
trap 'rm -rf -- "$WORK"' EXIT

S3_POINTER_URL=https://s3.us-east-1.amazonaws.com/nr-downloads-main/install/open-install-library/currentVersion.txt
VERSION=v9.9.9
S3_ZIP_URL=https://s3.us-east-1.amazonaws.com/nr-downloads-main/install/open-install-library/$VERSION/recipes.zip
GITHUB_SHA_URL=https://github.com/newrelic/open-install-library/releases/download/$VERSION/recipes.zip.sha256

for tool in zip unzip awk; do
  command -v "$tool" >/dev/null || { echo "missing tool: $tool" >&2; exit 2; }
done

# --- stand-ins first on PATH -------------------------------------------------------------------

mkdir -p "$WORK/bin"

# curl: serves a local file for the three URLs recipes.mk uses and refuses anything else, so a
# changed host or path in recipes.mk fails the test instead of silently going elsewhere. Every
# request is appended to $CURL_LOG. A fixture of FAIL makes the request fail the way `curl -f` does.
cat > "$WORK/bin/curl" <<'STUB'
#!/usr/bin/env bash
out=""; url=""
while [ $# -gt 0 ]; do
  case "$1" in
    -o) out="$2"; shift 2 ;;
    --connect-timeout|--max-time|--retry) shift 2 ;;
    -*) shift ;;
    *) url="$1"; shift ;;
  esac
done
echo "$url" >> "$CURL_LOG"
case "$url" in
  https://s3.us-east-1.amazonaws.com/nr-downloads-main/install/open-install-library/currentVersion.txt) src=$STUB_POINTER ;;
  https://s3.us-east-1.amazonaws.com/nr-downloads-main/install/open-install-library/*/recipes.zip) src=$STUB_ZIP ;;
  https://github.com/newrelic/open-install-library/releases/download/*/recipes.zip.sha256) src=$STUB_SHA ;;
  *) echo "stub curl: unexpected URL $url" >&2; exit 99 ;;
esac
if [ "$src" = UNREACHABLE ]; then echo "curl: (7) Failed to connect" >&2; exit 7; fi
if [ "$src" = FAIL ]; then echo "curl: (22) The requested URL returned error: 404" >&2; exit 22; fi
if [ -n "$out" ]; then cp "$src" "$out"; else cat "$src"; fi
STUB
chmod +x "$WORK/bin/curl"

# sha256sum: only for machines that do not have it (macOS).
if ! command -v sha256sum >/dev/null; then
  printf '#!/bin/sh\nexec shasum -a 256 "$@"\n' > "$WORK/bin/sha256sum"
  chmod +x "$WORK/bin/sha256sum"
fi
PATH="$WORK/bin:$PATH"

# A tiny makefile that includes the real fragment, so the test needs neither git nor Go.
cat > "$WORK/Makefile" <<EOF
PROJECT_NAME := recipes-fetch-test
include $RECIPES_MK
EOF

# --- fixtures and helpers ---------------------------------------------------------------------

pass=0; fail=0
ok()  { pass=$((pass + 1)); echo "  PASS  $1"; }
bad() { fail=$((fail + 1)); echo "  FAIL  $1"; [ -s "$D/out" ] && sed 's/^/        | /' "$D/out" | tail -8; }

hash_of() { sha256sum "$1" | awk '{print $1}'; }

# new_case NAME: a fresh directory with an empty embedded dir and a good zip + matching hash file.
new_case() {
  D="$WORK/$1"; mkdir -p "$D/embedded" "$D/src/recipes"
  touch "$D/embedded/.keep"
  echo "name: test-recipe" > "$D/src/recipes/core.yml"
  (cd "$D/src" && zip -q -r "$D/good.zip" recipes)
  echo "$(hash_of "$D/good.zip")  recipes.zip" > "$D/good.sha256"
  echo "$VERSION" > "$D/pointer"
  POINTER=$D/pointer; ZIP=$D/good.zip; SHA=$D/good.sha256
}

# run_fetch: runs `make recipes-fetch` with the stand-in curl; sets RC and writes $D/out.
run_fetch() {
  : > "$D/curl.log"
  env -u MAKEFLAGS -u MAKELEVEL -u MFLAGS \
    CURL_LOG="$D/curl.log" STUB_POINTER="$POINTER" STUB_ZIP="$ZIP" STUB_SHA="$SHA" \
    "$MAKE_BIN" -f "$WORK/Makefile" recipes-fetch EMBEDDED_RECIPES_PATH="$D/embedded" > "$D/out" 2>&1
  RC=$?
}

left_over() { find "$D/embedded" -mindepth 1 ! -name .keep | sed "s#$D/embedded/##" | tr '\n' ' '; }
requests()  { wc -l < "$D/curl.log" | tr -d ' '; }

# expect_closed NAME REASON REQUESTS: non-zero exit, REASON in the output, exactly REQUESTS curl
# calls, nothing left in the embedded directory. The reason keeps a test from passing because of
# some unrelated error.
expect_closed() {
  local name=$1 reason=$2 reqs=$3 left; left=$(left_over)
  if [ "$RC" -eq 0 ]; then bad "$name: exited 0, expected a failure"; return; fi
  if ! grep -q -- "$reason" "$D/out"; then bad "$name: failed, but not for the expected reason ($reason)"; return; fi
  if [ "$(requests)" != "$reqs" ]; then bad "$name: $(requests) requests, expected $reqs: $(tr '\n' ' ' < "$D/curl.log")"; return; fi
  if [ -n "$left" ]; then bad "$name: left in the embedded directory: $left"; return; fi
  ok "$name"
}

# --- cases ------------------------------------------------------------------------------------

echo "== good input =="
new_case good; run_fetch
if [ "$RC" -eq 0 ] && [ -f "$D/embedded/recipes.zip" ] && [ -f "$D/embedded/recipes/core.yml" ] && [ ! -e "$D/embedded/recipes.zip.sha256" ]; then
  ok "matching hash: exit 0, recipes extracted, hash file removed"
else bad "good: rc=$RC, left: $(left_over)"; fi
want=$(printf '%s\n%s\n%s' "$S3_POINTER_URL" "$S3_ZIP_URL" "$GITHUB_SHA_URL")
if [ "$(cat "$D/curl.log")" = "$want" ]; then
  ok "requests: pointer once (S3), zip from S3 for that version, hash from the GitHub Release for that version"
else bad "good: unexpected requests: $(tr '\n' ' ' < "$D/curl.log")"; fi

echo "== hash does not match =="
new_case corrupted; cp "$ZIP" "$D/bad.zip"; printf 'tampered' >> "$D/bad.zip"; ZIP=$D/bad.zip; run_fetch
expect_closed "corrupted recipes.zip (valid hash file for the original)" "SHA-256 mismatch" 3
new_case wronghash; echo "$(printf 'something else' | sha256sum | awk '{print $1}')  recipes.zip" > "$D/other.sha256"; SHA=$D/other.sha256; run_fetch
expect_closed "hash file names a different file's hash" "SHA-256 mismatch" 3
new_case emptyhash; : > "$D/empty.sha256"; SHA=$D/empty.sha256; run_fetch
expect_closed "empty hash file" "SHA-256 mismatch" 3
new_case garbage; echo "not-a-hash" > "$D/garbage.sha256"; SHA=$D/garbage.sha256; run_fetch
expect_closed "hash file is not a hash" "SHA-256 mismatch" 3

echo "== hash unavailable =="
new_case nohash; SHA=FAIL; run_fetch
expect_closed "recipes.zip.sha256 not available (the zip had downloaded)" "refusing to embed unverified recipes" 3

echo "== zip unavailable =="
new_case nozip; ZIP=FAIL; run_fetch
expect_closed "recipes.zip download fails (hash is never requested)" "could not download" 2

echo "== pointer (currentVersion.txt) unusable: nothing is downloaded =="
pointer_case() { # NAME CONTENT
  new_case "pointer-$1"; printf '%s' "$2" > "$D/p"; POINTER=$D/p; run_fetch
  expect_closed "pointer $1" "could not determine the recipes version" 1
}
new_case pointer-unreachable; POINTER=UNREACHABLE; run_fetch
expect_closed "pointer unreachable" "could not determine the recipes version" 1
pointer_case empty ""
pointer_case "a word" "latest
"
pointer_case "no leading v" "9.9.9
"
pointer_case "two parts" "v9.9
"
pointer_case "pre-release suffix" "v9.9.9-rc1
"
pointer_case "two versions" "v9.9.9
v9.9.8
"
pointer_case "an HTML error page" "<html><body>Access Denied</body></html>
"

echo
echo "RESULT: $pass passed, $fail failed"
[ "$fail" -eq 0 ]
