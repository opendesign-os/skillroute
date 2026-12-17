import asyncio

import numpy as np
from openai import AsyncOpenAI
from pydantic import BaseModel, ConfigDict


class Model(BaseModel):
    model_config = ConfigDict(extra="forbid")

    name: str
    url: str = ""
    model: str = ""
    key: str = ""
    query: str = "{text}"
    timeout: float = 30.0
    retries: int = 2
    batch: int = 10
    concurrency: int = 4


class Embedder:
    def __init__(self, model: Model) -> None:
        self.name = model.name
        self.model = model.model or model.name
        self.query = model.query
        self.batch = model.batch
        self.slots = asyncio.Semaphore(model.concurrency)
        self.client = AsyncOpenAI(
            base_url=model.url or None, api_key=model.key or None, timeout=model.timeout, max_retries=model.retries
        )

    async def fetch(self, texts: list[str]) -> list[list[float]]:
        async with self.slots:
            response = await self.client.embeddings.create(model=self.model, input=texts, encoding_format="float")
        return [item.embedding for item in sorted(response.data, key=lambda item: item.index)]

    async def encode(self, texts: list[str]) -> np.ndarray:
        chunks = [texts[start : start + self.batch] for start in range(0, len(texts), self.batch)]
        rows = [row for chunk in await asyncio.gather(*(self.fetch(chunk) for chunk in chunks)) for row in chunk]
        matrix = np.asarray(rows, dtype=np.float32)
        norms = np.linalg.norm(matrix, axis=1, keepdims=True)
        return np.divide(matrix, norms, out=np.zeros_like(matrix), where=norms > 0)
