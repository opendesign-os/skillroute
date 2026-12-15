from encoder.models.base import Base


class Health(Base):
    model: str
    models: list[str]
    skills: int
