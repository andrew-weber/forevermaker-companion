#!/bin/sh
# Build the Mac desktop window as ForeverMaker.app and zip it.
# The compile step runs on macOS. Packaging can be checked with --package <binary>.
set -eu

version="${VERSION:-dev}"
short="${version#v}"

package() {
	binary=$1
	goarch=$2
	app="ForeverMaker.app"
	rm -rf "$app"
	mkdir -p "$app/Contents/MacOS"
	cp "$binary" "$app/Contents/MacOS/forevermaker-desktop"
	chmod 755 "$app/Contents/MacOS/forevermaker-desktop"
	cat > "$app/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key>
	<string>forevermaker-desktop</string>
	<key>CFBundleIdentifier</key>
	<string>xyz.forevermaker.companion</string>
	<key>CFBundleName</key>
	<string>ForeverMaker</string>
	<key>CFBundleDisplayName</key>
	<string>ForeverMaker</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleShortVersionString</key>
	<string>${short}</string>
	<key>CFBundleVersion</key>
	<string>${short}</string>
	<key>LSMinimumSystemVersion</key>
	<string>11.0</string>
	<key>LSUIElement</key>
	<true/>
	<key>NSHighResolutionCapable</key>
	<true/>
</dict>
</plist>
EOF
	if command -v codesign >/dev/null 2>&1; then
		codesign --force --sign - "$app"
	fi
	zip -r -q "forevermaker-desktop-darwin-${goarch}.zip" "$app"
	rm -rf "$app"
}

if [ "${1:-}" = "--package" ]; then
	package "$2" "${3:-arm64}"
	exit
fi

if [ "$(uname -s)" != "Darwin" ]; then
	echo "the Mac window is built on macOS" >&2
	exit 1
fi

case "$(uname -m)" in
arm64) goarch=arm64 ;;
x86_64) goarch=amd64 ;;
*)
	echo "unsupported Mac architecture $(uname -m)" >&2
	exit 1
	;;
esac

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

CGO_ENABLED=1 GOOS=darwin GOARCH="$goarch" \
	go build -trimpath -ldflags "-s -w -X forevermaker.local/companion/internal/desktop.Version=${version}" -o "$tmp" ./cmd/forevermaker-desktop

package "$tmp" "$goarch"
