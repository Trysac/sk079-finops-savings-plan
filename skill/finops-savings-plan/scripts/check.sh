#!/bin/sh
# usage: check.sh inventory.csv
# Prints `file:line: RULE message`. Exit 0 no findings, 1 findings, 2 usage error.
if [ "$#" -ne 1 ] || [ ! -r "$1" ]; then
  echo "usage: check.sh inventory.csv" >&2
  exit 2
fi
dir=$(dirname "$0")
awk -f "$dir/idle-untagged.awk" "$1"
