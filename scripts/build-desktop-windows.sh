#!/bin/sh
# Build the Windows desktop window. Requires the mingw gcc named by CC.
set -eu

: "${CC:=x86_64-w64-mingw32-gcc}"
out="${1:-forevermaker-desktop-windows-amd64.exe}"

export CGO_ENABLED=1
export GOOS=windows
export GOARCH=amd64
export CC

version="${VERSION:-dev}"

go build -trimpath \
	-ldflags "-s -w -H windowsgui -X forevermaker.local/companion/internal/desktop.Version=${version}" \
	-o "$out" \
	./cmd/forevermaker-desktop
