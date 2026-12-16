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

echo "================================================================"
echo "  Executando teste de estresse (20 rodadas com -race)"
echo "================================================================"
go test -race -count=20 ./...
echo "================================================================"
echo "  20/20 rodadas aprovadas sem corridas de dados!"
echo "================================================================"
