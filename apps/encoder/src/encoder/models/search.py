from pydantic import Field

from encoder.models.base import Base

MODEL = "用哪个模型，默认用默认模型"


class Draft(Base):
    uri: str
    name: str
    description: str
    body: str
    limit: int = Field(10, ge=1, le=100, strict=True)
    model: str | None = Field(None, description=MODEL)


class Duplicate(Base):
    uri: str
    similarity: float


class Duplicates(Base):
    model: str
    duplicates: list[Duplicate]


class Filter(Base):
    user: str = ""
    orgs: list[str] = []
    prefixes: list[str] = Field([], description="授权的命名空间前缀；含 * 时不按可见性过滤")
    os: str = ""
    commands: list[str] | None = Field(None, description="调用方能用的命令；null 表示不按命令过滤")


class Query(Base):
    text: str
    limit: int = Field(50, ge=1, le=1000, strict=True)
    filter: Filter = Field(default_factory=Filter)
    model: str | None = Field(None, description=MODEL)


class Result(Base):
    uri: str
    score: float
    question: str | None = Field(description="命中的扩展问法；命中技能本身时为 null")


class Results(Base):
    model: str
    results: list[Result]


class Comparison(Base):
    text: str
    uris: list[str]
    model: str | None = Field(None, description=MODEL)


class Similarity(Base):
    model: str
    overlap: list[list[float]]
