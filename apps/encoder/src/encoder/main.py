import asyncio
import json
import os
import sys
from collections.abc import Awaitable, Callable
from pathlib import Path
from typing import Annotated

import typer
import uvicorn

from encoder.app import CONFIG, DEFAULT, build, create
from encoder.services import Encoder, Missing

cli = typer.Typer(help="skillroute 编码服务", no_args_is_help=True)
Config = Annotated[Path, typer.Option("--config", help="配置文件")]


def run(command: Callable[[Encoder], Awaitable[object]], path: Path) -> object:
    try:
        return asyncio.run(command(build(path)))
    except (OSError, ValueError, Missing) as error:
        typer.echo(error, err=True)
        raise typer.Exit(1) from error


@cli.command(help="启动 HTTP 服务")
def serve(config: Config = DEFAULT, host: str = "127.0.0.1", port: int = 8100, workers: int = 1) -> None:
    os.environ[CONFIG] = str(config.resolve())
    uvicorn.run("encoder.app:application", factory=True, host=host, port=port, workers=workers)


@cli.command(help="用指定模型重新编码全部技能，与默认模型的向量并存")
def reencode(model: str, config: Config = DEFAULT) -> None:
    count = run(lambda encoder: encoder.reencode(model), config)
    typer.echo(f"已用 {model} 重新编码 {count} 个技能")


@cli.command(help="删除指定模型的向量")
def drop(model: str, config: Config = DEFAULT) -> None:
    run(lambda encoder: encoder.drop(model), config)
    typer.echo(f"已删除 {model} 的向量")


@cli.command(help="输出接口契约")
def openapi() -> None:
    spec = json.dumps(create(None).openapi(), ensure_ascii=False, indent=2) + "\n"
    sys.stdout.buffer.write(spec.encode("utf-8"))
