"""OpenTelemetry for analytic-api: traces, metrics and logs over OTLP/HTTP.

Off unless OTEL_ENABLED=true. The exporters read the standard OTEL_* variables, chiefly
OTEL_EXPORTER_OTLP_ENDPOINT (e.g. http://otel-collector:4318) and OTEL_SERVICE_NAME.
When on, incoming FastAPI requests, Postgres queries and outgoing httpx calls get spans, and
every stdlib log record is also exported, carrying the current trace and span ids.
"""
import logging
import os

from fastapi import FastAPI
from opentelemetry import metrics, trace
from opentelemetry.exporter.otlp.proto.http.log_exporter import OTLPLogExporter
from opentelemetry.exporter.otlp.proto.http.metric_exporter import OTLPMetricExporter
from opentelemetry.exporter.otlp.proto.http.trace_exporter import OTLPSpanExporter
from opentelemetry.instrumentation.fastapi import FastAPIInstrumentor
from opentelemetry.instrumentation.httpx import HTTPXClientInstrumentor
from opentelemetry.instrumentation.logging.handler import LoggingHandler
from opentelemetry.instrumentation.psycopg import PsycopgInstrumentor
from opentelemetry.logs import set_logger_provider
from opentelemetry.sdk.logs import LoggerProvider
from opentelemetry.sdk.logs.export import BatchLogRecordProcessor
from opentelemetry.sdk.metrics import MeterProvider
from opentelemetry.sdk.metrics.export import PeriodicExportingMetricReader
from opentelemetry.sdk.resources import Resource
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import BatchSpanProcessor

DEFAULT_SERVICE_NAME = "analytic-api"

logger = logging.getLogger(__name__)


def otel_enabled() -> bool:
    return os.getenv("OTEL_ENABLED", "false").lower() == "true"


def build_providers(resource: Resource) -> tuple[TracerProvider, MeterProvider, LoggerProvider]:
    tracer_provider = TracerProvider(resource=resource)
    tracer_provider.add_span_processor(BatchSpanProcessor(OTLPSpanExporter()))
    meter_provider = MeterProvider(resource=resource, metric_readers=[PeriodicExportingMetricReader(OTLPMetricExporter())])
    logger_provider = LoggerProvider(resource=resource)
    logger_provider.add_log_record_processor(BatchLogRecordProcessor(OTLPLogExporter()))
    return tracer_provider, meter_provider, logger_provider


def setup_otel(app: FastAPI) -> bool:
    """Wires OpenTelemetry into the process and the app. Returns whether it is on."""
    if not otel_enabled():
        return False

    resource = Resource.create({"service.name": os.getenv("OTEL_SERVICE_NAME", DEFAULT_SERVICE_NAME)})
    tracer_provider, meter_provider, logger_provider = build_providers(resource)
    trace.set_tracer_provider(tracer_provider)
    metrics.set_meter_provider(meter_provider)
    set_logger_provider(logger_provider)

    # the liveness probe hits /health every second: no span for it
    FastAPIInstrumentor.instrument_app(app, excluded_urls="health")
    PsycopgInstrumentor().instrument()
    HTTPXClientInstrumentor().instrument()
    logging.getLogger().addHandler(LoggingHandler(logger_provider=logger_provider))

    logger.info("OpenTelemetry enabled")
    return True
