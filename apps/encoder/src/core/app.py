import tomllib
from pathlib import Path

from fastapi import FastAPI

from src.api.middlewares import errors
from src.api.routes import contract
from src.api.routes.router import router
from src.services.encoder import Encoder

PROJECT = tomllib.loads((Path(__file__).resolve().parents[2] / "pyproject.toml").read_text(encoding="utf-8"))["project"]


def create(encoder: Encoder | None) -> FastAPI:
    app = FastAPI(title="skillroute encoder", version=PROJECT["version"])
    app.state.encoder = encoder
    app.include_router(router)
    errors.install(app)
    contract.install(app)
    return app
