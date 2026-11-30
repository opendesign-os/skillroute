import uuid
from typing import Any

import numpy as np
from qdrant_client import AsyncQdrantClient, models

from src.domain.entities.skill import Skill
from src.domain.value_objects.hit import Hit
from src.domain.value_objects.scope import Scope
from src.domain.value_objects.uri import owner, paths

KEYWORDS = ("uri", "kind", "owner", "visibility", "paths", "os", "commands")
SKILL = "skill"
QUESTION = "question"


def point(uri: str, position: int) -> str:
    return str(uuid.uuid5(uuid.NAMESPACE_URL, f"{uri}#{position}"))


def match(key: str, value: str) -> models.FieldCondition:
    return models.FieldCondition(key=key, match=models.MatchValue(value=value))


def visible(scope: Scope) -> models.Filter:
    allowed: list[models.Condition] = [match("visibility", "public")]
    if scope.user:
        allowed.append(match("owner", scope.user))
    if scope.orgs:
        orgs = models.FieldCondition(key="owner", match=models.MatchAny(any=list(scope.orgs)))
        allowed.append(models.Filter(must=[match("visibility", "internal"), orgs]))
    if scope.prefixes:
        prefixes = [prefix.strip("/") for prefix in scope.prefixes]
        allowed.append(models.FieldCondition(key="paths", match=models.MatchAny(any=prefixes)))
    must: list[models.Condition] = [models.Filter(should=allowed)]
    if scope.os:
        anywhere = models.IsEmptyCondition(is_empty=models.PayloadField(key="os"))
        must.append(models.Filter(should=[anywhere, match("os", scope.os)]))
    must_not: list[models.Condition] = []
    if scope.commands is not None:
        missing = models.MatchExcept(**{"except": list(scope.commands)})
        must_not.append(models.FieldCondition(key="commands", match=missing))
    return models.Filter(must=must, must_not=must_not)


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
            "owner": owner(skill.uri),
            "visibility": skill.visibility,
            "paths": paths(skill.uri),
            "os": list(skill.os),
            "commands": list(skill.commands),
        }
        record = {
            "kind": SKILL,
            "position": 0,
            "version": skill.version,
            "name": skill.name,
            "description": skill.description,
            "body": skill.body,
            "questions": list(skill.questions),
        }
        points = [models.PointStruct(id=point(skill.uri, 0), vector=matrix[0].tolist(), payload=shared | record)]
        points += [
            models.PointStruct(
                id=point(skill.uri, position),
                vector=matrix[position].tolist(),
                payload=shared | {"kind": QUESTION, "position": position, "question": question},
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
        skill = Skill(
            uri,
            data["version"],
            data["name"],
            data["description"],
            data["body"],
            data["visibility"],
            tuple(data["questions"]),
            tuple(data["os"]),
            tuple(data["commands"]),
        )
        return skill, data["revision"]

    async def revisions(self, model: str) -> dict[str, str]:
        result: dict[str, str] = {}
        if not await self.exists(model):
            return result
        offset = None
        while True:
            points, offset = await self.client.scroll(
                model,
                scroll_filter=models.Filter(must=[match("kind", SKILL)]),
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
        found = await self.client.count(model, count_filter=models.Filter(must=[match("kind", SKILL)]), exact=True)
        return found.count

    async def search(self, model: str, vector: np.ndarray, scope: Scope, limit: int) -> list[Hit]:
        if not await self.readable(model):
            return []
        result = await self.client.query_points_groups(
            model,
            group_by="uri",
            query=vector.tolist(),
            query_filter=visible(scope),
            limit=limit,
            group_size=1,
            with_payload=["question"],
        )
        best = [(group.id, group.hits[0]) for group in result.groups]
        return [Hit(str(uri), hit.score, (hit.payload or {}).get("question")) for uri, hit in best]

    async def near(self, model: str, vector: np.ndarray, uri: str, threshold: float, limit: int) -> list[Hit]:
        if not await self.readable(model):
            return []
        reachable = models.Filter(should=[match("visibility", "public"), match("owner", owner(uri))])
        nearby = models.Filter(must=[match("kind", SKILL), reachable], must_not=[match("uri", uri)])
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
