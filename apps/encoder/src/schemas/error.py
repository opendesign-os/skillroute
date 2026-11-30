from typing import Any

from pydantic import Field

from src.schemas.base import Schema


class ErrorDetail(Schema):
    message: str = Field(description="问题说明")
    location: str = Field("", description="出问题的字段，如 body.filter.os、query.limit、path.skill")
    value: Any = Field(None, description="收到的值")


class ErrorModel(Schema):
    type: str = Field(
        "about:blank", description="问题类型的 URI，省略时为 about:blank", json_schema_extra={"format": "uri"}
    )
    title: str = Field(description="状态码的标准短语")
    status: int = Field(description="HTTP 状态码")
    detail: str = Field(description="这次错误的原因")
    instance: str = Field("", description="这次错误的 URI", json_schema_extra={"format": "uri"})
    errors: list[ErrorDetail] = Field([], description="字段级问题，逐条列出")
