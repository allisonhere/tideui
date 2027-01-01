#!/bin/bash
# Fail when the public API breaks compatibility with the last release.
# scripts/check-api.sh [old-revision]
#
# Package motion is experimental and is not checked. A deliberate break needs a
# new minor version: run this against the tag it starts from.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOWORK=off

old=${1:-$(git describe --tags --abbrev=0 --match 'v*')}
apidiff=golang.org/x/exp/cmd/apidiff@v0.0.0-20251125195548-87e1e737ad39
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/old"
git archive "$old" | tar x -C "$tmp/old"
GOBIN=$tmp go install "$apidiff"

status=0
for package in . ./theme ./spinners; do
	[[ -d $tmp/old/$package ]] || continue
	(cd "$tmp/old" && "$tmp/apidiff" -w "$tmp/export" "$package")
	broken=$("$tmp/apidiff" -incompatible "$tmp/export" "$package")
	if [[ -n $broken ]]; then
		printf '%s breaks code written for %s:\n%s\n' "$package" "$old" "$broken"
		status=1
	fi
done
if [[ $status == 0 ]]; then echo "API is compatible with $old"; fi
exit $status
