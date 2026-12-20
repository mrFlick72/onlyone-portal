from typing import Any, List
from unittest.mock import MagicMock

import pytest

from app.analytic import purge

TOPIC = "budget-api.expense"


def describe_with_lag(lag: int) -> str:
    return (
        "GROUP TOPIC PARTITION CURRENT-OFFSET LOG-END-OFFSET LAG CONSUMER-ID HOST CLIENT-ID\n"
        f"analytic-api {TOPIC} 0 5 {5 + lag} {lag} rdkafka /10.0.0.1 rdkafka\n"
    )


@pytest.fixture
def env(monkeypatch: pytest.MonkeyPatch) -> None:
    for name, value in {
        "PURGE_USER_NAME": "alice",
        "DATABASE_URL": "postgresql://u:p@localhost:5432/analytic",
        "E2E_KUBE_CONTEXT": "kind-qa",
        "E2E_INFRA_NAMESPACE": "qa-infra",
    }.items():
        monkeypatch.setenv(name, value)
    monkeypatch.setattr("app.analytic.adapter.kafka.lag.time.sleep", lambda _s: None)


def test_main_purges_only_after_drained(
    env: None, monkeypatch: pytest.MonkeyPatch, capsys: pytest.CaptureFixture[str]
) -> None:
    events: List[Any] = []
    lags = iter([2, 0])

    def fake_describe(context: str, namespace: str, group: str) -> str:
        lag = next(lags)
        events.append(("describe", lag))
        return describe_with_lag(lag)

    repo = MagicMock()
    repo.purge_user.side_effect = lambda user: events.append(("purge", user)) or 3
    monkeypatch.setattr(purge, "kubectl_describe", fake_describe)
    monkeypatch.setattr(purge, "PostgresExpenseProjectionRepository", lambda url: repo)

    assert purge.main() == 0

    assert events == [("describe", 2), ("describe", 0), ("purge", "alice")]
    assert "analytic-api purged 3 expenses for alice" in capsys.readouterr().out


def test_main_refuses_remote_database(env: None, monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setenv("DATABASE_URL", "postgresql://u:p@postgres-postgresql.qa-infra:5432/analytic")
    repo = MagicMock()
    monkeypatch.setattr(purge, "PostgresExpenseProjectionRepository", lambda url: repo)
    monkeypatch.setattr(purge, "kubectl_describe", lambda *a: describe_with_lag(0))

    assert purge.main() == 1
    repo.purge_user.assert_not_called()


@pytest.mark.parametrize(
    "database_url",
    [
        "postgresql://u:p@localhost:5432/analytic?host=evil.example",
        "postgresql://u:p@localhost:5432/analytic?hostaddr=10.0.0.9",
        "postgresql://u:p@localhost:5432/analytic?host=evil.example&hostaddr=10.0.0.9",
        "postgresql://u:p@localhost,evil.example:5432/analytic",
        "postgresql://u:p@localhost:5432/analytic?service=qa",
        "postgresql://u:p@/analytic",
        "host=localhost hostaddr=10.0.0.9 dbname=analytic",
        "host=localhost,evil.example dbname=analytic",
        "dbname=analytic",
    ],
)
def test_main_refuses_dsns_that_reach_a_non_local_server(
    env: None, monkeypatch: pytest.MonkeyPatch, database_url: str
) -> None:
    monkeypatch.setenv("DATABASE_URL", database_url)
    repo = MagicMock()
    monkeypatch.setattr(purge, "PostgresExpenseProjectionRepository", lambda url: repo)
    monkeypatch.setattr(purge, "kubectl_describe", lambda *a: describe_with_lag(0))

    assert purge.main() == 1
    repo.purge_user.assert_not_called()


@pytest.mark.parametrize(
    "database_url",
    [
        "postgresql://u:p@localhost:5432/analytic?sslmode=disable",
        "postgresql://u:p@127.0.0.1:5432/analytic?hostaddr=127.0.0.1",
        "host=localhost port=5432 dbname=analytic user=u password=p",
    ],
)
def test_main_accepts_local_dsns(env: None, monkeypatch: pytest.MonkeyPatch, database_url: str) -> None:
    monkeypatch.setenv("DATABASE_URL", database_url)
    repo = MagicMock()
    repo.purge_user.return_value = 0
    monkeypatch.setattr(purge, "PostgresExpenseProjectionRepository", lambda url: repo)
    monkeypatch.setattr(purge, "kubectl_describe", lambda *a: describe_with_lag(0))

    assert purge.main() == 0
    repo.purge_user.assert_called_once_with("alice")


def test_main_exits_1_and_does_not_purge_when_not_drained(
    env: None, monkeypatch: pytest.MonkeyPatch
) -> None:
    repo = MagicMock()
    monkeypatch.setattr(purge, "PostgresExpenseProjectionRepository", lambda url: repo)
    monkeypatch.setattr(purge, "kubectl_describe", lambda *a: describe_with_lag(1))
    monkeypatch.setattr(purge, "DRAIN_TIMEOUT_S", 0.05)

    assert purge.main() == 1
    repo.purge_user.assert_not_called()
