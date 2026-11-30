from src.api.dependencies.encoder import Service
from src.domain.value_objects.scope import Scope
from src.schemas import search as schema


async def duplicates(data: schema.Draft, encoder: Service) -> schema.Duplicates:
    model, hits = await encoder.duplicates(data.uri, data.name, data.description, data.body, data.limit, data.model)
    return schema.Duplicates(
        model=model, duplicates=[schema.Duplicate(uri=hit.uri, similarity=hit.score) for hit in hits]
    )


async def search(data: schema.Query, encoder: Service) -> schema.Results:
    given = data.filter
    commands = None if given.commands is None else tuple(given.commands)
    scope = Scope(given.user, tuple(given.orgs), tuple(given.prefixes), given.os, commands)
    model, hits = await encoder.search(data.text, scope, data.limit, data.model)
    results = [schema.Result(uri=hit.uri, score=hit.score, question=hit.question) for hit in hits]
    return schema.Results(model=model, results=results)


async def similarity(data: schema.Comparison, encoder: Service) -> schema.Similarity:
    model, matrix = await encoder.similarity(data.text, data.uris, data.model)
    return schema.Similarity(model=model, overlap=matrix.round(6).tolist())
