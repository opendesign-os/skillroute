from typing import Literal

from pydantic import BaseModel, Field

Visibility = Literal["public", "internal", "private"]


class SkillFilter(BaseModel):
    visibility: Visibility
    os: list[str] = []
    commands: list[str] = []


class SkillRequest(BaseModel):
    version: str
    name: str
    description: str
    body: str
    questions: list[str] = []
    filter: SkillFilter


class VisibilityRequest(BaseModel):
    visibility: Visibility


class DuplicatesRequest(BaseModel):
    uri: str
    name: str
    description: str
    body: str
    limit: int = Field(10, ge=1, le=100)
    model: str | None = None


class SearchFilter(BaseModel):
    user: str = ""
    orgs: list[str] = []
    prefixes: list[str] = []
    os: str = ""
    commands: list[str] | None = None


class SearchRequest(BaseModel):
    text: str
    limit: int = Field(50, ge=1, le=1000)
    filter: SearchFilter = Field(default_factory=SearchFilter)
    model: str | None = None


class SimilarityRequest(BaseModel):
    text: str
    uris: list[str]
    model: str | None = None


class PutResponse(BaseModel):
    model: str


class Duplicate(BaseModel):
    uri: str
    similarity: float


class DuplicatesResponse(BaseModel):
    model: str
    duplicates: list[Duplicate]


class Result(BaseModel):
    uri: str
    score: float
    question: str | None


class SearchResponse(BaseModel):
    model: str
    results: list[Result]


class SimilarityResponse(BaseModel):
    model: str
    overlap: list[list[float]]


class HealthResponse(BaseModel):
    model: str
    models: list[str]
    skills: int
