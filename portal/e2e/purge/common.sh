# Shared by prepare.sh, run.sh and stop.sh: paths, QA target and its guard, port-forward bookkeeping.
# shellcheck shell=bash

E2E_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
REPO_DIR="$(cd "$E2E_DIR/../.." && pwd)"
PURGE_DIR="$E2E_DIR/.purge"
PIDS_FILE="$PURGE_DIR/pids"

# Settings come only from the environment (no .env file is read), with the same defaults as support/env.ts.
E2E_KUBE_CONTEXT="${E2E_KUBE_CONTEXT:-kind-kind}"
E2E_INFRA_NAMESPACE="${E2E_INFRA_NAMESPACE:-qa-infra}"
export E2E_KUBE_CONTEXT E2E_INFRA_NAMESPACE

# local port -> Service in E2E_INFRA_NAMESPACE
PORT_FORWARDS=("4566:svc/localstack" "5432:svc/postgres-postgresql")

fail() {
  echo "$*" >&2
  exit 1
}

guard_target() {
  [[ "$E2E_KUBE_CONTEXT" == kind-* ]] ||
    fail "Refusing to purge: kube context \"$E2E_KUBE_CONTEXT\" does not start with kind-"
  [[ "$E2E_INFRA_NAMESPACE" == qa-* ]] ||
    fail "Refusing to purge: namespace \"$E2E_INFRA_NAMESPACE\" does not start with qa-"
}

# Nothing may reach real AWS or a non-local Postgres: drops every AWS_* setting (profiles, credentials,
# service-specific endpoints, AWS_IGNORE_CONFIGURED_ENDPOINT_URLS, ...) and every PG* setting (PGHOST, PGHOSTADDR,
# PGSERVICE, PGSERVICEFILE, ... redirect libpq) inherited from the caller.
scrub_env() {
  local name
  while read -r name; do
    unset "$name"
  done < <(compgen -v AWS_ || true; compgen -v PG || true)
}

# true if anything listens on the local TCP port (IPv4 or IPv6, any address)
port_listening() {
  [[ -n "$(ss -Hltn "sport = :$1")" ]]
}

# true if a connection to localhost:<port> succeeds
port_accepting() {
  (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null
}

# true if <pid> is still the kubectl port-forward prepare.sh recorded (pids survive reboots, PIDs get reused)
is_port_forward() {
  [[ "$1" =~ ^[0-9]+$ ]] || return 1
  local command
  command="$(ps -o command= -p "$1" 2>/dev/null)" || return 1
  [[ "$command" == *kubectl* && "$command" == *port-forward* ]]
}

# true if every recorded port-forward is still alive and its port accepts connections
forwards_alive() {
  [[ -s "$PIDS_FILE" ]] || return 1
  local pid
  while read -r pid; do
    is_port_forward "$pid" || return 1
  done <"$PIDS_FILE"
  local forward
  for forward in "${PORT_FORWARDS[@]}"; do
    port_accepting "${forward%%:*}" || return 1
  done
}
