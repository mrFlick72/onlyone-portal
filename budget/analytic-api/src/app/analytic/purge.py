import os
import sys
from urllib.parse import urlparse

from psycopg.conninfo import conninfo_to_dict

from app.analytic.adapter.db.repository import PostgresExpenseProjectionRepository
from app.analytic.adapter.kafka.lag import kubectl_describe, wait_until_drained

LOCAL_HOSTS = ("localhost", "127.0.0.1")
DRAIN_TIMEOUT_S = 60.0
DRAIN_POLL_S = 1.0


def _database_host(database_url: str) -> str:
    if "://" in database_url:
        return urlparse(database_url).hostname or ""
    return str(conninfo_to_dict(database_url).get("host") or "")


def main() -> int:
    try:
        user = os.environ["PURGE_USER_NAME"]
        database_url = os.environ["DATABASE_URL"]
        context = os.environ["E2E_KUBE_CONTEXT"]
        namespace = os.environ["E2E_INFRA_NAMESPACE"]
        group = os.environ.get("KAFKA_CONSUMER_GROUP", "analytic-api")
        topic = os.environ.get("KAFKA_EXPENSE_TOPIC", "budget-api.expense")

        host = _database_host(database_url)
        if host not in LOCAL_HOSTS:
            raise RuntimeError(f"refusing to purge non-local database host {host!r}")

        wait_until_drained(
            lambda: kubectl_describe(context, namespace, group),
            topic,
            timeout_s=DRAIN_TIMEOUT_S,
            poll_s=DRAIN_POLL_S,
        )

        repository = PostgresExpenseProjectionRepository(database_url)
        repository.open()
        try:
            purged = repository.purge_user(user)
        finally:
            repository.close()
        print(f"analytic-api purged {purged} expenses for {user}")
        return 0
    except Exception as error:
        print(f"analytic-api purge failed: {error}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
