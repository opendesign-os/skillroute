from pydantic import Field

from encoder.models.base import Base

MODEL = "Model to use; defaults to the default model"


class Draft(Base):
    uri: str
    name: str
    description: str
    body: str
    limit: int = Field(10, ge=1, le=100, strict=True)
    model: str | None = Field(None, description=MODEL)


class Duplicate(Base):
    uri: str
    similarity: float


class Duplicates(Base):
    model: str
    duplicates: list[Duplicate]


class Access(Base):
    tenant: str = Field("", description="Tenant of the caller; its internal skills are visible")
    person: str = Field("", description="Personal space of the caller, such as acme/~alice; its skills are visible")
    allow: list[str] = Field(
        [], description="Granted paths; their skills outside personal spaces are visible, and * covers every tenant"
    )
    deny: list[str] = Field(
        [], description="Paths covered by deny rules; their skills outside personal spaces are excluded"
    )


class Defaults(Base):
    public: bool = Field(description="Whether platform skills are on: public skills of other tenants")
    shared: bool = Field(description="Whether non-public skills of other tenants, granted through allow, are on")


class Availability(Base):
    on: list[str] = Field([], description="Paths of skills and namespaces turned on")
    off: list[str] = Field([], description="Paths of skills and namespaces turned off")
    defaults: Defaults = Field(
        description="Whether skills under no path in on or off are on, by source; "
        "skills of the caller's tenant and personal space are on"
    )


class Environment(Base):
    os: str = Field("", description="Operating system of the caller; empty disables OS filtering")
    commands: list[str] | None = Field(
        None, description="Commands available to the caller; null disables command filtering"
    )


class Filter(Base):
    access: Access = Field(default_factory=Access, description="What the caller can see; only public skills if omitted")
    availability: Availability | None = Field(
        None, description="Which skills are on for the caller; the deepest path in on or off decides; null turns all on"
    )
    environment: Environment = Field(default_factory=Environment, description="What the caller can run")


class Query(Base):
    text: str
    limit: int = Field(50, ge=1, le=1000, strict=True)
    filter: Filter = Field(default_factory=Filter)
    model: str | None = Field(None, description=MODEL)


class Result(Base):
    uri: str
    score: float
    question: str | None = Field(description="Matched expanded question; null when the skill itself matched")


class Results(Base):
    model: str
    results: list[Result]


class Comparison(Base):
    text: str
    uris: list[str]
    model: str | None = Field(None, description=MODEL)


class Similarity(Base):
    model: str
    overlap: list[list[float]]
