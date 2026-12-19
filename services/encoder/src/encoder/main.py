import asyncio
import json
import os
import sys
from collections.abc import Awaitable, Callable
from pathlib import Path
from typing import Annotated

import typer
import uvicorn
from dotenv import load_dotenv
from openai import OpenAIError

from encoder.app import CONFIG, DEFAULT, LOGGING, Server, build, create, load
from encoder.services import Encoder, Missing

load_dotenv(".env")
load_dotenv("../../.env")
cli = typer.Typer(help="skillroute encoder", no_args_is_help=True)
Config = Annotated[Path, typer.Option("--config", help="Configuration file")]


def run(command: Callable[[Encoder], Awaitable[object]], path: Path) -> object:
    try:
        return asyncio.run(command(build(path)))
    except (OSError, ValueError, OpenAIError, Missing) as error:
        typer.echo(error, err=True)
        raise typer.Exit(1) from error


@cli.command(help="Serve the HTTP API")
def serve(config: Config = DEFAULT, workers: int = 1) -> None:
    try:
        settings = load(config, Server)
    except (OSError, ValueError) as error:
        typer.echo(error, err=True)
        raise typer.Exit(1) from error
    os.environ[CONFIG] = str(config.resolve())
    uvicorn.run(
        "encoder.app:application",
        factory=True,
        host=settings.host,
        port=settings.port,
        workers=workers,
        log_config=LOGGING,
    )


@cli.command(help="Re-encode every skill with the given model, alongside the default model's vectors")
def reencode(model: str, config: Config = DEFAULT) -> None:
    count = run(lambda encoder: encoder.reencode(model), config)
    typer.echo(f"Re-encoded {count} skills with {model}")


@cli.command(help="Delete the vectors of the given model")
def drop(model: str, config: Config = DEFAULT) -> None:
    run(lambda encoder: encoder.drop(model), config)
    typer.echo(f"Deleted the vectors of {model}")


@cli.command(help="Print the API contract")
def openapi() -> None:
    spec = json.dumps(create(DEFAULT).openapi(), ensure_ascii=False, indent=2) + "\n"
    sys.stdout.buffer.write(spec.encode("utf-8"))
