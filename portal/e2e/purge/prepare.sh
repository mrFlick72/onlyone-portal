#!/usr/bin/env bash
# Prepares the per-Scenario Purge against the kind QA environment: builds the purge entry points, renders their
# configuration (secrets read from the cluster, kept under .purge/ with mode 600) and port-forwards QA's localstack
# and Postgres to localhost:4566 / localhost:5432, where the entry points' local-endpoint guards let them run.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

UV="${UV:-$(command -v uv || echo "$HOME/.local/bin/uv")}"
kube() { kubectl --context "$E2E_KUBE_CONTEXT" "$@"; }
secret() { kube -n "$1" get secret "$2" -o "jsonpath={.data.$3}" | base64 -d; }
yaml_quote() { local value="${1//\'/\'\'}"; printf "'%s'" "$value"; }

guard_target
"$E2E_DIR/purge/stop.sh"

for forward in "${PORT_FORWARDS[@]}"; do
  port="${forward%%:*}"
  if port_listening "$port"; then
    case "$port" in
      4566) fail "Port 4566 is already in use: stop the local localstack before running e2e" ;;
      5432) fail "Port 5432 is already in use: stop the local postgres before running e2e" ;;
      *) fail "Port $port is already in use" ;;
    esac
  fi
done

umask 077
mkdir -p "$PURGE_DIR/bin" "$PURGE_DIR/config" "$PURGE_DIR/logs"

echo "purge: building entry points"
for service in tagging/tag-api budget/budget-api plan/plan-api; do
  (cd "$REPO_DIR/$service" && go build -o "$PURGE_DIR/bin/$(basename "$service")-purge" ./cmd/purge)
done
"$UV" venv --quiet --allow-existing "$PURGE_DIR/venv"
"$UV" pip install --quiet --python "$PURGE_DIR/venv/bin/python" -e "$REPO_DIR/budget/analytic-api"

echo "purge: rendering configuration"
plan_password="$(secret qa-plan plan-api-postgres-credentials password)"
analytic_dsn="$(secret qa-analytic analytic-api-postgres-credentials connection-string)"
[[ "$analytic_dsn" =~ ^(.*)@[^@/]*(/.*)$ ]] || fail "analytic-api connection-string is not a postgresql:// URL"
analytic_dsn="${BASH_REMATCH[1]}@localhost:5432${BASH_REMATCH[2]}"

cat >"$PURGE_DIR/config/tag-api.yml" <<YAML
tags:
  dynamo-db:
    table-name: Tag_Api_Tags
aws:
  endpoint:
    dynamodb: http://localhost:4566
YAML

cat >"$PURGE_DIR/config/budget-api.yml" <<YAML
budget-api:
  dynamo-db:
    budget-expense:
      table-name: Budget_Api_Budget_Expense
    revenue:
      table-name: Budget_Api_Budget_Revenue
    scheduled-expense:
      table-name: Budget_Api_Scheduled_Expense
    attachment-metadata:
      table-name: Budget_Api_Attachment_Metadata
  s3:
    attachment:
      bucket-name: budget-api-attachment-storage
YAML

cat >"$PURGE_DIR/config/plan-api.yml" <<YAML
database:
  url: localhost
  name: plan
  user: plan_api
  password: $(yaml_quote "$plan_password")
YAML

{
  printf '%s=%q\n' \
    AWS_ACCESS_KEY_ID test \
    AWS_SECRET_ACCESS_KEY test \
    AWS_DEFAULT_REGION eu-central-1 \
    AWS_REGION eu-central-1 \
    AWS_ENDPOINT_URL http://localhost:4566 \
    AWS_ENDPOINT_URL_S3 http://s3.localhost.localstack.cloud:4566 \
    AWS_REQUEST_CHECKSUM_CALCULATION when_required \
    AWS_RESPONSE_CHECKSUM_VALIDATION when_required \
    AWS_CONFIG_FILE /dev/null \
    AWS_SHARED_CREDENTIALS_FILE /dev/null \
    AWS_EC2_METADATA_DISABLED true \
    DATABASE_URL "$analytic_dsn"
} >"$PURGE_DIR/env"

echo "purge: port-forwarding $E2E_INFRA_NAMESPACE (context $E2E_KUBE_CONTEXT)"
: >"$PIDS_FILE"
for forward in "${PORT_FORWARDS[@]}"; do
  port="${forward%%:*}"
  target="${forward#*:}"
  # detached and with its own stdio, so callers waiting on prepare's output (execFileSync) are not held open
  setsid kubectl --context "$E2E_KUBE_CONTEXT" -n "$E2E_INFRA_NAMESPACE" port-forward "$target" "$port:$port" \
    >"$PURGE_DIR/logs/port-forward-$port.log" 2>&1 </dev/null &
  echo "$!" >>"$PIDS_FILE"
done

for _ in $(seq 1 60); do
  forwards_alive && { echo "purge: ready"; exit 0; }
  sleep 0.5
done
"$E2E_DIR/purge/stop.sh"
for forward in "${PORT_FORWARDS[@]}"; do
  echo "--- port-forward ${forward#*:} log:" >&2
  cat "$PURGE_DIR/logs/port-forward-${forward%%:*}.log" >&2 || true
done
fail "Port-forwards to $E2E_INFRA_NAMESPACE did not accept connections within 30 s"
