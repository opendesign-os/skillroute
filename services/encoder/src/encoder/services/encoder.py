import uuid

import numpy as np
from async_lru import alru_cache
from opentelemetry import trace
from opentelemetry.semconv.attributes.error_attributes import ERROR_TYPE
from pydantic import TypeAdapter

from encoder import domain, models
from encoder.clients import Embedder
from encoder.repositories import Store

tracer = trace.get_tracer(__name__)

SCOPE = TypeAdapter(domain.Scope)


class Missing(LookupError):
    def __init__(self, template: str, **params: object) -> None:
        super().__init__(template.format(**params))
        self.template = template
        self.params = params


class Encoder:
    def __init__(
        self,
        store: Store,
        embedders: dict[str, Embedder],
        *,
        default: str,
        duplicate: float = 0.95,
        cache: int = 10000,
    ) -> None:
        self.store = store
        self.embedders = embedders
        self.default = default
        self.duplicate = duplicate
        self.vector = alru_cache(maxsize=cache)(self.embed)

    def pick(self, name: str | None) -> str:
        name = name or self.default
        if name not in self.embedders:
            raise Missing("Unknown model: {name}", name=name)
        return name

    async def live(self) -> list[str]:
        return [name for name in self.embedders if name == self.default or await self.store.exists(name)]

    async def embed(self, name: str, text: str) -> np.ndarray:
        embedder = self.embedders[name]
        return (await embedder.encode([domain.query(embedder.query, text)]))[0]

    async def encode(self, name: str, skill: domain.Skill) -> np.ndarray:
        embedder = self.embedders[name]
        texts = [domain.document(skill.name, skill.description, skill.body)]
        texts += [domain.query(embedder.query, question) for question in skill.questions]
        return await embedder.encode(texts)

    async def put(self, uri: str, data: models.Skill) -> models.Encoding:
        skill = domain.Skill(uri=uri, **data.model_dump())
        revision = uuid.uuid4().hex
        for name in await self.live():
            await self.store.save(name, skill, revision, await self.encode(name, skill))
        return models.Encoding(model=self.default)

    async def patch(self, uri: str, data: models.Visibility) -> None:
        if not await self.store.has(self.default, uri):
            raise Missing("Skill not found")
        revision = uuid.uuid4().hex
        for name in await self.live():
            await self.store.patch(name, uri, data.visibility, revision)

    async def remove(self, uri: str) -> None:
        if not await self.store.has(self.default, uri):
            raise Missing("Skill not found")
        for name in await self.live():
            await self.store.remove(name, uri)

    async def duplicates(self, draft: models.Draft) -> models.Duplicates:
        model = self.pick(draft.model)
        vector = (await self.embedders[model].encode([domain.document(draft.name, draft.description, draft.body)]))[0]
        hits = await self.store.near(model, vector, draft.uri, self.duplicate, draft.limit)
        duplicates = [models.Duplicate(uri=hit.uri, similarity=hit.score) for hit in hits]
        return models.Duplicates(model=model, duplicates=duplicates)

    async def search(self, query: models.Query) -> models.Results:
        attributes = {"gen_ai.operation.name": "retrieval", "gen_ai.retrieval.top_k": query.limit}
        with tracer.start_as_current_span(
            "retrieval", kind=trace.SpanKind.INTERNAL, attributes=attributes, record_exception=False
        ) as span:
            try:
                model = self.pick(query.model)
                vector = await self.vector(model, query.text)
                scope = SCOPE.validate_python(query.filter.model_dump())
                hits = await self.store.search(model, vector, scope, query.limit)
            except Exception as error:
                span.set_attribute(ERROR_TYPE, type(error).__qualname__)
                raise
        results = [models.Result(uri=hit.uri, score=hit.score, question=hit.question) for hit in hits]
        return models.Results(model=model, results=results)

    async def similarity(self, comparison: models.Comparison) -> models.Similarity:
        model = self.pick(comparison.model)
        vector = await self.vector(model, comparison.text)
        matrix = domain.overlap(vector, await self.store.vectors(model, comparison.uris, vector.shape[0]))
        return models.Similarity(model=model, overlap=matrix.round(6).tolist())

    async def reencode(self, name: str) -> int:
        if self.pick(name) == self.default:
            raise ValueError(f"{name} is the default model and needs no re-encoding")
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
            raise ValueError(f"{name} is the default model and cannot be dropped")
        if not await self.store.drop(name):
            raise Missing("No vectors for {name}", name=name)

    async def status(self) -> models.Health:
        live = await self.live()
        return models.Health(model=self.default, models=live, skills=await self.store.count(self.default))
