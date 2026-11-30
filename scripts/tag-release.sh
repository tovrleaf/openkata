#!/usr/bin/env bash
set -euo pipefail

# Tag HEAD with a site release, as an annotated tag, without pushing it.
#
#   scripts/tag-release.sh VERSION DATE
#
# DATE is the tag date, such as 2026-11-27T10:00:00Z. Each deploy job and
# the job that pushes the tag make it with the same VERSION and DATE, so
# the tag they build with is the one that is pushed, byte for byte.

if [[ $# -ne 2 ]]; then
  echo "usage: $0 VERSION DATE" >&2
  exit 2
fi
version="$1"
date="$2"

# A job run again after the tag was pushed finds it in its checkout
if existing="$(git rev-parse -q --verify "refs/tags/${version}^{commit}")"; then
  if [[ "${existing}" == "$(git rev-parse HEAD)" ]]; then
    echo "${version} already tags $(git rev-parse --short HEAD)"
    exit 0
  fi
  echo "${version} already tags another commit, ${existing}" >&2
  exit 1
fi

GIT_COMMITTER_NAME="github-actions[bot]" \
  GIT_COMMITTER_EMAIL="41898282+github-actions[bot]@users.noreply.github.com" \
  GIT_COMMITTER_DATE="${date}" \
  git tag -a "${version}" -m "Release ${version}"
echo "Tagged ${version} on $(git rev-parse --short HEAD)"
