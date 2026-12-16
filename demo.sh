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

mkdir -p "$SCRIPT_DIR/bin"
if [ ! -x "$SCRIPT_DIR/bin/servidor" ]; then
  echo "Compilando bin/servidor..."
  go build -o "$SCRIPT_DIR/bin/servidor" ./cmd/server
fi
if [ ! -x "$SCRIPT_DIR/bin/cliente" ]; then
  echo "Compilando bin/cliente..."
  go build -o "$SCRIPT_DIR/bin/cliente" ./cmd/client
fi

PORT=50051
if ss -tln 2>/dev/null | grep -q ":${PORT} "; then
  PORT=50052
fi
ADDR="127.0.0.1:${PORT}"

TMPDIR_DEMO="$(mktemp -d)"
SERVER_PID=""
cleanup() {
  if [ -n "${SERVER_PID:-}" ]; then
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
  rm -rf "$TMPDIR_DEMO"
}
trap cleanup EXIT INT TERM

echo "================================================================"
echo "  Demo automática gRPC — Servidor em $ADDR (rodada de 8s)"
echo "================================================================"

"$SCRIPT_DIR/bin/servidor" -addr "$ADDR" -duracao 8s > "$TMPDIR_DEMO/servidor.log" 2>&1 &
SERVER_PID=$!

for _ in $(seq 1 30); do
  if ss -tln 2>/dev/null | grep -q "${ADDR}"; then
    break
  fi
  sleep 0.1
done

echo ""
echo ">>> [1/6] Ana cadastra Notebook (R$ 1000), Monitor (R$ 400) e lista itens"
printf "3\nNotebook\nNotebook i7 16GB RAM\n1000\n3\nMonitor\nMonitor 27 polegadas IPS\n400\n1\n0\n" \
  | "$SCRIPT_DIR/bin/cliente" -addr "$ADDR" -nome Ana

echo ""
echo ">>> [2/6] Bruno dá lance válido de R$ 1100 no Notebook (#1)"
printf "2\n1\n1100\n0\n" \
  | "$SCRIPT_DIR/bin/cliente" -addr "$ADDR" -nome Bruno

echo ""
echo ">>> [3/6] Carla dá lance válido de R$ 1200 no Notebook (#1)"
printf "2\n1\n1200\n0\n" \
  | "$SCRIPT_DIR/bin/cliente" -addr "$ADDR" -nome Carla

echo ""
echo ">>> [4/6] Ana envia lance igual R$ 1200 (Aborted) e depois R$ 1300 (válido)"
printf "2\n1\n1200\n2\n1\n1300\n0\n" \
  | "$SCRIPT_DIR/bin/cliente" -addr "$ADDR" -nome Ana

echo ""
echo ">>> [5/6] Carla envia lance abaixo do mínimo R$ 300 no Monitor (#2) (InvalidArgument)"
printf "2\n2\n300\n0\n" \
  | "$SCRIPT_DIR/bin/cliente" -addr "$ADDR" -nome Carla

echo ""
echo ">>> [6/6] Bruno aguarda encerramento (8s), envia lance tardio (FailedPrecondition) e consulta resultado"
{
  printf "2\n"
  sleep 9
  printf "1\n1500\n4\n0\n"
} | "$SCRIPT_DIR/bin/cliente" -addr "$ADDR" -nome Bruno

kill "$SERVER_PID" 2>/dev/null || true
wait "$SERVER_PID" 2>/dev/null || true
SERVER_PID=""

echo ""
echo "================================================================"
echo "  Log completo do servidor"
echo "================================================================"
cat "$TMPDIR_DEMO/servidor.log"
echo "================================================================"
echo "  Demo concluída com sucesso (servidor encerrado)."
echo "================================================================"
