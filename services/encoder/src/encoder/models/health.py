from pydantic import Field

from encoder.models.base import Base


class Health(Base):
    model: str = Field(description="Default model, set by OPENAI_MODEL; used when a request omits model")
    models: list[str] = Field(
        description="Configured models that have a vector collection, always including the default model; "
        "writes, updates and deletes apply to all of them"
    )
    skills: int = Field(
        description="Number of skills stored for the default model, each counted once whatever its questions; "
        "0 before the first write"
    )
