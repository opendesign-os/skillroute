from dataclasses import dataclass


@dataclass(frozen=True)
class Scope:
    user: str = ""
    orgs: tuple[str, ...] = ()
    prefixes: tuple[str, ...] = ()
    os: str = ""
    commands: tuple[str, ...] | None = None
