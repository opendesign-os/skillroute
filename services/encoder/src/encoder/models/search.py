from pydantic import Field

from encoder.models.base import Base

MODEL = (
    "Name of a configured embedding model, which is also its Qdrant collection; "
    "omitted or null uses the default model, and a name that is not configured returns 404"
)


class Draft(Base):
    uri: str = Field(
        description="Full URI of the skill the draft belongs to, such as skill://acme/billing/refunds; "
        "its owner decides which skills are compared, and the skill itself is skipped"
    )
    name: str = Field(description="Skill name from the frontmatter of SKILL.md")
    description: str = Field(description="Skill description from the frontmatter; the first 500 characters are encoded")
    body: str = Field(
        description="Markdown body of SKILL.md after the frontmatter; the first 8000 characters are encoded"
    )
    limit: int = Field(10, ge=1, le=100, strict=True, description="Maximum number of near duplicates to return")
    model: str | None = Field(None, description=MODEL)


class Duplicate(Base):
    uri: str = Field(
        description="URI of an existing skill that is a near duplicate, such as skill://platform/finance/refund"
    )
    similarity: float = Field(
        description="Cosine similarity between the draft and the skill vector, from the duplicate threshold "
        "(0.95 by default) up to 1"
    )


class Duplicates(Base):
    model: str = Field(description="Model the draft was encoded and compared with")
    duplicates: list[Duplicate] = Field(
        description="Near duplicates among public skills and skills of the same owner, most similar first; "
        "empty when none reaches the threshold or the model has no vectors yet"
    )


class Access(Base):
    tenant: str = Field(
        "", description="Tenant of the caller, such as acme; its internal skills are visible; empty for none"
    )
    person: str = Field(
        "", description="Personal space of the caller, such as acme/~alice; all its skills are visible; empty for none"
    )
    allow: list[str] = Field(
        [],
        description="Granted paths without skill://, such as acme/billing; their skills outside personal spaces "
        "are visible, and * covers every tenant",
    )
    deny: list[str] = Field(
        [],
        description="Paths covered by deny rules; their skills outside personal spaces are excluded "
        "even when public or granted",
    )


class Defaults(Base):
    public: bool = Field(
        description="Whether platform skills, the public skills of other tenants, are on when no path in on or off "
        "covers them"
    )
    shared: bool = Field(
        description="Whether non-public skills of other tenants, visible through allow, are on when no path in on "
        "or off covers them"
    )


class Availability(Base):
    on: list[str] = Field(
        [],
        description="Paths of skills and namespaces turned on, without skill://, such as platform/pdf; "
        "a deeper path in off still turns part of them off",
    )
    off: list[str] = Field(
        [],
        description="Paths of skills and namespaces turned off; a deeper path in on still turns part of them on",
    )
    defaults: Defaults = Field(
        description="Whether skills under no path in on or off are on, by source; "
        "skills of the caller's tenant and personal space are on"
    )


class Environment(Base):
    os: str = Field(
        "",
        description="Operating system of the caller, such as linux, macos or windows; keeps skills that list it "
        "or list none; empty disables OS filtering",
    )
    commands: list[str] | None = Field(
        None,
        description="Commands available to the caller; keeps skills whose commands are all listed, so an empty list "
        "keeps only skills that need none; null disables command filtering",
    )


class Filter(Base):
    access: Access = Field(default_factory=Access, description="What the caller can see; only public skills if omitted")
    availability: Availability | None = Field(
        None, description="Which skills are on for the caller; the deepest path in on or off decides; null turns all on"
    )
    environment: Environment = Field(
        default_factory=Environment,
        description="What the caller can run; omitted disables both OS and command filtering",
    )


class Query(Base):
    text: str = Field(
        description="Task request; the first 2000 characters are encoded with the query template of the model"
    )
    limit: int = Field(50, ge=1, le=1000, strict=True, description="Maximum number of skills to return")
    filter: Filter = Field(
        default_factory=Filter,
        description="Which skills may match, computed by the router for the caller and applied inside the "
        "vector search; omitted means only public skills with no other filtering",
    )
    model: str | None = Field(None, description=MODEL)


class Result(Base):
    uri: str = Field(description="URI of a matching skill, such as skill://acme/billing/refunds")
    score: float = Field(
        description="Cosine similarity between the request and the best matching vector of the skill, "
        "its skill vector or one of its questions; at most 1, higher is closer"
    )
    question: str | None = Field(description="Matched expanded question; null when the skill itself matched")


class Results(Base):
    model: str = Field(description="Model used for the search")
    results: list[Result] = Field(
        description="Matching skills, best first and each once, at most limit; empty when the model has no vectors yet"
    )


class Comparison(Base):
    text: str = Field(
        description="Task request; the first 2000 characters are encoded with the query template of the model, "
        "and its direction is removed from every skill vector before comparing"
    )
    uris: list[str] = Field(
        description="Full URIs of the candidate skills to compare, such as skill://acme/billing/refunds; "
        "skills without vectors get rows and columns of zeros"
    )
    model: str | None = Field(None, description=MODEL)


class Similarity(Base):
    model: str = Field(description="Model used for the comparison")
    overlap: list[list[float]] = Field(
        description="Square matrix in the order of uris: entry i, j is the cosine similarity of the residuals "
        "of skills i and j after removing the request direction, from -1 to 1, rounded to 6 decimals"
    )
