#!/bin/bash
set -eu

strip0() {
  v="$1"
  v="${v#0}"
  if [ -z "$v" ]; then
    v="0"
  fi
  printf "%s" "$v"
}

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
ROOT_DIR=$(cd "$SCRIPT_DIR/.." && pwd)
STATE_FILE="$ROOT_DIR/tmp/version.txt"

TZ=${TZ:-Asia/Omsk}
export TZ

yy=$(date +%y)
mm=$(strip0 "$(date +%m)")
dd=$(strip0 "$(date +%d)")
hh=$(strip0 "$(date +%H)")
min=$(strip0 "$(date +%M)")

today="${yy}.${mm}.${dd}"

last=""
if [ -f "$STATE_FILE" ]; then
  last=$(tr -d ' \n\r\t' < "$STATE_FILE" || true)
fi

version="$today"
if [ -n "$last" ]; then
  IFS='.' read -r lyy lmm ldd lhh lmin <<EOF
$last
EOF
  if [ "$lyy.$lmm.$ldd" = "$today" ]; then
    if [ -n "${lhh:-}" ] && [ "$lhh" = "$hh" ]; then
      version="${today}.${hh}.${min}"
    else
      version="${today}.${hh}"
    fi
  fi
fi

mkdir -p "$(dirname "$STATE_FILE")"
printf "%s" "$version" > "$STATE_FILE"
printf "%s" "$version"
