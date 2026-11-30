from dataclasses import dataclass


@dataclass(frozen=True)
class Hit:
    uri: str
    score: float
    question: str | None = None
