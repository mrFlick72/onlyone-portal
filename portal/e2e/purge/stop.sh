#!/usr/bin/env bash
# Stops the port-forwards started by prepare.sh (only the PIDs it recorded) and waits until they have exited.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

[[ -f "$PIDS_FILE" ]] || exit 0
mapfile -t pids <"$PIDS_FILE"
for pid in "${pids[@]}"; do
  [[ -n "$pid" ]] && kill "$pid" 2>/dev/null || true
done
for pid in "${pids[@]}"; do
  for _ in $(seq 1 50); do
    kill -0 "$pid" 2>/dev/null || break
    sleep 0.1
  done
done
rm -f "$PIDS_FILE"
