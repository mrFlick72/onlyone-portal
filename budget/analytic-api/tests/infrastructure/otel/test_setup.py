from fastapi import FastAPI
from opentelemetry.sdk.resources import Resource
from pytest import MonkeyPatch

from app.infrastructure.otel.setup import build_providers, setup_otel


def test_setup_is_a_no_op_when_disabled(monkeypatch: MonkeyPatch) -> None:
    monkeypatch.delenv("OTEL_ENABLED", raising=False)

    assert setup_otel(FastAPI()) is False


def test_providers_carry_the_service_name() -> None:
    resource = Resource.create({"service.name": "analytic-api"})

    tracer_provider, meter_provider, logger_provider = build_providers(resource)
    try:
        assert tracer_provider.resource.attributes["service.name"] == "analytic-api"
        assert logger_provider.resource.attributes["service.name"] == "analytic-api"
    finally:
        tracer_provider.shutdown()
        meter_provider.shutdown()
        logger_provider.shutdown()
