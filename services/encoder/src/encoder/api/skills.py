from encoder.api.dependencies import URI, Service
from encoder.models import Encoding, Skill, Visibility


async def put(uri: URI, data: Skill, encoder: Service) -> Encoding:
    return await encoder.put(uri, data)


async def patch(uri: URI, data: Visibility, encoder: Service) -> None:
    await encoder.patch(uri, data)


async def remove(uri: URI, encoder: Service) -> None:
    await encoder.remove(uri)
