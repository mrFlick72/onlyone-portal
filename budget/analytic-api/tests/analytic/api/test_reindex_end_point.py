import threading
from concurrent.futures import ThreadPoolExecutor
from typing import Generator, List, Tuple

import pytest
from dependency_injector import providers
from fastapi.testclient import TestClient

from app.server import app, application_container


class FakeReindexService:
    def __init__(self, imported: int) -> None:
        self.imported = imported
        self.calls: List[Tuple[int, int]] = []

    def reindex(self, from_year: int, to_year: int) -> int:
        self.calls.append((from_year, to_year))
        return self.imported


@pytest.fixture
def client() -> TestClient:
    return TestClient(app)


@pytest.fixture
def fake_service() -> Generator[FakeReindexService, None, None]:
    service = FakeReindexService(imported=7)
    provider = application_container.analytic_config_container.expense_reindex_service
    provider.override(providers.Object(service))
    yield service
    provider.reset_override()


def test_reindex_returns_imported_count(client: TestClient, fake_service: FakeReindexService) -> None:
    response = client.post(
        "/api/analytic/budget/expense/reindex",
        json={"fromYear": 2024, "toYear": 2026},
    )

    assert response.status_code == 200
    assert response.json() == {"imported": 7}
    assert fake_service.calls == [(2024, 2026)]


def test_reindex_rejects_inverted_range(client: TestClient, fake_service: FakeReindexService) -> None:
    response = client.post(
        "/api/analytic/budget/expense/reindex",
        json={"fromYear": 2026, "toYear": 2024},
    )

    assert response.status_code == 422
    assert fake_service.calls == []


def test_reindex_rejects_too_wide_range(client: TestClient, fake_service: FakeReindexService) -> None:
    response = client.post(
        "/api/analytic/budget/expense/reindex",
        json={"fromYear": 2000, "toYear": 2026},
    )

    assert response.status_code == 422


class BlockingReindexService:
    def __init__(self) -> None:
        self.started = threading.Event()
        self.release = threading.Event()

    def reindex(self, from_year: int, to_year: int) -> int:
        self.started.set()
        self.release.wait(timeout=10)
        return 1


def test_health_answers_while_a_reindex_is_running() -> None:
    service = BlockingReindexService()
    provider = application_container.analytic_config_container.expense_reindex_service
    provider.override(providers.Object(service))
    try:
        # the `with` block makes both requests share one event loop, as in uvicorn
        with TestClient(app) as client, ThreadPoolExecutor(max_workers=2) as pool:
            try:
                reindex = pool.submit(
                    client.post,
                    "/api/analytic/budget/expense/reindex",
                    json={"fromYear": 2024, "toYear": 2026},
                )
                assert service.started.wait(timeout=5)

                health = pool.submit(client.get, "/health").result(timeout=2)

                assert health.status_code == 200
                assert not reindex.done()
            finally:
                service.release.set()
            assert reindex.result(timeout=5).json() == {"imported": 1}
    finally:
        provider.reset_override()
