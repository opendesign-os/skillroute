from typing import Any

from pydantic import BaseModel
from pydantic_settings import BaseSettings, SettingsConfigDict


class ModelConfig(BaseModel):
    name: str
    url: str
    model: str = ""
    key: str = ""
    query: str = "{text}"
    timeout: float = 30.0
    retries: int = 2
    batch: int = 10


class Settings(BaseSettings):
    model_config = SettingsConfigDict(env_prefix="ENCODER_")

    qdrant: dict[str, Any] = {"path": "qdrant"}
    collection: dict[str, Any] = {
        "quantization_config": {"scalar": {"type": "int8", "always_ram": True}},
        "hnsw_config": {"full_scan_threshold": 100},
        "optimizers_config": {"indexing_threshold": 1000},
    }
    models: list[ModelConfig] = []
    model: str = ""
    duplicate: float = 0.95
    cache: int = 10000
