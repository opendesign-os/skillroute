from pathlib import Path
from typing import Any

import yaml
from pydantic import BaseModel, ConfigDict

from encoder.clients import Model


class Settings(BaseModel):
    model_config = ConfigDict(extra="forbid")

    models: list[Model] = []
    model: str = ""
    qdrant: dict[str, Any] = {"path": "qdrant"}
    collection: dict[str, Any] = {
        "quantization_config": {"scalar": {"type": "int8", "always_ram": True}},
        "hnsw_config": {"full_scan_threshold": 100},
        "optimizers_config": {"indexing_threshold": 1000},
    }
    duplicate: float = 0.95
    cache: int = 10000


def load(path: Path) -> Settings:
    return Settings.model_validate(yaml.safe_load(path.read_text(encoding="utf-8")) or {})
