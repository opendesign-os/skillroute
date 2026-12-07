SCHEME = "skill://"
EVERYTHING = "*"


def owner(uri: str) -> str:
    return uri.removeprefix(SCHEME).split("/")[0]


def paths(uri: str) -> list[str]:
    parts = uri.removeprefix(SCHEME).split("/")
    return ["/".join(parts[: i + 1]) for i in range(len(parts))]
