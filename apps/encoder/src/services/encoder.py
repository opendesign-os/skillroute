import uuid

import numpy as np
from async_lru import alru_cache

from src.domain.entities.skill import Skill
from src.domain.services.rules import query_text, skill_text
from src.domain.services.similarity import overlap
from src.domain.value_objects.hit import Hit
from src.domain.value_objects.scope import Scope
from src.infrastructure.external.embedding import Embedder
from src.repositories.vectors import Store


class UnknownModel(LookupError):
    pass


class Encoder:
    def __init__(
        self,
        store: Store,
        embedders: dict[str, Embedder],
        default: str = "",
        duplicate: float = 0.95,
        cache: int = 10000,
    ) -> None:
        if not embedders:
            raise ValueError("至少要配置一个召回模型")
        self.store = store
        self.embedders = embedders
        self.default = default or next(iter(embedders))
        self.pick(self.default)
        self.duplicate = duplicate
        self.vector = alru_cache(maxsize=cache)(self.embed)

    def pick(self, name: str | None) -> str:
        name = name or self.default
        if name not in self.embedders:
            raise UnknownModel(f"未知模型：{name}")
        return name

    async def live(self) -> list[str]:
        return [name for name in self.embedders if name == self.default or await self.store.exists(name)]

    async def embed(self, name: str, text: str) -> np.ndarray:
        embedder = self.embedders[name]
        return (await embedder.encode([query_text(embedder.query, text)]))[0]

    async def encode(self, name: str, skill: Skill) -> np.ndarray:
        embedder = self.embedders[name]
        texts = [skill_text(skill.name, skill.description, skill.body)]
        texts += [query_text(embedder.query, question) for question in skill.questions]
        return await embedder.encode(texts)

    async def put(self, skill: Skill) -> str:
        revision = uuid.uuid4().hex
        for name in await self.live():
            await self.store.save(name, skill, revision, await self.encode(name, skill))
        return self.default

    async def patch(self, uri: str, visibility: str) -> bool:
        if not await self.store.has(self.default, uri):
            return False
        revision = uuid.uuid4().hex
        for name in await self.live():
            await self.store.patch(name, uri, visibility, revision)
        return True

    async def remove(self, uri: str) -> bool:
        if not await self.store.has(self.default, uri):
            return False
        for name in await self.live():
            await self.store.remove(name, uri)
        return True

    async def duplicates(
        self, uri: str, name: str, description: str, body: str, limit: int, model: str | None = None
    ) -> tuple[str, list[Hit]]:
        model = self.pick(model)
        vector = (await self.embedders[model].encode([skill_text(name, description, body)]))[0]
        return model, await self.store.near(model, vector, uri, self.duplicate, limit)

    async def search(self, text: str, scope: Scope, limit: int, model: str | None = None) -> tuple[str, list[Hit]]:
        model = self.pick(model)
        return model, await self.store.search(model, await self.vector(model, text), scope, limit)

    async def similarity(self, text: str, uris: list[str], model: str | None = None) -> tuple[str, np.ndarray]:
        model = self.pick(model)
        query = await self.vector(model, text)
        return model, overlap(query, await self.store.vectors(model, uris, query.shape[0]))

    async def reencode(self, name: str) -> int:
        if self.pick(name) == self.default:
            raise ValueError(f"{name} 是默认模型，不需要重新编码")
        count = 0
        while True:
            source = await self.store.revisions(self.default)
            target = await self.store.revisions(name)
            for uri in target.keys() - source.keys():
                await self.store.remove(name, uri)
            stale = [uri for uri, revision in source.items() if target.get(uri) != revision]
            if not stale:
                return count
            for uri in stale:
                found = await self.store.record(self.default, uri)
                if found:
                    skill, revision = found
                    await self.store.save(name, skill, revision, await self.encode(name, skill))
                    count += 1

    async def drop(self, name: str) -> None:
        if name == self.default:
            raise ValueError(f"{name} 是默认模型，不能删除")
        if not await self.store.drop(name):
            raise UnknownModel(f"没有 {name} 的向量")

    async def status(self) -> dict:
        return {"model": self.default, "models": await self.live(), "skills": await self.store.count(self.default)}
