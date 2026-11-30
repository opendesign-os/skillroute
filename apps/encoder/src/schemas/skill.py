from typing import Literal

from pydantic import BaseModel

Level = Literal["public", "internal", "private"]


class Skill(BaseModel):
    version: str
    name: str
    description: str
    body: str
    questions: list[str] = []
    visibility: Level
    os: list[str] = []
    commands: list[str] = []


class Visibility(BaseModel):
    visibility: Level


class Encoding(BaseModel):
    model: str
