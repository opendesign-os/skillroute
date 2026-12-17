from dataclasses import dataclass


@dataclass(frozen=True)
class Hit:
    uri: str
    score: float
    question: str | None = None


@dataclass(frozen=True)
class Access:
    tenant: str
    person: str
    allow: list[str]
    deny: list[str]


@dataclass(frozen=True)
class Defaults:
    public: bool
    shared: bool


@dataclass(frozen=True)
class Availability:
    on: list[str]
    off: list[str]
    defaults: Defaults


@dataclass(frozen=True)
class Environment:
    os: str
    commands: list[str] | None


@dataclass(frozen=True)
class Scope:
    access: Access
    availability: Availability | None
    environment: Environment


def query(template: str, text: str) -> str:
    return template.replace("{text}", text[:2000])
