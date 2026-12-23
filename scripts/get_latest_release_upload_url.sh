#!/bin/bash
#
# Prints the upload URL of the GitHub Release for ONE tag: the tag being published, which the
# release workflows pass as the first argument (their GITHUB_REF_NAME).
#
# It asks for that tag's release, not for "the latest release": the latest release is whatever
# GitHub currently marks as latest, which is not necessarily the release being published when
# another release is running or a newer tag exists. It stops with an error when the release is
# missing, is not the one asked for, or has no upload URL, so a release asset can never be
# attached to a different release.
#
# The URL is printed as GitHub returns it, an RFC 6570 template ending in {?name,label}; the
# callers strip that suffix.
#
# The file keeps its old name on purpose: the Windows workflows run from main while this script
# is read from the tag being published, so renaming it could break a release cut before the rename.
#
# Needs GITHUB_TOKEN in the environment. Usage: get_latest_release_upload_url.sh vX.Y.Z

set -euo pipefail

TAG="${1:-}"
if [ -z "${TAG}" ]; then
  echo "usage: $0 <tag>   (the tag being published, e.g. v1.2.3)" >&2
  exit 2
fi
if [ -z "${GITHUB_TOKEN:-}" ]; then
  echo "❌ GITHUB_TOKEN is not set" >&2
  exit 2
fi

BODY_FILE=$(mktemp)
trap 'rm -f "${BODY_FILE}"' EXIT

HTTP_CODE=$(curl -sS -o "${BODY_FILE}" -w '%{http_code}' \
  -H "Authorization: token ${GITHUB_TOKEN}" \
  -H "Accept: application/vnd.github+json" \
  "https://api.github.com/repos/newrelic/newrelic-cli/releases/tags/${TAG}")

if [ "${HTTP_CODE}" != "200" ]; then
  echo "❌ Could not read the GitHub Release for tag ${TAG} (HTTP ${HTTP_CODE}); refusing to guess another release:" >&2
  cat "${BODY_FILE}" >&2
  exit 1
fi

if [ "$(jq -r '.tag_name // ""' "${BODY_FILE}")" != "${TAG}" ]; then
  echo "❌ The release returned for ${TAG} is for tag '$(jq -r '.tag_name // ""' "${BODY_FILE}")'; refusing to use it" >&2
  exit 1
fi

UPLOAD_URL=$(jq -r '.upload_url // ""' "${BODY_FILE}")
if [ -z "${UPLOAD_URL}" ]; then
  echo "❌ The GitHub Release for tag ${TAG} has no upload_url" >&2
  exit 1
fi

echo "${UPLOAD_URL}"
