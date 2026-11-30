from src.schemas.base import Schema


class Health(Schema):
    model: str
    models: list[str]
    skills: int
