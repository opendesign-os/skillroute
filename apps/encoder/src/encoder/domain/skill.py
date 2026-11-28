from dataclasses import dataclass

SCHEME = "skill://"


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


@dataclass(frozen=True)
class Scope:
    user: str = ""
    orgs: tuple[str, ...] = ()
    prefixes: tuple[str, ...] = ()
    os: str = ""
    commands: tuple[str, ...] | None = None


@dataclass(frozen=True)
class Hit:
    uri: str
    score: float
    question: str | None = None


def owner(uri: str) -> str:
    return uri.removeprefix(SCHEME).split("/")[0]


def paths(uri: str) -> list[str]:
    parts = uri.removeprefix(SCHEME).split("/")
    return ["/".join(parts[: i + 1]) for i in range(len(parts))]
