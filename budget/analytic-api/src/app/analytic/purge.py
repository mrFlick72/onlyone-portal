import os
import sys

from psycopg.conninfo import conninfo_to_dict

from app.analytic.adapter.db.repository import PostgresExpenseProjectionRepository
from app.analytic.adapter.kafka.lag import kubectl_describe, wait_until_drained

LOCAL_HOSTS = ("localhost", "127.0.0.1")
DRAIN_TIMEOUT_S = 60.0
DRAIN_POLL_S = 1.0


def _guard_local_database(database_url: str) -> None:
    """Refuses any DSN that libpq could resolve to a non-local server.

    Parsed with libpq's own rules (conninfo_to_dict, for URIs and key=value strings alike), so a URI's query string
    (``?host=...``, ``?hostaddr=...``) cannot override the host the URI appears to name.
    """
    params = conninfo_to_dict(database_url)
    hosts = [host.strip() for host in str(params.get("host") or "").split(",")]
    if not all(host in LOCAL_HOSTS for host in hosts):
        raise RuntimeError(f"refusing to purge non-local database host {params.get('host')!r}")
    hostaddrs = [addr.strip() for addr in str(params.get("hostaddr") or "").split(",") if addr.strip()]
    if any(addr != "127.0.0.1" for addr in hostaddrs):
        raise RuntimeError(f"refusing to purge non-local database hostaddr {params.get('hostaddr')!r}")
    if params.get("service"):
        raise RuntimeError("refusing to purge through a connection service (it may name another host)")


def main() -> int:
    try:
        user = os.environ["PURGE_USER_NAME"]
        database_url = os.environ["DATABASE_URL"]
        context = os.environ["E2E_KUBE_CONTEXT"]
        namespace = os.environ["E2E_INFRA_NAMESPACE"]
        group = os.environ.get("KAFKA_CONSUMER_GROUP", "analytic-api")
        topic = os.environ.get("KAFKA_EXPENSE_TOPIC", "budget-api.expense")

        _guard_local_database(database_url)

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
