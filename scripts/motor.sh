#!/bin/bash
# Gathers the video engine from an OBS Studio for Windows (its portable zip, unpacked): only what this program uses.
#
#   bash scripts/motor.sh <OBS folder> <where to leave it>
#
# Made with OBS Studio 32.2.2. Its source is at https://github.com/obsproject/obs-studio (see NOTICE.md).
set -euo pipefail
FROM=$1 TO=$2
mkdir -p "$TO/bin/64bit" "$TO/obs-plugins/64bit" "$TO/data/obs-plugins"
for f in obs.dll libobs-d3d11.dll libobs-winrt.dll w32-pthreads.dll zlib.dll libcurl.dll srt.dll librist.dll \
  avcodec-62.dll avdevice-62.dll avfilter-11.dll avformat-62.dll avutil-60.dll swresample-6.dll swscale-9.dll libx264-164.dll \
  obs-ffmpeg-mux.exe obs-nvenc-test.exe obs-amf-test.exe obs-qsv-test.exe; do
  cp "$FROM/bin/64bit/$f" "$TO/bin/64bit/"
done
for m in win-dshow win-wasapi win-capture obs-ffmpeg obs-nvenc obs-qsv11 obs-x264 obs-outputs obs-text image-source \
  obs-transitions obs-filters rtmp-services decklink; do
  cp "$FROM/obs-plugins/64bit/$m.dll" "$TO/obs-plugins/64bit/"
  if [ -d "$FROM/data/obs-plugins/$m" ]; then
    cp -r "$FROM/data/obs-plugins/$m" "$TO/data/obs-plugins/"
    # The words are asked for in Spanish, and English is the one that is always complete.
    find "$TO/data/obs-plugins/$m/locale" -name '*.ini' ! -name es-ES.ini ! -name en-US.ini -delete 2>/dev/null || true
  fi
done
cp -r "$FROM/data/libobs" "$TO/data/"
