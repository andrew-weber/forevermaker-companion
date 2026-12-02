#!/bin/sh
# Pack the Linux window into a zip a file manager can launch.
# The file inside is named ForeverMaker and is marked executable, so unzip
# keeps that permission and a double-click can run it.
set -eu

binary="${1:-forevermaker-desktop-linux-amd64}"
out="${2:-forevermaker-desktop-linux-amd64.zip}"

if [ ! -f "$binary" ]; then
	echo "missing $binary" >&2
	exit 1
fi

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
cp "$binary" "$stage/ForeverMaker"
chmod 755 "$stage/ForeverMaker"

python3 - "$stage/ForeverMaker" "$out" <<'PY'
import os, stat, sys, zipfile
binary, out = sys.argv[1:]
info = zipfile.ZipInfo("ForeverMaker")
info.create_system = 3
info.external_attr = (stat.S_IFREG | 0o755) << 16
with zipfile.ZipFile(out, "w", compression=zipfile.ZIP_DEFLATED) as archive:
    with open(binary, "rb") as source:
        archive.writestr(info, source.read())
PY
