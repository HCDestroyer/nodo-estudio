#!/bin/bash
# cargo for ventana/, with its tools and what it builds where there is room: scripts/ventana.sh test
[ -d /f/rust ] && export RUSTUP_HOME='F:\rust\rustup' CARGO_HOME='F:\rust\cargo' PATH=/f/rust/cargo/bin:$PATH CARGO_TARGET_DIR='F:\rust\target\nodo-estudio'
cd "$(dirname "$0")/../ventana" && exec cargo "$@"
