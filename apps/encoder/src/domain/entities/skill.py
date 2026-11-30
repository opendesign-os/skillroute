from dataclasses import dataclass


@dataclass(frozen=True)
class Skill:
    uri: str
    version: str
    name: str
    description: str
    body: str
    visibility: str
    questions: tuple[str, ...] = ()
    os: tuple[str, ...] = ()
    commands: tuple[str, ...] = ()
