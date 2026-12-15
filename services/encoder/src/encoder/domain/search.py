from dataclasses import dataclass, field


@dataclass(frozen=True)
class Hit:
    uri: str
    score: float
    question: str | None = None


@dataclass(frozen=True)
class Scope:
    user: str = ""
    orgs: list[str] = field(default_factory=list)
    prefixes: list[str] = field(default_factory=list)
    os: str = ""
    commands: list[str] | None = None


def query(template: str, text: str) -> str:
    return template.replace("{text}", text[:2000])
