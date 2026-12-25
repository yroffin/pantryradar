#!/bin/sh
# Prints the version of the app (ADR 0024): MAJOR.MINOR from VERSION, then the number of
# commits since VERSION last changed. "-dev" tells that something is not committed.
set -eu
cd "$(dirname "$0")/.."

if ! git rev-parse --verify -q HEAD > /dev/null 2>&1; then
  echo dev # sources without their history
  exit 0
fi
if [ "$(git rev-parse --is-shallow-repository)" = true ]; then
  echo "version.sh: shallow clone, commits cannot be counted (git fetch --unshallow)" >&2
  exit 1
fi

line=$(cat VERSION)
if ! printf '%s\n' "$line" | grep -Eqx '(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)'; then
  echo "version.sh: VERSION must hold MAJOR.MINOR, not \"$line\"" >&2
  exit 1
fi

patch=0
if [ -z "$(git status --porcelain -- VERSION)" ]; then
  patch=$(git rev-list --count "$(git log -1 --format=%H -- VERSION)..HEAD")
fi
suffix=
if [ -n "$(git status --porcelain)" ]; then suffix=-dev; fi
echo "$line.$patch$suffix"
