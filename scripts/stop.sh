#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PLIST_DIR="$ROOT/.claudio/launchagents"
LAUNCH_DOMAIN="gui/$(id -u)"
LABEL_PREFIX="com.claudio-fm"
QUIET=0

if [[ "${1:-}" == "--quiet" ]]; then
  QUIET=1
fi

say() {
  if [[ "$QUIET" -eq 0 ]]; then
    printf "$@"
  fi
}

stop_label() {
  local name="$1"
  local label="$LABEL_PREFIX.$name"
  local plist="$PLIST_DIR/$name.plist"

  if launchctl print "$LAUNCH_DOMAIN/$label" >/dev/null 2>&1; then
    say '%-10s stopping\n' "$name"
    launchctl bootout "$LAUNCH_DOMAIN/$label" >/dev/null 2>&1 || true
  elif [[ -f "$plist" ]]; then
    launchctl bootout "$LAUNCH_DOMAIN" "$plist" >/dev/null 2>&1 || true
  else
    say '%-10s not running\n' "$name"
  fi
}

stop_port() {
  local name="$1"
  local port="$2"
  local pids

  pids="$(lsof -tiTCP:"$port" -sTCP:LISTEN 2>/dev/null || true)"
  [[ -n "$pids" ]] || return 0

  while IFS= read -r pid; do
    [[ -n "$pid" ]] || continue
    say '%-10s stopping leftover pid %s on port %s\n' "$name" "$pid" "$port"
    kill "$pid" 2>/dev/null || true
  done <<<"$pids"
}

stop_label "frontend"
stop_label "gateway"
stop_label "planner"
stop_label "profile"
stop_label "state"

stop_port "frontend" 4173
stop_port "gateway" 8080
stop_port "profile" 8081
stop_port "planner" 8082
stop_port "state" 8083

sleep 0.5

stop_port "frontend" 4173
stop_port "gateway" 8080
stop_port "profile" 8081
stop_port "planner" 8082
stop_port "state" 8083

say 'Claudio FM stopped.\n'
