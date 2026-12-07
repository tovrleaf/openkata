#!/usr/bin/env bash
# Times routes before any code is read: N requests each (default 5).
# Prints the median and worst time to first byte and in total, the
# HTTP statuses seen, and how many requests failed. Failed requests
# are left out of the times. Exits 1 if any request failed.
#
#   timing.sh [-n 5] [-H 'Header: value'] <url> [<url>...]
set -euo pipefail

readonly USAGE="Usage: timing.sh [-n 5] [-H 'Header: value'] <url>..."
readonly CURL_FORMAT='%{http_code} %{time_starttransfer} %{time_total}'

n=5
headers=()
any_failed=0

usage() {
  echo "${USAGE}" >&2
  exit 2
}

# Prints one table row
row() {
  printf '%-9s %9s %9s %9s %9s %6s  %s\n' "$@"
}

# Prints the median and the largest of the numbers given
stats() {
  printf '%s\n' "$@" \
    | sort -n \
    | awk '{ a[NR] = $1 }
      END { printf "%.3f %.3f", a[int((NR + 1) / 2)], a[NR] }'
}

# Requests one URL n times and prints its row
time_url() {
  local url="$1"
  local -a ttfb=() total=() codes=()
  local failed=0 out code a b i statuses tm tx om ox

  for (( i = 0; i < n; i++ )); do
    if ! out="$(curl -s -o /dev/null ${headers[@]+"${headers[@]}"} \
      --max-time 30 -w "${CURL_FORMAT}" "${url}")"; then
      failed=$(( failed + 1 ))
      continue
    fi
    read -r code a b <<<"${out}"
    codes+=("${code}")
    ttfb+=("${a}")
    total+=("${b}")
  done

  if (( failed > 0 )); then
    any_failed=1
  fi
  if (( ${#codes[@]} == 0 )); then
    row "-" "-" "-" "-" "-" "${failed}" "${url}"
    return
  fi
  statuses="$(printf '%s\n' "${codes[@]}" | sort -u | paste -sd, -)"
  read -r tm tx <<<"$(stats "${ttfb[@]}")"
  read -r om ox <<<"$(stats "${total[@]}")"
  row "${statuses}" "${tm}" "${tx}" "${om}" "${ox}" "${failed}" "${url}"
}

main() {
  while (( $# > 0 )); do
    case "$1" in
      -n)
        [[ $# -ge 2 && "$2" =~ ^[1-9][0-9]*$ ]] || usage
        n="$2"
        shift 2
        ;;
      -H)
        [[ $# -ge 2 ]] || usage
        headers+=(-H "$2")
        shift 2
        ;;
      *) break ;;
    esac
  done
  [[ $# -ge 1 ]] || usage

  row "status" "ttfb_med" "ttfb_max" "total_med" "total_max" "failed" "url"
  local url
  for url in "$@"; do
    time_url "${url}"
  done

  if (( any_failed )); then
    echo "Some requests failed: see the failed column." >&2
    exit 1
  fi
}

main "$@"
