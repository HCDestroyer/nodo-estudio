#!/bin/bash
# Builds Nodo Estudio for Windows: build/Nodo Estudio (it runs from there) and build/nodo-estudio-<version>-setup.exe.
#
#   OBS=/path/to/an/unpacked/OBS bash build.sh [version]
#
# Needs Go, Node, Rust and Docker (NSIS in a Debian container).
set -euo pipefail
cd "$(dirname "$0")"
VERSION=${1:-0.2.0}
OUT="build/Nodo Estudio"

HERE=$PWD
if docker info >/dev/null 2>&1; then
  dock() { docker "$@"; }
else # Windows (Git Bash) with Docker in WSL: this folder as WSL sees it
  HERE=$(pwd -W | sed -E 's#^([A-Za-z]):#/mnt/\L\1#')
  dock() { MSYS_NO_PATHCONV=1 wsl -d Ubuntu --exec docker "$@"; }
fi

[ -d node_modules ] || npm ci --no-audit --no-fund
npm run build >/dev/null

rm -rf build && mkdir -p "$OUT"
bash scripts/motor.sh "$OBS" "$OUT"
NUM=$VERSION.0
sed -E "s/\"[0-9]+\.[0-9]+\.[0-9]+\.0\"/\"$NUM\"/g; s/\"(FileVersion|ProductVersion)\": \"[^\"]*\"/\"\1\": \"$VERSION\"/g" winres/winres.json > winres/winres.gen.json
go run github.com/tc-hib/go-winres@v0.3.3 make --in winres/winres.gen.json --arch amd64
CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w -X main.version=$VERSION" -o "$OUT/bin/64bit/nodo-estudio.exe" .
rm -f rsrc_windows_amd64.syso

# The window is a program of its own: the studio opens it.
bash scripts/ventana.sh build --release --locked -p nodo-estudio-ventana
TARGET=ventana/target
[ -d /f/rust/target/nodo-estudio ] && TARGET=/f/rust/target/nodo-estudio
cp "$TARGET/release/nodo-estudio-ventana.exe" "$OUT/bin/64bit/"
go run github.com/tc-hib/go-winres@v0.3.3 patch --no-backup --in winres/winres.gen.json "$OUT/bin/64bit/nodo-estudio-ventana.exe"
rm winres/winres.gen.json
cp LICENSE NOTICE.md "$OUT/"
cp "$OBS/data/obs-studio/authors/AUTHORS" "$OUT/AUTORES-OBS.txt"
node scripts/licencias.mjs "$OUT/LICENCIAS.txt"

dock run --rm -v "$HERE:/w" -w /w debian:bookworm bash -euo pipefail -c "
apt-get update -qq >/dev/null
DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends nsis >/dev/null
makensis -V2 -DVERSION=$VERSION installer.nsi
"
sha256sum build/nodo-estudio-"$VERSION"-setup.exe | tee build/SHA256SUMS
ls -la build
