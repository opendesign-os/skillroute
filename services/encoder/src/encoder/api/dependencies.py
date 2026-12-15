from typing import Annotated

from fastapi import Depends, Path, Request
from fastapi.exceptions import RequestValidationError

from encoder.domain import SCHEME
from encoder.services import Encoder


async def current(request: Request) -> Encoder:
    return request.app.state.encoder


Service = Annotated[Encoder, Depends(current)]


async def uri(
    skill: Annotated[
        str, Path(description="Skill URI without skill://, URL-encoded as a whole", examples=["acme/billing/refunds"])
    ],
) -> str:
    path = skill.strip("/")
    if not path:
        raise RequestValidationError([{"type": "missing", "loc": ("path", "skill")}])
    return SCHEME + path


URI = Annotated[str, Depends(uri)]
