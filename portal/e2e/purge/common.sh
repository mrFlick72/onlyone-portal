# Shared by prepare.sh, run.sh and stop.sh: paths, .env, QA target and its guard, port-forward bookkeeping.
# shellcheck shell=bash

E2E_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
REPO_DIR="$(cd "$E2E_DIR/../.." && pwd)"
PURGE_DIR="$E2E_DIR/.purge"
PIDS_FILE="$PURGE_DIR/pids"

# Same rule as support/env.ts: a variable set in the environment wins over the git-ignored .env file.
# Only the variables the scripts need are read; E2E_PASSWORD never is.
load_dotenv() { # <file>
  [[ -f "$1" ]] || return 0
  local line key value
  while IFS= read -r line || [[ -n "$line" ]]; do
    [[ "$line" =~ ^[[:space:]]*(export[[:space:]]+)?(E2E_USERNAME|E2E_KUBE_CONTEXT|E2E_INFRA_NAMESPACE)[[:space:]]*=(.*)$ ]] || continue
    key="${BASH_REMATCH[2]}"
    value="${BASH_REMATCH[3]}"
    [[ -z "${!key:-}" ]] || continue
    value="${value#"${value%%[![:space:]]*}"}"
    if [[ "$value" =~ ^\"(.*)\"[[:space:]]*$ || "$value" =~ ^\'(.*)\'[[:space:]]*$ ]]; then
      value="${BASH_REMATCH[1]}"
    else
      value="${value%%[[:space:]]#*}"
      value="${value%"${value##*[![:space:]]}"}"
    fi
    printf -v "$key" '%s' "$value"
  done <"$1"
}
load_dotenv "${E2E_ENV_FILE:-$E2E_DIR/.env}"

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
