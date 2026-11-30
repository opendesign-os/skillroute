from pydantic import BaseModel


class Health(BaseModel):
    model: str
    models: list[str]
    skills: int
