from typing import Any

from pydantic import BaseModel


class ErrorDetail(BaseModel):
    message: str
    location: str = ""
    value: Any = None


class ErrorModel(BaseModel):
    title: str
    status: int
    detail: str
    errors: list[ErrorDetail] = []
