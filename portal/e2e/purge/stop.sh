#!/usr/bin/env bash
# Stops the port-forwards started by prepare.sh and waits until they have exited. Only a recorded PID that is still
# a kubectl port-forward is signalled; any other (stale, reused) PID is dropped untouched.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

[[ -f "$PIDS_FILE" ]] || exit 0
forwards=()
while read -r pid; do
  is_port_forward "$pid" && forwards+=("$pid")
done <"$PIDS_FILE"
for pid in "${forwards[@]}"; do
  kill "$pid" 2>/dev/null || true
done
for pid in "${forwards[@]}"; do
  for _ in $(seq 1 50); do
    is_port_forward "$pid" || break
    sleep 0.1
  done
done
rm -f "$PIDS_FILE"
