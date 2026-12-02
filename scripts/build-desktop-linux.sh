#!/bin/sh
# Build the Linux desktop window for this machine.
# The binary uses the system OpenGL and X11 libraries.
set -eu

if [ "$(uname -s)" != "Linux" ]; then
	echo "the Linux window is built on Linux" >&2
	exit 1
fi

case "$(uname -m)" in
x86_64) goarch=amd64 ;;
aarch64 | arm64) goarch=arm64 ;;
*)
	echo "unsupported Linux architecture $(uname -m)" >&2
	exit 1
	;;
esac

export CGO_ENABLED=1
export GOOS=linux
export GOARCH="$goarch"

version="${VERSION:-dev}"

go build -trimpath \
	-ldflags "-s -w -X forevermaker.local/companion/internal/desktop.Version=${version}" \
	-o "forevermaker-desktop-linux-${goarch}" \
	./cmd/forevermaker-desktop
