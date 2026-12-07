#!/usr/bin/env bash
# Checks compression and caching headers, and the time to first byte,
# for a page and the assets it loads (fixes 2, 3 and 7 in
# references/fixes.md). Follows redirects and reports them. Exits 1 if
# any URL could not be fetched.
#
#   headers.sh <page-url> [<asset-url>...]
set -euo pipefail

readonly USAGE="Usage: headers.sh <page-url> [<asset-url>...]"
readonly META_FORMAT='\n@@ %{url_effective} %{num_redirects} '\
'%{time_starttransfer} %{size_download}'
readonly NO_ENCODING="fix 3: compress with Brotli or Gzip, if this is text"
readonly NO_CACHE="fix 7: let the browser keep static files, if hashed"

# Prints the value of header $1 from the headers on stdin
field() {
  grep -i "^$1:" | cut -d' ' -f2- || true
}

# Fetches one URL and prints its headers report; returns 1 on failure
check_url() {
  local url="$1"
  local out hdrs meta final redirects ttfb size status cdn type enc cache

  echo "== ${url}"
  if ! out="$(curl -sSL -o /dev/null -D - --max-time 20 \
    -H 'Accept-Encoding: br, gzip' -w "${META_FORMAT}" "${url}" \
    | tr -d '\r')"; then
    echo "  could not fetch ${url}" >&2
    return 1
  fi

  meta="$(printf '%s\n' "${out}" | grep '^@@ ' | tail -1)"
  # With redirects, keep only the last response's headers
  hdrs="$(printf '%s\n' "${out}" \
    | grep -v '^@@ ' \
    | awk '/^HTTP\// { b = "" } { b = b $0 "\n" } END { printf "%s", b }')"
  read -r _ final redirects ttfb size <<<"${meta}"

  status="$(printf '%s\n' "${hdrs}" | head -1)"
  cdn="$(printf '%s\n' "${hdrs}" \
    | grep -iE '^(server|via|x-cache|cf-cache-status|x-vercel-cache|age):' \
    | tr '\n' ' ' || true)"

  echo "  ${status}"
  if (( redirects > 0 )); then
    echo "  redirects: ${redirects}, to ${final}"
  fi
  type="$(printf '%s\n' "${hdrs}" | field content-type)"
  enc="$(printf '%s\n' "${hdrs}" | field content-encoding)"
  cache="$(printf '%s\n' "${hdrs}" | field cache-control)"
  echo "  type: ${type:-?}"
  echo "  content-encoding: ${enc:-NONE (${NO_ENCODING})}"
  echo "  cache-control: ${cache:-NONE (${NO_CACHE})}"
  if [[ -n "${cdn}" ]]; then
    echo "  cdn/server: ${cdn}"
  fi
  echo "  first byte: ${ttfb} s, downloaded ${size} bytes"
}

main() {
  if [[ $# -lt 1 ]]; then
    echo "${USAGE}" >&2
    exit 2
  fi

  local url failed=0
  for url in "$@"; do
    check_url "${url}" || failed=1
  done
  if (( failed )); then
    exit 1
  fi
}

main "$@"
