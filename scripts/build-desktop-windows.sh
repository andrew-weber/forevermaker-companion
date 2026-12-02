#!/bin/sh
# Build the Windows desktop window. Requires the mingw gcc named by CC.
# The window draws with ANGLE (Direct3D). A machine with no graphics driver
# still gets a window, through Windows' software renderer.
set -eu

: "${CC:=x86_64-w64-mingw32-gcc}"
out="${1:-forevermaker-desktop-windows-amd64.exe}"

root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
cd "$root"

angle_url="https://github.com/mmozeiko/build-angle/releases/download/2026-11-29/angle-x64-2026-11-29.zip"
angle_sha="f2dc99445f37f39e7d7d37a692ee46dd96fd663ffdce4d2695332d38f94073ad"
angle_stamp="b81797b082d5a001f84654a5294aeaa396773b02"

cache="$root/.cache/angle"
zip="$cache/angle-x64.zip"
mkdir -p "$cache"
if ! echo "$angle_sha  $zip" | sha256sum -c - >/dev/null 2>&1; then
	curl -fsSL -A "forevermaker-build" -o "$zip.part" "$angle_url"
	mv "$zip.part" "$zip"
	echo "$angle_sha  $zip" | sha256sum -c -
fi

dest="$root/internal/desktop/winangle"
rm -rf "$dest"
mkdir -p "$dest"
python3 - "$zip" "$dest" "$angle_stamp" <<'PY'
import pathlib, sys, zipfile
zip_path, dest, stamp = sys.argv[1:]
dest = pathlib.Path(dest)
wanted = {
    "angle-x64/bin/libEGL.dll": "libEGL_angle.dll",
    "angle-x64/bin/libGLESv2.dll": "libGLESv2.dll",
    "angle-x64/bin/d3dcompiler_47.dll": "d3dcompiler_47.dll",
}
with zipfile.ZipFile(zip_path) as z:
    for src, name in wanted.items():
        (dest / name).write_bytes(z.read(src))
(dest / "stamp.txt").write_text(stamp + "\n")
PY
cp "$root/scripts/windows-gl/NOTICE" "$dest/NOTICE"

"$CC" -shared -O2 -s -static \
	-o "$dest/libEGL.dll" \
	"$root/scripts/windows-gl/egl_warp.c"

export CGO_ENABLED=1
export GOOS=windows
export GOARCH=amd64
export CC

version="${VERSION:-dev}"

fyne_version=$(go list -m -f '{{.Version}}' fyne.io/fyne/v2)
go mod download fyne.io/fyne/v2
overlay=$(python3 "$root/scripts/windows-gl/overlay.py" "$(go env GOMODCACHE)" "$root/.cache/fyne-overlay" "$fyne_version")

go build -tags gles -overlay "$overlay" -trimpath \
	-ldflags "-s -w -H windowsgui -X forevermaker.local/companion/internal/desktop.Version=${version}" \
	-o "$out" \
	./cmd/forevermaker-desktop
