SCHEME = "skill://"
EVERYTHING = "*"


def tenant(uri: str) -> str:
    return uri.removeprefix(SCHEME).split("/")[0]


def paths(uri: str) -> list[str]:
    parts = uri.removeprefix(SCHEME).split("/")
    return ["/".join(parts[: i + 1]) for i in range(len(parts))]


def person(uri: str) -> str:
    parts = uri.removeprefix(SCHEME).split("/")
    return "/".join(parts[:2]) if len(parts) > 1 and parts[1].startswith("~") else ""
