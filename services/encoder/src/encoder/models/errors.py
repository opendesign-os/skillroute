from typing import Any

from pydantic import Field

from encoder.models.base import Base


class ErrorDetail(Base):
    message: str = Field(description="What is wrong")
    location: str = Field("", description="Field with the problem, such as body.filter.os, query.limit or path.skill")
    value: Any = Field(None, description="Value received")


class ErrorModel(Base):
    type: str = Field(
        "about:blank",
        description="URI of the problem type; about:blank when omitted",
        json_schema_extra={"format": "uri"},
    )
    title: str = Field(description="Standard phrase of the status code")
    status: int = Field(description="HTTP status code")
    detail: str = Field(description="Why this error occurred")
    instance: str = Field("", description="URI of this occurrence", json_schema_extra={"format": "uri"})
    errors: list[ErrorDetail] = Field([], description="Field-level problems, one per entry")
