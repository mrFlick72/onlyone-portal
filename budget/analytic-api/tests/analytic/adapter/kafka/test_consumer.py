import json
from typing import Any, List, Optional
from unittest.mock import MagicMock, patch

import pytest
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import SimpleSpanProcessor
from opentelemetry.sdk.trace.export.in_memory_span_exporter import InMemorySpanExporter

from app.analytic.adapter.kafka.consumer import (
    BudgetExpenseConsumer,
    BudgetExpenseEventHandler,
    MalformedEventError,
)
from app.analytic.domain.expense import ProjectedExpense, TagTotal, YearTotal
from app.analytic.domain.repository import ExpenseProjectionRepository


class RecordingRepository(ExpenseProjectionRepository):
    def __init__(self) -> None:
        self.saved: List[ProjectedExpense] = []
        self.deleted: List[str] = []

    def save(self, expense: ProjectedExpense) -> None:
        self.saved.append(expense)

    def delete(self, expense_id: str) -> None:
        self.deleted.append(expense_id)

    def total_by_tag(
        self, user_name: str, year: int, month: Optional[int], tag_keys: List[str]
    ) -> List[TagTotal]:
        return []

    def total_by_year(
        self, user_name: str, from_year: int, to_year: int, tag_key: Optional[str]
    ) -> List[YearTotal]:
        return []


def event(action: str) -> dict:
    return {
        "action": action,
        "payload": {
            "id": "exp-1",
            "userName": "jane",
            "date": "15/02/2026",
            "amount": "12.50",
            "note": "groceries",
            "tags": [
                {"key": "food", "value": "Food"},
                {"key": "car", "value": "Car"},
            ],
        },
    }


def test_create_event_saves_projected_expense() -> None:
    repository = RecordingRepository()
    BudgetExpenseEventHandler(repository).handle(event("CREATE"))

    assert repository.deleted == []
    assert len(repository.saved) == 1
    saved = repository.saved[0]
    assert saved.id == "exp-1"
    assert saved.user_name == "jane"
    assert saved.date.formatted_date() == "15/02/2026"
    assert saved.amount.stringify_amount() == "12.50"
    assert saved.note == "groceries"
    assert [(tag.key, tag.value) for tag in saved.tags] == [
        ("food", "Food"),
        ("car", "Car"),
    ]


def test_update_event_saves_projected_expense() -> None:
    repository = RecordingRepository()
    BudgetExpenseEventHandler(repository).handle(event("UPDATE"))

    assert len(repository.saved) == 1
    assert repository.deleted == []


def test_delete_event_removes_by_id() -> None:
    repository = RecordingRepository()
    BudgetExpenseEventHandler(repository).handle(event("DELETE"))

    assert repository.saved == []
    assert repository.deleted == ["exp-1"]


def test_missing_tags_yields_no_tags() -> None:
    repository = RecordingRepository()
    payload = event("CREATE")
    del payload["payload"]["tags"]

    BudgetExpenseEventHandler(repository).handle(payload)

    assert repository.saved[0].tags == []


@pytest.mark.parametrize(
    "bad_event",
    [
        {"action": "ARCHIVE", "payload": {"id": "exp-1"}},  # unknown action
        {"payload": {"id": "exp-1"}},                        # missing action
        {"action": "CREATE"},                                # missing payload
        {"action": "DELETE", "payload": {}},                 # delete without id
        {"action": "CREATE", "payload": {"id": "exp-1"}},    # incomplete payload (no date/amount)
    ],
)
def test_malformed_events_raise_and_touch_nothing(bad_event: dict) -> None:
    repository = RecordingRepository()

    with pytest.raises(MalformedEventError):
        BudgetExpenseEventHandler(repository).handle(bad_event)

    assert repository.saved == []
    assert repository.deleted == []


class _Message:
    def __init__(self, value: bytes, headers: Any = None) -> None:
        self._value = value
        self._headers = headers

    def value(self) -> bytes:
        return self._value

    def headers(self) -> Any:
        if isinstance(self._headers, Exception):
            raise self._headers
        return self._headers


def _consumer_with(repository: ExpenseProjectionRepository) -> tuple[BudgetExpenseConsumer, MagicMock]:
    with patch("app.analytic.adapter.kafka.consumer.Consumer") as mock_consumer_cls:
        consumer = BudgetExpenseConsumer(
            BudgetExpenseEventHandler(repository), "broker:9092", "topic", "group"
        )
    return consumer, mock_consumer_cls.return_value


def test_consume_applies_and_commits_valid_event() -> None:
    repository = RecordingRepository()
    consumer, kafka = _consumer_with(repository)

    consumer._consume(_Message(json.dumps(event("CREATE")).encode()))

    assert len(repository.saved) == 1
    kafka.commit.assert_called_once()


def test_consume_skips_and_commits_invalid_json() -> None:
    repository = RecordingRepository()
    consumer, kafka = _consumer_with(repository)

    consumer._consume(_Message(b"not-json"))

    assert repository.saved == []
    kafka.commit.assert_called_once()


def test_consume_skips_and_commits_malformed_event() -> None:
    repository = RecordingRepository()
    consumer, kafka = _consumer_with(repository)

    consumer._consume(_Message(json.dumps({"action": "CREATE"}).encode()))

    assert repository.saved == []
    kafka.commit.assert_called_once()


def test_consume_does_not_commit_on_transient_repository_failure() -> None:
    class FailingRepository(RecordingRepository):
        def save(self, expense: ProjectedExpense) -> None:
            raise RuntimeError("database is down")

    consumer, kafka = _consumer_with(FailingRepository())

    consumer._consume(_Message(json.dumps(event("CREATE")).encode()))

    kafka.commit.assert_not_called()


TRACE_ID = "0af7651916cd43dd8448eb211c80319c"
PARENT_SPAN_ID = "b7ad6b7169203331"
TRACEPARENT = f"00-{TRACE_ID}-{PARENT_SPAN_ID}-01".encode()


@pytest.fixture
def spans(monkeypatch: pytest.MonkeyPatch) -> InMemorySpanExporter:
    # the global tracer provider can be set only once per process: replace the module's tracer
    exporter = InMemorySpanExporter()
    provider = TracerProvider()
    provider.add_span_processor(SimpleSpanProcessor(exporter))
    monkeypatch.setattr("app.analytic.adapter.kafka.consumer.tracer", provider.get_tracer("test"))
    return exporter


@pytest.mark.parametrize(
    "headers",
    [
        [("traceparent", TRACEPARENT)],
        # headers that cannot be read do not hide the one that can
        [("null", None), ("binary", b"\xff\xfe"), ("traceparent", TRACEPARENT)],
    ],
)
def test_consume_continues_the_trace_of_the_record(spans: InMemorySpanExporter, headers: Any) -> None:
    repository = RecordingRepository()
    consumer, kafka = _consumer_with(repository)

    consumer._consume(_Message(json.dumps(event("CREATE")).encode(), headers))

    (span,) = spans.get_finished_spans()
    assert span.name == "topic process"
    assert f"{span.context.trace_id:032x}" == TRACE_ID
    assert span.parent is not None
    assert f"{span.parent.span_id:016x}" == PARENT_SPAN_ID
    assert not span.links
    assert len(repository.saved) == 1
    kafka.commit.assert_called_once()


@pytest.mark.parametrize(
    "headers",
    [
        None,
        [],
        [("other", b"value")],
        [("traceparent", None)],
        [("traceparent", b"")],
        [("traceparent", b"not-a-traceparent")],
        [("traceparent", b"\xff\xfe")],
        [("traceparent", b"00-" + b"0" * 32 + b"-" + b"0" * 16 + b"-01")],
        [("traceparent", 42)],
        ["not-a-pair"],
        RuntimeError("headers cannot be read"),
    ],
)
def test_consume_without_a_usable_parent_starts_its_own_trace(spans: InMemorySpanExporter, headers: Any) -> None:
    repository = RecordingRepository()
    consumer, kafka = _consumer_with(repository)

    consumer._consume(_Message(json.dumps(event("CREATE")).encode(), headers))

    (span,) = spans.get_finished_spans()
    assert span.parent is None
    assert len(repository.saved) == 1
    kafka.commit.assert_called_once()
