from dataclasses import dataclass, field


@dataclass(frozen=True)
class Skill:
    uri: str
    version: str
    name: str
    description: str
    body: str
    visibility: str
    questions: list[str] = field(default_factory=list)
    os: list[str] = field(default_factory=list)
    commands: list[str] = field(default_factory=list)


def document(name: str, description: str, body: str) -> str:
    return f"{name} | {description[:500]} | {body[:8000]}"
