from typing import Annotated

from fastapi import Depends, HTTPException, Path, Request

from src.domain.value_objects.uri import SCHEME
from src.services.encoder import Encoder


async def current(request: Request) -> Encoder:
    return request.app.state.encoder


Service = Annotated[Encoder, Depends(current)]


async def uri(
    skill: Annotated[
        str, Path(description="去掉 skill:// 的技能 URI，整体 URL 编码", examples=["acme/billing/refunds"])
    ],
) -> str:
    path = skill.strip("/")
    if not path:
        raise HTTPException(422, "技能路径不能为空")
    return SCHEME + path


URI = Annotated[str, Depends(uri)]
