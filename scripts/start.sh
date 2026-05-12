#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RUN_DIR="$ROOT/.claudio"
BIN_DIR="$RUN_DIR/bin"
LOG_DIR="$RUN_DIR/logs"
PLIST_DIR="$RUN_DIR/launchagents"
GO_BIN="${GO_BIN:-}"
NODE_BIN="${NODE_BIN:-}"
LOCAL_NODE_DIR="/Users/hrzt/code/node/node-v20.20.2-darwin-arm64/bin"
LAUNCH_DOMAIN="gui/$(id -u)"
LABEL_PREFIX="com.claudio-fm"

if [[ -z "$GO_BIN" ]]; then
  if command -v go >/dev/null 2>&1; then
    GO_BIN="$(command -v go)"
  elif [[ -x /Users/hrzt/code/golang/go1.24.0/bin/go ]]; then
    GO_BIN="/Users/hrzt/code/golang/go1.24.0/bin/go"
  else
    printf 'Cannot find go. Set GO_BIN=/path/to/go and rerun.\n' >&2
    exit 1
  fi
fi

if [[ -z "$NODE_BIN" ]]; then
  if [[ -x "$LOCAL_NODE_DIR/node" ]]; then
    NODE_BIN="$LOCAL_NODE_DIR/node"
  elif command -v node >/dev/null 2>&1; then
    NODE_BIN="$(command -v node)"
  else
    printf 'Cannot find node. Set NODE_BIN=/path/to/node and rerun.\n' >&2
    exit 1
  fi
fi

mkdir -p "$BIN_DIR" "$LOG_DIR" "$PLIST_DIR"
cd "$ROOT"

"$ROOT/scripts/stop.sh" --quiet

build_service() {
  local name="$1"
  local package_path="$2"
  local output="$BIN_DIR/$name"

  printf '%-10s building\n' "$name"
  GOTOOLCHAIN=local "$GO_BIN" build -o "$output" "$package_path"
}

write_plist() {
  local name="$1"
  local command="$2"
  local label="$LABEL_PREFIX.$name"
  local plist="$PLIST_DIR/$name.plist"
  local log_file="$LOG_DIR/$name.log"

  : >"$log_file"
  cat >"$plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>$label</string>
  <key>ProgramArguments</key>
  <array>
    <string>/bin/bash</string>
    <string>-lc</string>
    <string><![CDATA[$command]]></string>
  </array>
  <key>RunAtLoad</key>
  <true/>
  <key>StandardOutPath</key>
  <string>$log_file</string>
  <key>StandardErrorPath</key>
  <string>$log_file</string>
</dict>
</plist>
EOF

  plutil -lint "$plist" >/dev/null
}

launch_service() {
  local name="$1"
  local command="$2"
  local label="$LABEL_PREFIX.$name"
  local plist="$PLIST_DIR/$name.plist"

  write_plist "$name" "$command"
  printf '%-10s starting, log: %s\n' "$name" "$LOG_DIR/$name.log"
  launchctl bootout "$LAUNCH_DOMAIN/$label" >/dev/null 2>&1 || true
  launchctl bootstrap "$LAUNCH_DOMAIN" "$plist"
  launchctl kickstart -k "$LAUNCH_DOMAIN/$label" >/dev/null 2>&1 || true
}

service_command() {
  local binary="$1"
  local addr="$2"
  printf 'cd %q && if [[ -f .env ]]; then set -a; source .env; set +a; fi; export ADDR=%q; exec %q' "$ROOT" "$addr" "$binary"
}

frontend_command() {
  printf 'cd %q && exec %q ./serve.mjs' "$ROOT/frontend" "$NODE_BIN"
}

build_service "profile" ./server/cmd/profile-service
build_service "planner" ./server/cmd/planner-service
build_service "state" ./server/cmd/state-service
build_service "gateway" ./server/cmd/gateway-service

launch_service "profile" "$(service_command "$BIN_DIR/profile" ":8081")"
launch_service "planner" "$(service_command "$BIN_DIR/planner" ":8082")"
launch_service "state" "$(service_command "$BIN_DIR/state" ":8083")"
launch_service "gateway" "$(service_command "$BIN_DIR/gateway" ":8080")"
launch_service "frontend" "$(frontend_command)"

printf '\nClaudio FM is starting.\n'
printf '  App      http://localhost:4173\n'
printf '  Gateway  http://localhost:8080/api/health\n'
printf '  Logs     %s\n' "$LOG_DIR"
printf '\nStop everything with: ./scripts/stop.sh\n'
