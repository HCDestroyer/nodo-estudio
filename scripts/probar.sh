#!/bin/bash
# Runs the tests that need the video engine.
#
#   MOTOR=/f/nodo-estudio/app CLIPS=/f/nodo-estudio/medir/media bash scripts/probar.sh [name]
#
# RECEPCION may be the receiver of a server for the test of several connections: in the repository of Nodo,
# go test -c -tags field -o recepcion.exe ./internal/media
#
# MOTOR has bin/64bit, obs-plugins/64bit and data. The tests run from its bin/64bit, as the program does, and leave their
# files in MOTOR/../prueba. ffmpeg and ffprobe must be in the PATH. Nothing outside those folders is touched.
set -euo pipefail
cd "$(dirname "$0")/.."
OUT=$(dirname "$MOTOR")/prueba
mkdir -p "$OUT/appdata"
export NODO_MOTOR=$(cygpath -m "$MOTOR") NODO_CLIPS=$(cygpath -m "$CLIPS") NODO_OUT=$(cygpath -m "$OUT")
[ -z "${RECEPCION:-}" ] || export NODO_RECEPCION=$(cygpath -m "$RECEPCION")
for p in motor estudio; do go test -c -o "$MOTOR/bin/64bit/$p.test.exe" "./$p"; done
cd "$MOTOR/bin/64bit"
export APPDATA=$(cygpath -w "$OUT/appdata")
# Every test has its own engine, so several run at the same time: not too many, or what fails is the computer.
one() {
  # The card encodes a few signals at once, for all: with the others it may not reach. What fails is said, and tried alone.
  if "./$1.test.exe" -test.v -test.timeout "${TOPE:-45s}" -test.run "^$2\$" >"$OUT/$2.txt" 2>&1; then echo "ok   $2"; else
    echo "FAIL $2${3:+ (alone)}"
    grep -v '^\[aac' "$OUT/$2.txt" | tail -30
    [ -n "${3:-}" ] || echo "$1 $2" >>"$OUT/solas"
    return 1
  fi
}
export -f one
export OUT
rm -f "$OUT/solas"
for p in motor estudio; do
  "./$p.test.exe" -test.list "${1:-.}" | tr -d '\r' | sed -n "s/^Test/$p Test/p"
done | xargs -P "${JUNTAS:-4}" -L 1 bash -c 'one "$@"' _ || true
[ -f "$OUT/solas" ] || exit 0
bad=0
while read -r p t; do one "$p" "$t" alone </dev/null || bad=1; done <"$OUT/solas"
exit $bad
