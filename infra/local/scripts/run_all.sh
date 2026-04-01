#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"

# Requested service names. Some may be aliases/typos; resolution below handles fallbacks.
REQUESTED_SERVICES=( "workspaces" "chat" "auth")

declare -a pids=()

resolve_service_dir() {
	local name="$1"

	case "$name" in
		workspaces) echo "workspace" ;;
		directories) echo "workspace" ;;
		*) echo "$name" ;;
	esac
}

start_service() {
	local requested_name="$1"
	local service_dir
	service_dir="$(resolve_service_dir "$requested_name")"
	local abs_dir="$ROOT_DIR/$service_dir"

	if [[ ! -d "$abs_dir" ]]; then
		echo "[warn] skipping '$requested_name': directory not found at $abs_dir"
		return
	fi

	if [[ ! -f "$abs_dir/cmd/main.go" ]]; then
		echo "[warn] skipping '$requested_name': missing cmd/main.go in $abs_dir"
		return
	fi

	echo "[info] starting '$requested_name' from $service_dir"
	(
		cd "$abs_dir"
		prefix="$(colorize "[$service_dir]" 32)"
        go run ./cmd/main.go 2>&1 | sed -u "s|^|${prefix} |"
	) &

	pids+=("$!")
}

colorize() {
  local text="$1"
  local colors=(31 32 33 34 35 36)
  local color="${colors[RANDOM % ${#colors[@]}]}"
  local esc reset

  esc="$(printf '\033')"
  reset="${esc}[0m"

  printf '%s[%sm%s%s' "$esc" "$color" "$text" "$reset"
}

cleanup() {
	if [[ ${#pids[@]} -gt 0 ]]; then
		echo
		echo "[info] stopping services..."
		kill "${pids[@]}" 2>/dev/null || true
	fi
}

trap cleanup INT TERM EXIT

for service in "${REQUESTED_SERVICES[@]}"; do
	start_service "$service"
done

if [[ ${#pids[@]} -eq 0 ]]; then
	echo "[error] no services were started"
	exit 1
fi

echo "[info] all requested services launched. Press Ctrl+C to stop."
wait
