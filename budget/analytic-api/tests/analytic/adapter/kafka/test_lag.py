import pytest

from app.analytic.adapter.kafka.lag import parse_total_lag, wait_until_drained

TOPIC = "budget-api.expense"
HEADER = (
    "GROUP           TOPIC              PARTITION  CURRENT-OFFSET  LOG-END-OFFSET  LAG             "
    "CONSUMER-ID                                  HOST            CLIENT-ID\n"
)


def row(topic: str, partition: int, current: str, end: str, lag: str) -> str:
    return (
        f"analytic-api    {topic} {partition:<10} {current:<15} {end:<15} {lag:<15} "
        "rdkafka-b964736f-8662-4067-92c0-101689010e67 /10.244.0.117   rdkafka\n"
    )


def describe(*rows: str) -> str:
    return "\n" + HEADER + "".join(rows)


def test_sums_lag_over_partitions() -> None:
    out = describe(row(TOPIC, 0, "5", "5", "0"), row(TOPIC, 1, "2", "5", "3"))
    assert parse_total_lag(out, TOPIC) == 3


def test_all_zero_lag() -> None:
    out = describe(row(TOPIC, 0, "5", "5", "0"), row(TOPIC, 1, "7", "7", "0"))
    assert parse_total_lag(out, TOPIC) == 0


def test_never_written_partition_counts_as_zero() -> None:
    assert parse_total_lag(describe(row(TOPIC, 0, "-", "0", "-")), TOPIC) == 0


def test_unconsumed_written_partition_is_not_drained() -> None:
    assert parse_total_lag(describe(row(TOPIC, 0, "-", "4", "-")), TOPIC) is None


def test_other_topic_only_is_not_drained() -> None:
    assert parse_total_lag(describe(row("other.topic", 0, "1", "1", "0")), TOPIC) is None


def test_ignores_rows_of_other_topics() -> None:
    out = describe(row("other.topic", 0, "1", "9", "8"), row(TOPIC, 0, "5", "5", "0"))
    assert parse_total_lag(out, TOPIC) == 0


def test_group_does_not_exist_old_wording() -> None:
    assert parse_total_lag("Consumer group 'analytic-api' does not exist.", TOPIC) is None


def test_group_not_found_real_output() -> None:
    out = (
        "\nError: Executing consumer group command failed due to "
        "org.apache.kafka.common.errors.GroupIdNotFoundException: Group no-such-group not found.\n"
        "java.util.concurrent.ExecutionException: ...\n"
    )
    assert parse_total_lag(out, TOPIC) is None


def test_wait_until_drained_returns_when_lag_reaches_zero() -> None:
    outputs = iter([describe(row(TOPIC, 0, "3", "5", "2")), describe(row(TOPIC, 0, "5", "5", "0"))])
    wait_until_drained(lambda: next(outputs), TOPIC, timeout_s=5, poll_s=0.01)


def test_wait_until_drained_times_out() -> None:
    out = describe(row(TOPIC, 0, "4", "5", "1"))
    with pytest.raises(TimeoutError, match="LAG"):
        wait_until_drained(lambda: out, TOPIC, timeout_s=0.2, poll_s=0.05)


def test_wait_until_drained_treats_runner_failure_as_not_drained() -> None:
    def boom() -> str:
        raise OSError("kubectl not found")

    with pytest.raises(TimeoutError, match="kubectl not found"):
        wait_until_drained(boom, TOPIC, timeout_s=0.2, poll_s=0.05)
