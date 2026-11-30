import asyncio
import json
import sys
from pathlib import Path

import typer
import uvicorn
from fastapi import FastAPI
from qdrant_client import AsyncQdrantClient

from src.core.app import create
from src.core.config import Settings
from src.infrastructure.external.embedding import Embedder
from src.repositories.vectors import Store
from src.services.encoder import Encoder, UnknownModel

cli = typer.Typer(help="skillroute 编码服务", no_args_is_help=True)


def build() -> Encoder:
    settings = Settings()
    embedders = {config.name: Embedder(config) for config in settings.models}
    store = Store(AsyncQdrantClient(**settings.qdrant), settings.collection)
    return Encoder(store, embedders, settings.model, settings.duplicate, settings.cache)


def application() -> FastAPI:
    return create(build())


@cli.command(help="启动 HTTP 服务")
def serve(host: str = "127.0.0.1", port: int = 8100, workers: int = 1) -> None:
    uvicorn.run(
        "main:application", factory=True, host=host, port=port, workers=workers, app_dir=str(Path(__file__).parent)
    )


@cli.command(help="用指定模型重新编码全部技能，与默认模型的向量并存")
def reencode(model: str) -> None:
    try:
        count = asyncio.run(build().reencode(model))
    except (ValueError, UnknownModel) as error:
        typer.echo(error, err=True)
        raise typer.Exit(1) from error
    typer.echo(f"已用 {model} 重新编码 {count} 个技能")


@cli.command(help="删除指定模型的向量")
def drop(model: str) -> None:
    try:
        asyncio.run(build().drop(model))
    except (ValueError, UnknownModel) as error:
        typer.echo(error, err=True)
        raise typer.Exit(1) from error
    typer.echo(f"已删除 {model} 的向量")


@cli.command(help="输出接口契约")
def openapi() -> None:
    spec = json.dumps(create(None).openapi(), ensure_ascii=False, indent=2) + "\n"
    sys.stdout.buffer.write(spec.encode("utf-8"))


if __name__ == "__main__":
    cli()
