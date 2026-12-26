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
# Every test has its own engine, so they run at the same time.
pids=()
for p in motor estudio; do
  for t in $("./$p.test.exe" -test.list "${1:-.}" | grep ^Test); do
    "./$p.test.exe" -test.v -test.timeout 45s -test.run "^$t\$" >"$OUT/$t.txt" 2>&1 &
    pids+=("$!:$t")
  done
done
bad=0
for x in "${pids[@]}"; do
  if wait "${x%%:*}"; then echo "ok   ${x#*:}"; else echo "FAIL ${x#*:}"; grep -v '^\[aac' "$OUT/${x#*:}.txt" | tail -30; bad=1; fi
done
exit $bad
