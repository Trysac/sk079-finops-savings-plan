#!/bin/sh
# usage: sum-by-service.sh costs.csv
# Prints the summed daily cost per service, largest first. Exit 0, or 2 on a usage error.
if [ "$#" -ne 1 ] || [ ! -r "$1" ]; then
  echo "usage: sum-by-service.sh costs.csv" >&2
  exit 2
fi
dir=$(dirname "$0")
out=$(awk -f "$dir/sum-by-service.awk" "$1")
status=$?
if [ "$status" -ne 0 ]; then
  exit "$status"
fi
printf '%s\n' "$out" | sort -k2,2nr -k1,1
exit 0
