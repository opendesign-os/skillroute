import os
from importlib.metadata import version
from pathlib import Path

from fastapi import FastAPI
from qdrant_client import AsyncQdrantClient

from encoder import api
from encoder.app.config import load
from encoder.clients import Embedder
from encoder.repositories import Store
from encoder.services import Encoder

CONFIG = "ENCODER_CONFIG"
DEFAULT = Path("encoder.yaml")


def build(path: Path) -> Encoder:
    settings = load(path)
    embedders = {model.name: Embedder(model) for model in settings.models}
    store = Store(AsyncQdrantClient(**settings.qdrant), settings.collection)
    return Encoder(store, embedders, default=settings.model, duplicate=settings.duplicate, cache=settings.cache)


def create(encoder: Encoder | None) -> FastAPI:
    app = FastAPI(title="skillroute encoder", version=version("skillroute-encoder"))
    app.state.encoder = encoder
    api.install(app)
    return app


def application() -> FastAPI:
    return create(build(Path(os.environ.get(CONFIG, DEFAULT))))
