import asyncio
import json
import zlib

import httpx2
import numpy as np

from encoder.api.app import create
from encoder.config import ModelConfig
from encoder.domain.skill import Skill
from encoder.infrastructure.embedding import Embedder
from encoder.service.encoder import Encoder


def bag(text: str, dims: int) -> list[float]:
    vector = np.zeros(dims, dtype=np.float32)
    for word in text.lower().split():
        vector[zlib.crc32(word.encode()) % dims] += 1
    return vector.tolist()


class Upstream:
    def __init__(self, dims: int = 256, status: int = 200, delay: float = 0.0) -> None:
        self.dims = dims
        self.status = status
        self.delay = delay
        self.texts: list[str] = []
        self.active = 0
        self.peak = 0

    async def __call__(self, request: httpx2.Request) -> httpx2.Response:
        self.active += 1
        self.peak = max(self.peak, self.active)
        try:
            await asyncio.sleep(self.delay)
            if self.status != 200:
                return httpx2.Response(self.status, json={"error": {"message": "down"}})
            body = json.loads(request.content)
            self.texts += body["input"]
            data = [
                {"object": "embedding", "index": i, "embedding": bag(text, self.dims)}
                for i, text in enumerate(body["input"])
            ]
            usage = {"prompt_tokens": 0, "total_tokens": 0}
            return httpx2.Response(200, json={"object": "list", "data": data, "model": body["model"], "usage": usage})
        finally:
            self.active -= 1


def embedder(name: str = "fake", upstream: Upstream | None = None) -> Embedder:
    config = ModelConfig(name=name, url="http://embed/v1", retries=0)
    return Embedder(config, http=httpx2.AsyncClient(transport=httpx2.MockTransport(upstream or Upstream())))


def connect(encoder: Encoder) -> httpx2.AsyncClient:
    return httpx2.AsyncClient(transport=httpx2.ASGITransport(app=create(encoder)), base_url="http://encoder")


def skill(uri: str, body: str = "", visibility: str = "public", questions: tuple[str, ...] = (), **fields) -> Skill:
    return Skill(uri, "v1", uri.rsplit("/", 1)[-1], "", body, visibility, questions, **fields)


def payload(name: str, body: str, visibility: str = "public", questions=(), os=(), commands=()) -> dict:
    given = {"visibility": visibility, "os": list(os), "commands": list(commands)}
    return {
        "version": "sha256:1",
        "name": name,
        "description": f"{name} skill",
        "body": body,
        "questions": list(questions),
        "filter": given,
    }
