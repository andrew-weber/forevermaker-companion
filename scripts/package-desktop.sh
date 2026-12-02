#!/bin/sh
# Pack a desktop window into a zip. The file inside keeps its executable bit,
# so unzip leaves a program a double-click can run.
set -eu

binary="${1:?missing program}"
out="${2:?missing zip}"
inner="${3:?missing name inside the zip}"

if [ ! -f "$binary" ]; then
	echo "missing $binary" >&2
	exit 1
fi

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
cp "$binary" "$stage/$inner"
chmod 755 "$stage/$inner"

python3 - "$stage/$inner" "$out" "$inner" <<'PY'
import stat, sys, zipfile
binary, out, inner = sys.argv[1:]
info = zipfile.ZipInfo(inner)
info.create_system = 3
info.external_attr = (stat.S_IFREG | 0o755) << 16
with zipfile.ZipFile(out, "w", compression=zipfile.ZIP_DEFLATED) as archive:
    with open(binary, "rb") as source:
        archive.writestr(info, source.read())
PY
