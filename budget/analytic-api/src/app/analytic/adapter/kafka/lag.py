import subprocess
import time
from typing import Callable, Optional

_MISSING_GROUP_MARKERS = ("GroupIdNotFoundException", "does not exist")
_DESCRIBE_TAIL_CHARS = 2000


def parse_total_lag(describe_output: str, topic: str) -> Optional[int]:
    """Sum the LAG column for `topic` in `kafka-consumer-groups.sh --describe` output.

    Returns None when the Projection cannot be proven Drained: group missing, no row
    for the topic, or a partition with data that the group has never committed on."""
    if any(marker in describe_output for marker in _MISSING_GROUP_MARKERS):
        return None

    columns: Optional[list[str]] = None
    total = 0
    found = False
    for line in describe_output.splitlines():
        fields = line.split()
        if not fields:
            continue
        if fields[0] == "GROUP":
            columns = fields
            continue
        if columns is None or len(fields) < len(columns) - 3:
            continue
        # CONSUMER-ID/HOST/CLIENT-ID may be blank, so index by header position
        # for the leading columns only.
        row = dict(zip(columns, fields))
        if row.get("TOPIC") != topic:
            continue
        lag, log_end = row.get("LAG"), row.get("LOG-END-OFFSET")
        if lag is None or log_end is None:
            return None
        if lag == "-":
            if log_end != "0":
                return None
            lag = "0"
        try:
            total += int(lag)
        except ValueError:
            return None
        found = True
    return total if found else None


def wait_until_drained(
    run_describe: Callable[[], str],
    topic: str,
    timeout_s: float = 60,
    poll_s: float = 1,
) -> None:
    deadline = time.monotonic() + timeout_s
    last = ""
    while True:
        try:
            last = run_describe()
        except Exception as error:  # kubectl itself could not run: not Drained
            last = f"describe failed: {error}"
        if parse_total_lag(last, topic) == 0:
            return
        if time.monotonic() >= deadline:
            raise TimeoutError(
                f"{topic} not drained after {timeout_s}s; last describe output:\n"
                f"{last.strip()[-_DESCRIBE_TAIL_CHARS:]}"
            )
        time.sleep(poll_s)


def kubectl_describe(context: str, namespace: str, group: str) -> str:
    """Combined stdout+stderr of the consumer-group describe; never raises on a
    non-zero exit (a missing group exits non-zero and is parsed as not Drained)."""
    result = subprocess.run(
        [
            "kubectl", "--context", context, "-n", namespace,
            "exec", "-c", "kafka", "kafka-controller-0", "--",
            "kafka-consumer-groups.sh", "--bootstrap-server", "localhost:9092",
            "--describe", "--group", group,
        ],
        capture_output=True,
        text=True,
        timeout=60,
        check=False,
    )
    return result.stdout + result.stderr
