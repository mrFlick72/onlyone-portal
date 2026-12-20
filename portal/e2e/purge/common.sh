# Shared by prepare.sh, run.sh and stop.sh: paths, QA target and its guard, port probes.
# shellcheck shell=bash

E2E_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
REPO_DIR="$(cd "$E2E_DIR/../.." && pwd)"
PURGE_DIR="$E2E_DIR/.purge"
PIDS_FILE="$PURGE_DIR/pids"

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

# true if anything listens on the local TCP port (IPv4 or IPv6, any address)
port_listening() {
  [[ -n "$(ss -Hltn "sport = :$1")" ]]
}

# true if a connection to localhost:<port> succeeds
port_accepting() {
  (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null
}

# true if every recorded port-forward is still alive and its port accepts connections
forwards_alive() {
  [[ -s "$PIDS_FILE" ]] || return 1
  local pid
  while read -r pid; do
    kill -0 "$pid" 2>/dev/null || return 1
  done <"$PIDS_FILE"
  local forward
  for forward in "${PORT_FORWARDS[@]}"; do
    port_accepting "${forward%%:*}" || return 1
  done
}
