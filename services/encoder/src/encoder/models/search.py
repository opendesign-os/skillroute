from pydantic import Field

from encoder.models.base import Base

MODEL = "Model to use; defaults to the default model"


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
    prefixes: list[str] = Field([], description="Granted namespace prefixes; * disables visibility filtering")
    os: str = ""
    commands: list[str] | None = Field(
        None, description="Commands available to the caller; null disables command filtering"
    )


class Query(Base):
    text: str
    limit: int = Field(50, ge=1, le=1000, strict=True)
    filter: Filter = Field(default_factory=Filter)
    model: str | None = Field(None, description=MODEL)


class Result(Base):
    uri: str
    score: float
    question: str | None = Field(description="Matched expanded question; null when the skill itself matched")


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
