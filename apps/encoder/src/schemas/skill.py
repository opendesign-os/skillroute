from typing import Literal

from src.schemas.base import Schema

Level = Literal["public", "internal", "private"]


class Skill(Schema):
    version: str
    name: str
    description: str
    body: str
    questions: list[str] = []
    visibility: Level
    os: list[str] = []
    commands: list[str] = []


class Visibility(Schema):
    visibility: Level


class Encoding(Schema):
    model: str
