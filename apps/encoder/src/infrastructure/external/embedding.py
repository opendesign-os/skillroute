import asyncio
import json

import httpx2
import numpy as np
from openai import AsyncOpenAI

from src.core.config import ModelConfig


class Embedder:
    def __init__(self, config: ModelConfig, http: httpx2.AsyncClient | None = None) -> None:
        self.name = config.name
        self.model = config.model or config.name
        self.query = config.query
        self.batch = config.batch
        self.client = AsyncOpenAI(
            base_url=config.url,
            api_key=config.key or "EMPTY",
            timeout=config.timeout,
            max_retries=config.retries,
            http_client=http,
        )

    async def fetch(self, texts: list[str]) -> list[list[float]]:
        raw = await self.client.embeddings.with_raw_response.create(
            model=self.model, input=texts, encoding_format="float"
        )
        data = sorted(json.loads(raw.content)["data"], key=lambda item: item["index"])
        return [item["embedding"] for item in data]

    async def encode(self, texts: list[str]) -> np.ndarray:
        chunks = [texts[start : start + self.batch] for start in range(0, len(texts), self.batch)]
        rows = [row for chunk in await asyncio.gather(*(self.fetch(chunk) for chunk in chunks)) for row in chunk]
        matrix = np.asarray(rows, dtype=np.float32)
        norms = np.linalg.norm(matrix, axis=1, keepdims=True)
        return np.divide(matrix, norms, out=np.zeros_like(matrix), where=norms > 0)
