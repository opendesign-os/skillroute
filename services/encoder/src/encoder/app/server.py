import os
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager
from importlib.metadata import version
from pathlib import Path

from fastapi import FastAPI
from qdrant_client import AsyncQdrantClient

from encoder import api
from encoder.app import telemetry
from encoder.app.config import Settings, load
from encoder.clients import Embedder, Model
from encoder.repositories import Store
from encoder.services import Encoder

CONFIG = "ENCODER_CONFIG"
DEFAULT = Path("config.yaml")


def build(path: Path) -> Encoder:
    settings = load(path, Settings)
    embedders = {model.name: Embedder(model) for model in [Model(name=settings.model), *settings.models]}
    store = Store(AsyncQdrantClient(**settings.qdrant), settings.collection)
    return Encoder(store, embedders, default=settings.model, duplicate=settings.duplicate, cache=settings.cache)


def create(path: Path) -> FastAPI:
    @asynccontextmanager
    async def lifespan(app: FastAPI) -> AsyncIterator[None]:
        telemetry.instrument()
        app.state.encoder = build(path)
        yield

    app = FastAPI(
        title="skillroute encoder",
        version=version("skillroute-encoder"),
        lifespan=lifespan,
        docs_url=None,
        redoc_url=None,
        telemetry={"auto_configure": True},
    )
    api.install(app)
    return app


def application() -> FastAPI:
    os.environ.setdefault("OTEL_SERVICE_NAME", telemetry.SERVICE)
    return create(Path(os.environ.get(CONFIG, DEFAULT)))
