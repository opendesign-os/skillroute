import pytest
from qdrant_client import AsyncQdrantClient

from encoder.infrastructure.vectors import Store
from encoder.service.encoder import Encoder
from fakes import Upstream, connect, embedder


@pytest.fixture
def store() -> Store:
    return Store(AsyncQdrantClient(location=":memory:"))


@pytest.fixture
def upstream() -> Upstream:
    return Upstream()


@pytest.fixture
def encoder(store, upstream) -> Encoder:
    return Encoder(store, {"fake": embedder("fake", upstream)})


@pytest.fixture
async def client(encoder):
    async with connect(encoder) as client:
        yield client
