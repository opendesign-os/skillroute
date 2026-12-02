from typing import Literal

from encoder.models.base import Base

Level = Literal["public", "internal", "private"]


class Skill(Base):
    version: str
    name: str
    description: str
    body: str
    questions: list[str] = []
    visibility: Level
    os: list[str] = []
    commands: list[str] = []


class Visibility(Base):
    visibility: Level


class Encoding(Base):
    model: str
