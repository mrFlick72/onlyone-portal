#!/usr/bin/env bash
# Purges every backend context for one user in the kind QA environment:
# Tagging, Plan and Budget Expense in parallel, then Analytics (which first waits until its Projection is Drained).
#
# Usage: run.sh                 purge E2E_USERNAME
#        run.sh --user <name>   purge <name>
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

user="${E2E_USERNAME:-}"
while [[ $# -gt 0 ]]; do
  case "$1" in
    --user)
      [[ $# -ge 2 ]] || fail "Usage: run.sh [--user <name>]"
      user="$2"
      shift 2
      ;;
    *) fail "Usage: run.sh [--user <name>]" ;;
  esac
done
[[ -n "$user" ]] || fail "Missing E2E_USERNAME: export it or pass --user <name>"

guard_target
if ! forwards_alive; then
  "$E2E_DIR/purge/prepare.sh" >&2
fi

# Nothing may reach real AWS: drop every AWS_* setting inherited from the caller (profiles, credentials,
# service-specific endpoints, AWS_IGNORE_CONFIGURED_ENDPOINT_URLS, ...) before loading the local-only ones.
while read -r name; do
  unset "$name"
done < <(compgen -v AWS_ || true)
set -a
# shellcheck source=/dev/null
source "$PURGE_DIR/env"
set +a
export PURGE_USER_NAME="$user"

outputs="$(mktemp -d)"
trap 'rm -rf "$outputs"' EXIT

# Entry points print the user name: show it as <user> so the output can be shared.
show() { sed "s|$(printf '%s' "$user" | sed 's/[][\.*^$|/]/\\&/g')|<user>|g" "$1"; }

failed=()
report() { # <name> <status>
  if [[ "$2" -eq 0 ]]; then
    show "$outputs/$1" | grep ' purged ' || true
  else
    failed+=("$1")
    echo "$1 purge failed (exit $2):" >&2
    show "$outputs/$1" >&2
  fi
}

declare -A pids
for service in tag-api plan-api budget-api; do
  CONFIG_FILE_LOCATION="$PURGE_DIR/config/$service.yml" "$PURGE_DIR/bin/$service-purge" >"$outputs/$service" 2>&1 &
  pids[$service]=$!
done
for service in tag-api plan-api budget-api; do
  status=0
  wait "${pids[$service]}" || status=$?
  report "$service" "$status"
done

status=0
"$PURGE_DIR/venv/bin/purge" >"$outputs/analytic-api" 2>&1 || status=$?
report analytic-api "$status"

if [[ ${#failed[@]} -gt 0 ]]; then
  fail "Purge failed for: ${failed[*]}"
fi
