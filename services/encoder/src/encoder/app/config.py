from pathlib import Path
from typing import Any

import yaml
from pydantic import Field
from pydantic_settings import BaseSettings, PydanticBaseSettingsSource, SettingsConfigDict

from encoder.clients import Model


class Settings(BaseSettings):
    model_config = SettingsConfigDict(
        extra="forbid", env_ignore_empty=True, env_nested_delimiter="_", env_nested_max_split=1
    )

    host: str | None = None
    port: int | None = None
    model: str = Field(validation_alias="openai_model")
    models: list[Model] = []
    qdrant: dict[str, Any] = {}
    collection: dict[str, Any] = {
        "quantization_config": {"scalar": {"type": "int8", "always_ram": True}},
        "hnsw_config": {"full_scan_threshold": 100},
        "optimizers_config": {"indexing_threshold": 1000},
    }
    duplicate: float = 0.95
    cache: int = 10000

    @classmethod
    def settings_customise_sources(
        cls,
        settings_cls: type[BaseSettings],
        init_settings: PydanticBaseSettingsSource,
        env_settings: PydanticBaseSettingsSource,
        dotenv_settings: PydanticBaseSettingsSource,
        file_secret_settings: PydanticBaseSettingsSource,
    ) -> tuple[PydanticBaseSettingsSource, ...]:
        return env_settings, init_settings


class Server(Settings):
    host: str
    port: int


def load[T: Settings](path: Path, kind: type[T]) -> T:
    values = yaml.safe_load(path.read_text(encoding="utf-8")) if path.is_file() else None
    return kind(**(values or {}))
