from pydantic import Field

from src.schemas.base import Schema

MODEL = "用哪个模型，默认用默认模型"


class Draft(Schema):
    uri: str
    name: str
    description: str
    body: str
    limit: int = Field(10, ge=1, le=100, strict=True)
    model: str | None = Field(None, description=MODEL)


class Duplicate(Schema):
    uri: str
    similarity: float


class Duplicates(Schema):
    model: str
    duplicates: list[Duplicate]


class Filter(Schema):
    user: str = ""
    orgs: list[str] = []
    prefixes: list[str] = []
    os: str = ""
    commands: list[str] | None = Field(None, description="调用方能用的命令；null 表示不按命令过滤")


class Query(Schema):
    text: str
    limit: int = Field(50, ge=1, le=1000, strict=True)
    filter: Filter = Field(default_factory=Filter)
    model: str | None = Field(None, description=MODEL)


class Result(Schema):
    uri: str
    score: float
    question: str | None = Field(description="命中的扩展问法；命中技能本身时为 null")


class Results(Schema):
    model: str
    results: list[Result]


class Comparison(Schema):
    text: str
    uris: list[str]
    model: str | None = Field(None, description=MODEL)


class Similarity(Schema):
    model: str
    overlap: list[list[float]]
