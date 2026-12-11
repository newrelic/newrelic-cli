#!/usr/bin/env bash
# Usage: s3-put-once.sh <local-file> <s3://bucket/key>
#
# Publish <local-file> as <s3://bucket/key>, but never replace an object that already exists.
# S3 itself enforces this: the upload is sent with "If-None-Match: *", and S3 answers
# "412 Precondition Failed" when the key exists, however many runs write at the same time.
#
#   - The key does not exist:              the file is uploaded.
#   - The key exists with identical bytes: succeeds (a re-run, or a write whose response was lost
#                                          and was retried by the client).
#   - The key exists with different bytes: fails. Nothing is replaced.
#   - Anything else (permissions, network, a conflicting write that keeps conflicting): fails.
#
# `aws s3 cp --no-overwrite` is deliberately not used: on a 412 it skips the file, prints nothing
# and exits 0 even when the existing object differs, and aws-cli 2.33.0 and later can also exit 0
# when an upload times out (aws/aws-cli issue 10743). `aws s3api put-object` reports every refusal
# and every failure as an error.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: $0 <local-file> <s3://bucket/key>" >&2
  exit 2
fi
file=$1
uri=$2
case "${uri}" in
  s3://*/*) ;;
  *) echo "::error::${uri} is not an s3://bucket/key address" >&2; exit 2 ;;
esac
if [ ! -f "${file}" ]; then
  echo "::error::${file} does not exist" >&2
  exit 2
fi
rest=${uri#s3://}
bucket=${rest%%/*}
key=${rest#*/}

tmp=$(mktemp -d)
trap 'rm -rf "${tmp}"' EXIT

# s3api does not guess the Content-Type the way `aws s3 cp` does, so guess it the same way here.
content_type=$(python3 -c 'import mimetypes, sys; print(mimetypes.guess_type(sys.argv[1])[0] or "")' "${file}" 2>/dev/null || true)
args=()
if [ -n "${content_type}" ]; then
  args=(--content-type "${content_type}")
fi

attempt=1
while true; do
  if aws s3api put-object --bucket "${bucket}" --key "${key}" --body "${file}" \
    --if-none-match '*' ${args[@]+"${args[@]}"} >/dev/null 2>"${tmp}/put.err"; then
    echo "uploaded ${uri}"
    exit 0
  fi
  # 409: another write to the same key was in flight. S3 says to retry the upload.
  if grep -q 'ConditionalRequestConflict' "${tmp}/put.err" && [ "${attempt}" -lt 3 ]; then
    echo "::warning::${uri}: conflicting write in flight, retrying (attempt ${attempt})"
    attempt=$((attempt + 1))
    sleep 3
    continue
  fi
  break
done

# 412: the key exists. Any other failure is fatal.
if ! grep -q 'PreconditionFailed' "${tmp}/put.err"; then
  cat "${tmp}/put.err" >&2
  echo "::error::failed to upload ${uri}"
  exit 1
fi

# Read the existing object into a file (not a pipe), so a failed download is never mistaken for
# "different bytes" or for "identical bytes".
if ! aws s3api get-object --bucket "${bucket}" --key "${key}" "${tmp}/existing" >/dev/null 2>"${tmp}/get.err"; then
  cat "${tmp}/get.err" >&2
  echo "::error::${uri} already exists, but it could not be read to compare it with ${file}"
  exit 1
fi
if cmp -s "${tmp}/existing" "${file}"; then
  echo "${uri} is already published with identical bytes"
  exit 0
fi
echo "::error::${uri} already exists with different bytes than ${file}. A published version is never replaced: cut a new version."
exit 1
