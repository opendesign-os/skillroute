from typing import Literal

from pydantic import Field

from encoder.models.base import Base

Level = Literal["public", "internal", "private"]


class Skill(Base):
    version: str = Field(
        description="Version ID being written, the sha256: content digest of the version; "
        "stored with the vectors for re-encoding"
    )
    name: str = Field(description="Skill name from the frontmatter; the skill vector encodes name | description | body")
    description: str = Field(description="Skill description from the frontmatter; the first 500 characters are encoded")
    body: str = Field(
        description="Markdown body of SKILL.md after the frontmatter; the first 8000 characters are encoded"
    )
    questions: list[str] = Field(
        [],
        description="Expanded questions, each stored as its own vector encoded with the query template of the model, "
        "so that requests worded like them find the skill",
    )
    visibility: Level = Field(
        description="public: every caller can find it; internal: callers of its tenant can; private: only callers "
        "granted its path can. Grants reveal skills of any visibility outside personal spaces, and the owner of a "
        "personal space sees all of its skills"
    )
    os: list[str] = Field(
        [], description="Operating systems the skill runs on, such as linux, macos or windows; empty means any"
    )
    commands: list[str] = Field(
        [],
        description="Commands the skill needs, declared in scripts.yaml; a search with a command list returns "
        "the skill only when all of them are available",
    )


class Visibility(Base):
    visibility: Level = Field(
        description="New visibility, public, internal or private, applied to every stored vector of the skill "
        "in every model"
    )


class Encoding(Base):
    model: str = Field(
        description="Default model; the skill was written to it and to every other model that already has vectors"
    )
