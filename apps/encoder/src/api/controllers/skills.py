from fastapi import HTTPException

from src.api.dependencies.encoder import URI, Service
from src.domain.entities.skill import Skill
from src.schemas import skill as schema


async def put(uri: URI, data: schema.Skill, encoder: Service) -> schema.Encoding:
    skill = Skill(
        uri,
        data.version,
        data.name,
        data.description,
        data.body,
        data.visibility,
        tuple(data.questions),
        tuple(data.os),
        tuple(data.commands),
    )
    return schema.Encoding(model=await encoder.put(skill))


async def patch(uri: URI, data: schema.Visibility, encoder: Service) -> None:
    if not await encoder.patch(uri, data.visibility):
        raise HTTPException(404, "技能不存在")


async def remove(uri: URI, encoder: Service) -> None:
    if not await encoder.remove(uri):
        raise HTTPException(404, "技能不存在")
