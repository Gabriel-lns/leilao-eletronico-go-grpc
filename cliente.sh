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

if [ ! -x "$SCRIPT_DIR/bin/cliente" ]; then
  echo "Compilando bin/cliente..."
  mkdir -p "$SCRIPT_DIR/bin"
  go build -o "$SCRIPT_DIR/bin/cliente" ./cmd/client
fi

NOME="${1:-}"
ADDR="${2:-localhost:50051}"

if [ -n "$NOME" ]; then
  exec "$SCRIPT_DIR/bin/cliente" -nome "$NOME" -addr "$ADDR"
else
  exec "$SCRIPT_DIR/bin/cliente" -addr "$ADDR"
fi
