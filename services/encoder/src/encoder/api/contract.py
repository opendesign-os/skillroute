from typing import Any

from fastapi import FastAPI

from encoder.api.errors import PROBLEM

DESCRIPTION = (
    "API of the skillroute encoder: encode and store skill vectors, search within what the caller can see, "
    "residual similarity and near duplicates.\n\n"
    "- {skill} in a path is the skill URI without skill://, URL-encoded as a whole, such as acme%2Fbilling%2Frefunds.\n"
    "- Search endpoints accept model to pick a model and default to the default model; "
    "writes, updates and deletes apply to every model that has vectors.\n"
    "- Error messages follow Accept-Language: en-US (default) or zh-CN."
)

DESCRIPTIONS = {
    "200": "OK",
    "201": "Created",
    "202": "Accepted; processing in the background",
    "204": "No content",
    "401": "Not authenticated",
    "403": "Permission denied",
    "404": "Resource not found or not visible",
    "409": "Conflict with the current state",
    "413": "Request body too large",
    "415": "Unsupported request body type",
    "422": "Request validation failed",
    "500": "Internal error",
    "502": "Upstream system failed",
    "503": "Service unavailable",
}

EMPTY = (None, "", [], {})

BOUNDS = ("minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum")


def normalize(schema: dict[str, Any]) -> dict[str, Any]:
    schema = {
        key: value for key, value in schema.items() if key != "title" and not (key == "default" and value in EMPTY)
    }
    for key in BOUNDS:
        if isinstance(schema.get(key), float) and schema[key].is_integer():
            schema[key] = int(schema[key])
    branches = schema.get("anyOf", [])
    if len(branches) == 2 and {"type": "null"} in branches:
        kept = next(branch for branch in branches if branch != {"type": "null"})
        if "type" in kept:
            del schema["anyOf"]
            schema |= kept | {"type": [kept["type"], "null"]}
    kinds = schema.get("type") if isinstance(schema.get("type"), list) else [schema.get("type")]
    if "integer" in kinds:
        schema.setdefault("format", "int64")
    if "number" in kinds:
        schema.setdefault("format", "double")
    if isinstance(schema.get("items"), dict):
        schema["items"] = normalize(schema["items"])
    if "properties" in schema:
        schema["properties"] = {name: normalize(value) for name, value in schema["properties"].items()}
    return schema


def install(app: FastAPI) -> None:
    app.description = DESCRIPTION
    generate = app.openapi

    def openapi() -> dict[str, Any]:
        if app.openapi_schema is None:
            spec = generate()
            for operations in spec["paths"].values():
                for operation in operations.values():
                    for parameter in operation.get("parameters", []):
                        parameter["schema"] = normalize(parameter["schema"])
                    for code, response in operation["responses"].items():
                        response["description"] = DESCRIPTIONS[code]
                        if int(code) >= 400:
                            response["content"] = {PROBLEM: response["content"]["application/json"]}
            schemas = spec["components"]["schemas"]
            for name, schema in schemas.items():
                schemas[name] = normalize(schema)
        return app.openapi_schema

    app.openapi = openapi
