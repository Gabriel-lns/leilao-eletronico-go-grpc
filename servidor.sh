#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
TOOLS_DIR="$SCRIPT_DIR/../.tools"
if [ -d "$TOOLS_DIR/go/bin" ]; then
  export GOROOT="$TOOLS_DIR/go"
  export GOPATH="$TOOLS_DIR/gopath"
  export PATH="$TOOLS_DIR/go/bin:$TOOLS_DIR/protoc/bin:$TOOLS_DIR/bin:$PATH"
fi

cd "$SCRIPT_DIR"

if [ ! -x "$SCRIPT_DIR/bin/servidor" ]; then
  echo "Compilando bin/servidor..."
  mkdir -p "$SCRIPT_DIR/bin"
  go build -o "$SCRIPT_DIR/bin/servidor" ./cmd/server
fi

DURACAO="${1:-30s}"
ADDR="${2:-:50051}"

exec "$SCRIPT_DIR/bin/servidor" -duracao "$DURACAO" -addr "$ADDR"
