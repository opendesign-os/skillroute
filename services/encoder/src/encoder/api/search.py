from encoder.api.dependencies import Service
from encoder.models import Comparison, Draft, Duplicates, Query, Results, Similarity


async def duplicates(data: Draft, encoder: Service) -> Duplicates:
    return await encoder.duplicates(data)


async def search(data: Query, encoder: Service) -> Results:
    return await encoder.search(data)


async def similarity(data: Comparison, encoder: Service) -> Similarity:
    return await encoder.similarity(data)
