import uuid
from dataclasses import fields
from typing import Any

import numpy as np
from qdrant_client import AsyncQdrantClient, models

from encoder.domain import EVERYTHING, Access, Availability, Environment, Hit, Scope, Skill, paths, person, tenant

KEYWORDS = ("uri", "visibility", "paths", "person", "os", "commands")
RECORD = [item.name for item in fields(Skill)]


def point(uri: str, position: int) -> str:
    return str(uuid.uuid5(uuid.NAMESPACE_URL, f"{uri}#{position}"))


def match(key: str, value: str | int) -> models.FieldCondition:
    return models.FieldCondition(key=key, match=models.MatchValue(value=value))


def among(key: str, values: list[str]) -> list[models.Condition]:
    return [models.FieldCondition(key=key, match=models.MatchAny(any=values))] if values else []


def empty(key: str) -> models.IsEmptyCondition:
    return models.IsEmptyCondition(is_empty=models.PayloadField(key=key))


def below(path: str, candidates: list[str]) -> list[str]:
    return [candidate for candidate in candidates if candidate.startswith(path + "/")]


SKILL = match("position", 0)
PUBLIC = match("visibility", "public")
IMPERSONAL = empty("person")


def visible(access: Access) -> models.Filter:
    reach: list[models.Condition] = [PUBLIC]
    if access.person:
        reach.append(match("person", access.person))
    if access.tenant:
        reach.append(models.Filter(must=[match("visibility", "internal"), match("paths", access.tenant)]))
    if EVERYTHING in access.allow:
        reach.append(IMPERSONAL)
    elif access.allow:
        reach.append(models.Filter(must=[*among("paths", access.allow), IMPERSONAL]))
    denied = [models.Filter(must=[*among("paths", access.deny), IMPERSONAL])] if access.deny else []
    return models.Filter(should=reach, must_not=denied)


def available(availability: Availability, access: Access) -> models.Filter:
    closed = [
        models.Filter(must=[match("paths", path)], must_not=among("paths", below(path, availability.on)))
        for path in availability.off
    ]
    kept: list[models.Condition] = []
    if access.tenant:
        kept.append(match("paths", access.tenant))
    if access.person:
        kept.append(match("person", access.person))
    if availability.defaults.public:
        kept.append(PUBLIC)
    if availability.defaults.shared:
        kept.append(models.Filter(must_not=[PUBLIC]))
    unset = models.Filter(must_not=[*among("paths", availability.on + availability.off), *kept])
    return models.Filter(must_not=[*closed, unset])


def runnable(environment: Environment) -> models.Filter:
    must: list[models.Condition] = []
    if environment.os:
        must.append(models.Filter(should=[empty("os"), match("os", environment.os)]))
    must_not: list[models.Condition] = []
    if environment.commands is not None:
        missing = models.MatchExcept(**{"except": environment.commands})
        must_not.append(models.FieldCondition(key="commands", match=missing))
    return models.Filter(must=must, must_not=must_not)


def eligible(scope: Scope) -> models.Filter:
    must = [visible(scope.access), runnable(scope.environment)]
    if scope.availability:
        must.append(available(scope.availability, scope.access))
    return models.Filter(must=must)


class Store:
    def __init__(self, client: AsyncQdrantClient, options: dict[str, Any] | None = None) -> None:
        self.client = client
        spec = models.CreateCollection(**(options or {}))
        self.options = {name: getattr(spec, name) for name in spec.model_fields_set}
        self.seen: set[str] = set()

    async def exists(self, model: str) -> bool:
        return await self.client.collection_exists(model)

    async def readable(self, model: str) -> bool:
        if model not in self.seen and await self.exists(model):
            self.seen.add(model)
        return model in self.seen

    async def create(self, model: str, dims: int) -> None:
        params = models.VectorParams(size=dims, distance=models.Distance.COSINE, datatype=models.Datatype.FLOAT16)
        try:
            await self.client.create_collection(model, vectors_config=params, **self.options)
        except Exception:
            if await self.exists(model):
                return
            raise
        for key in KEYWORDS:
            await self.client.create_payload_index(model, key, field_schema=models.PayloadSchemaType.KEYWORD)
        await self.client.create_payload_index(model, "position", field_schema=models.PayloadSchemaType.INTEGER)

    async def save(self, model: str, skill: Skill, revision: str, matrix: np.ndarray) -> None:
        if not await self.exists(model):
            await self.create(model, matrix.shape[1])
        shared = {
            "uri": skill.uri,
            "revision": revision,
            "visibility": skill.visibility,
            "paths": paths(skill.uri),
            "os": skill.os,
            "commands": skill.commands,
        }
        if space := person(skill.uri):
            shared["person"] = space
        record = {name: getattr(skill, name) for name in RECORD} | {"position": 0}
        points = [models.PointStruct(id=point(skill.uri, 0), vector=matrix[0].tolist(), payload=shared | record)]
        points += [
            models.PointStruct(
                id=point(skill.uri, position),
                vector=matrix[position].tolist(),
                payload=shared | {"position": position, "question": question},
            )
            for position, question in enumerate(skill.questions, 1)
        ]
        await self.client.upsert(model, points)
        leftover = models.FieldCondition(key="position", range=models.Range(gte=len(points)))
        await self.client.delete(model, models.Filter(must=[match("uri", skill.uri), leftover]))

    async def patch(self, model: str, uri: str, visibility: str, revision: str) -> None:
        payload = {"visibility": visibility, "revision": revision}
        await self.client.set_payload(model, payload, models.Filter(must=[match("uri", uri)]))

    async def remove(self, model: str, uri: str) -> None:
        await self.client.delete(model, models.Filter(must=[match("uri", uri)]))

    async def drop(self, model: str) -> bool:
        self.seen.discard(model)
        return await self.client.delete_collection(model)

    async def has(self, model: str, uri: str) -> bool:
        if not await self.exists(model):
            return False
        return bool(await self.client.retrieve(model, [point(uri, 0)], with_payload=False))

    async def record(self, model: str, uri: str) -> tuple[Skill, str] | None:
        if not await self.exists(model):
            return None
        found = await self.client.retrieve(model, [point(uri, 0)])
        if not found:
            return None
        data = found[0].payload
        return Skill(**{name: data[name] for name in RECORD}), data["revision"]

    async def revisions(self, model: str) -> dict[str, str]:
        result: dict[str, str] = {}
        if not await self.exists(model):
            return result
        offset = None
        while True:
            points, offset = await self.client.scroll(
                model,
                scroll_filter=models.Filter(must=[SKILL]),
                limit=1000,
                offset=offset,
                with_payload=["uri", "revision"],
            )
            result.update({item.payload["uri"]: item.payload["revision"] for item in points})
            if offset is None:
                return result

    async def count(self, model: str) -> int:
        if not await self.exists(model):
            return 0
        found = await self.client.count(model, count_filter=models.Filter(must=[SKILL]), exact=True)
        return found.count

    async def search(self, model: str, vector: np.ndarray, scope: Scope, limit: int) -> list[Hit]:
        if not await self.readable(model):
            return []
        result = await self.client.query_points_groups(
            model,
            group_by="uri",
            query=vector.tolist(),
            query_filter=eligible(scope),
            limit=limit,
            group_size=1,
            with_payload=["question"],
        )
        best = [(group.id, group.hits[0]) for group in result.groups]
        return [Hit(str(uri), hit.score, (hit.payload or {}).get("question")) for uri, hit in best]

    async def near(self, model: str, vector: np.ndarray, uri: str, threshold: float, limit: int) -> list[Hit]:
        if not await self.readable(model):
            return []
        space = person(uri)
        own = match("person", space) if space else models.Filter(must=[match("paths", tenant(uri)), IMPERSONAL])
        reachable = models.Filter(should=[PUBLIC, own])
        nearby = models.Filter(must=[SKILL, reachable], must_not=[match("uri", uri)])
        result = await self.client.query_points(
            model,
            query=vector.tolist(),
            query_filter=nearby,
            limit=limit,
            score_threshold=threshold,
            with_payload=["uri"],
        )
        return [Hit(item.payload["uri"], item.score) for item in result.points]

    async def vectors(self, model: str, uris: list[str], dims: int) -> np.ndarray:
        result = np.zeros((len(uris), dims), dtype=np.float32)
        if not uris or not await self.readable(model):
            return result
        found = await self.client.retrieve(
            model, [point(uri, 0) for uri in uris], with_payload=["uri"], with_vectors=True
        )
        vectors = {item.payload["uri"]: item.vector for item in found}
        for i, uri in enumerate(uris):
            if uri in vectors:
                result[i] = vectors[uri]
        return result
