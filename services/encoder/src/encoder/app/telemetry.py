import os

from opentelemetry.instrumentation.grpc import GrpcAioInstrumentorClient
from opentelemetry.instrumentation.httpx import HTTPX2ClientInstrumentor, HTTPXClientInstrumentor
from opentelemetry.instrumentation.logging import LoggingInstrumentor
from opentelemetry.instrumentation.openai_v2 import OpenAIInstrumentor

SERVICE = "skillroute-encoder"

LOGGING = {
    "version": 1,
    "disable_existing_loggers": False,
    "formatters": {
        "default": {
            "format": "time=%(asctime)s level=%(levelname)s logger=%(name)s msg=%(message)s "
            "trace_id=%(otelTraceID)s span_id=%(otelSpanID)s",
            "defaults": {"otelTraceID": "0", "otelSpanID": "0"},
        },
    },
    "handlers": {"default": {"class": "logging.StreamHandler", "formatter": "default", "stream": "ext://sys.stderr"}},
    "loggers": {"uvicorn": {"handlers": ["default"], "level": "INFO"}},
}


def instrument() -> None:
    if os.environ.get("OTEL_SDK_DISABLED", "").strip().lower() == "true":
        return
    HTTPXClientInstrumentor().instrument()
    HTTPX2ClientInstrumentor().instrument()
    GrpcAioInstrumentorClient().instrument()
    OpenAIInstrumentor().instrument()
    LoggingInstrumentor().instrument(inject_trace_context=True)
