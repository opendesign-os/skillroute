from pydantic import BaseModel, Field


class Draft(BaseModel):
    uri: str
    name: str
    description: str
    body: str
    limit: int = Field(10, ge=1, le=100)
    model: str | None = None


class Duplicate(BaseModel):
    uri: str
    similarity: float


class Duplicates(BaseModel):
    model: str
    duplicates: list[Duplicate]


class Filter(BaseModel):
    user: str = ""
    orgs: list[str] = []
    prefixes: list[str] = []
    os: str = ""
    commands: list[str] | None = None


class Query(BaseModel):
    text: str
    limit: int = Field(50, ge=1, le=1000)
    filter: Filter = Field(default_factory=Filter)
    model: str | None = None


class Result(BaseModel):
    uri: str
    score: float
    question: str | None


class Results(BaseModel):
    model: str
    results: list[Result]


class Comparison(BaseModel):
    text: str
    uris: list[str]
    model: str | None = None


class Similarity(BaseModel):
    model: str
    overlap: list[list[float]]
