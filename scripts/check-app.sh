#!/bin/bash
# Build applications against this checkout instead of the TideUI they pin.
# scripts/check-app.sh [--test] <app directory>...
#
# The applications' own files are not changed.
set -euo pipefail
tideui=$(cd "$(dirname "$0")/.." && pwd)
test=
if [[ ${1:-} == --test ]]; then
	test=1
	shift
fi
if [[ $# == 0 ]]; then
	echo "usage: scripts/check-app.sh [--test] <app directory>..." >&2
	exit 2
fi
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

status=0
for app in "$@"; do
	app=$(cd "$app" && pwd)
	version=$(cd "$app" && GOWORK=off go list -m -f '{{.GoVersion}}')
	printf 'go %s\nuse %s\nuse %s\n' "$version" "$app" "$tideui" > "$work/go.work"
	# Vet compiles the tests as well as the application.
	if (cd "$app" && export GOWORK=$work/go.work && go build ./... && go vet ./... && { [[ -z $test ]] || go test ./...; }); then
		echo "ok: $app"
	else
		echo "FAILED: $app"
		status=1
	fi
done
exit $status
