import json

import httpx2
import numpy as np

from src.core.config import ModelConfig
from src.infrastructure.external.embedding import Embedder


async def test_embedder_batches_sorts_and_normalizes():
    calls: list[tuple[str, str | None, dict]] = []

    def handler(request: httpx2.Request) -> httpx2.Response:
        body = json.loads(request.content)
        calls.append((str(request.url), request.headers.get("authorization"), body))
        data = [
            {"object": "embedding", "index": i, "embedding": [1.0, float(len(text))]}
            for i, text in enumerate(body["input"])
        ]
        usage = {"prompt_tokens": 0, "total_tokens": 0}
        return httpx2.Response(200, json={"object": "list", "data": data[::-1], "model": body["model"], "usage": usage})

    config = ModelConfig(name="local", url="http://embed/v1", model="org/model", key="secret", batch=2)
    embedder = Embedder(config, http=httpx2.AsyncClient(transport=httpx2.MockTransport(handler)))
    matrix = await embedder.encode(["a", "bb", "ccc"])
    assert sorted(call[2]["input"] for call in calls) == [["a", "bb"], ["ccc"]]
    assert {call[:2] for call in calls} == {("http://embed/v1/embeddings", "Bearer secret")}
    assert {call[2]["model"] for call in calls} == {"org/model"}
    expected = np.asarray([[1, 1], [1, 2], [1, 3]], dtype=np.float32)
    assert np.allclose(matrix, expected / np.linalg.norm(expected, axis=1, keepdims=True))


def test_model_id_defaults_to_the_name():
    assert Embedder(ModelConfig(name="local", url="http://embed/v1")).model == "local"
