#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GO_BIN="${GO_BIN:-/Users/hrzt/code/golang/go1.24.0/bin/go}"

cd "$ROOT"

if [[ -f .env ]]; then
  set -a
  source .env
  set +a
fi

pids=()
cleanup() {
  for pid in "${pids[@]}"; do
    kill "$pid" 2>/dev/null || true
  done
}
trap cleanup EXIT

GOTOOLCHAIN=local "$GO_BIN" run ./server/cmd/profile-service &
pids+=("$!")
GOTOOLCHAIN=local "$GO_BIN" run ./server/cmd/planner-service &
pids+=("$!")
GOTOOLCHAIN=local "$GO_BIN" run ./server/cmd/state-service &
pids+=("$!")
GOTOOLCHAIN=local "$GO_BIN" run ./server/cmd/gateway-service &
pids+=("$!")

printf 'Claudio services are starting:\n'
printf '  gateway  http://localhost:8080/api/health\n'
printf '  profile  http://localhost:8081/health\n'
printf '  planner  http://localhost:8082/health\n'
printf '  state    http://localhost:8083/health\n'
wait
