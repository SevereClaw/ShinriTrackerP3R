#!/bin/sh
# Usage: build.sh [OUTPUT [VERSION [LINKER FLAGS]]]
set -eu
cd "$(dirname "$0")"
output=${1:-dist/ShinriTrackerP3R.exe}
version=${2:-$(cat VERSION)}
GOOS= GOARCH= go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64 --file-version "$version" --product-version "$version"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui -X main.version=$version ${3:-}" -o "$output" .
