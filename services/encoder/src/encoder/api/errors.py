import json
import re
from collections.abc import Awaitable, Callable
from http import HTTPStatus
from importlib.resources import files
from typing import Any

import grpc
import openai
from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse
from qdrant_client.http.exceptions import ApiException
from starlette.exceptions import HTTPException
from werkzeug.datastructures import LanguageAccept
from werkzeug.http import parse_accept_header

from encoder.models import ErrorDetail, ErrorModel
from encoder.services import Missing

PROBLEM = "application/problem+json"

SOURCE = "en-US"

LOCALES: dict[str, dict[str, str]] = {
    entry.name.removesuffix(".json"): json.loads(entry.read_text(encoding="utf-8"))
    for entry in files(__package__).joinpath("locales").iterdir()
    if entry.name.endswith(".json")
}

LANGUAGES = {tag.split("-")[0]: tag for tag in [SOURCE, *LOCALES]}

DETAILS = {
    "Not Found": "Endpoint not found",
    "Method Not Allowed": "Method {method} not allowed",
}

MESSAGES = {
    "missing": "required",
    "extra_forbidden": "unexpected property",
    "string_type": "expected string",
    "int_type": "expected integer",
    "int_parsing": "expected integer",
    "int_from_float": "expected integer",
    "float_type": "expected number",
    "float_parsing": "expected number",
    "bool_type": "expected boolean",
    "bool_parsing": "expected boolean",
    "list_type": "expected array",
    "dict_type": "expected object",
    "model_type": "expected object",
    "model_attributes_type": "expected object",
    "literal_error": 'expected value to be one of "{expected}"',
    "enum": 'expected value to be one of "{expected}"',
    "greater_than_equal": "expected number >= {ge}",
    "greater_than": "expected number > {gt}",
    "less_than_equal": "expected number <= {le}",
    "less_than": "expected number < {lt}",
    "string_too_short": "expected length >= {min_length}",
    "string_too_long": "expected length <= {max_length}",
    "too_short": "expected array length >= {min_length}",
    "too_long": "expected array length <= {max_length}",
    "json_invalid": "invalid JSON",
}

UPSTREAMS = {
    openai.APIError: "Embedding model call failed: {reason}",
    ApiException: "Vector store call failed: {reason}",
    grpc.aio.AioRpcError: "Vector store call failed: {reason}",
}


def negotiate(request: Request) -> str:
    accepted = parse_accept_header(request.headers.get("accept-language"), LanguageAccept)
    primary = LanguageAccept([(value.split("-")[0], quality) for value, quality in accepted])
    return LANGUAGES[primary.best_match(LANGUAGES, default=SOURCE.split("-")[0])]


def translate(language: str, template: str, params: dict[str, Any]) -> str:
    text = LOCALES.get(language, {}).get(template, template)
    return text.format(**params) if params else text


def problem(
    request: Request,
    status: int,
    detail: str,
    errors: list[dict[str, Any]] | None = None,
    *,
    params: dict[str, Any] | None = None,
    headers: dict[str, str] | None = None,
) -> JSONResponse:
    language = negotiate(request)
    body = ErrorModel(
        title=HTTPStatus(status).phrase,
        status=status,
        detail=translate(language, detail, params or {}),
        errors=[field(error, language) for error in errors or []],
    )
    content = body.model_dump(mode="json", exclude_defaults=True)
    response = JSONResponse(content, status_code=status, headers=headers, media_type=PROBLEM)
    response.headers["Content-Language"] = language
    response.headers.add_vary_header("Accept-Language")
    return response


def location(path: tuple[str | int, ...]) -> str:
    text = ""
    for part in path:
        if isinstance(part, int):
            text += f"[{part}]"
        else:
            text += f".{part}" if text else str(part)
    return text


def field(error: dict[str, Any], language: str) -> ErrorDetail:
    params = dict(error.get("ctx") or {})
    if "expected" in params:
        params["expected"] = ", ".join(choice.strip("'") for choice in re.split(r", | or ", params["expected"]))
    message = translate(language, MESSAGES.get(error["type"], "invalid value"), params)
    if error["type"] == "json_invalid":
        return ErrorDetail(message=message, location="body")
    if error["type"] == "missing":
        return ErrorDetail(message=message, location=location(error["loc"]))
    return ErrorDetail(message=message, location=location(error["loc"]), value=error.get("input"))


def upstream(template: str) -> Callable[[Request, Exception], Awaitable[JSONResponse]]:
    async def failed(request: Request, error: Exception) -> JSONResponse:
        reason = f"{error.code().name} {error.details()}" if isinstance(error, grpc.aio.AioRpcError) else str(error)
        return problem(request, 502, template, params={"reason": reason})

    return failed


def install(app: FastAPI) -> None:
    @app.exception_handler(HTTPException)
    async def refused(request: Request, error: HTTPException) -> JSONResponse:
        detail = str(error.detail)
        if detail in DETAILS:
            return problem(
                request, error.status_code, DETAILS[detail], params={"method": request.method}, headers=error.headers
            )
        return problem(request, error.status_code, detail, headers=error.headers)

    @app.exception_handler(RequestValidationError)
    async def invalid(request: Request, error: RequestValidationError) -> JSONResponse:
        if isinstance(error.body, bytes):
            return problem(request, 415, "Unsupported request body type")
        return problem(request, 422, "Request validation failed", list(error.errors()))

    @app.exception_handler(Missing)
    async def missing(request: Request, error: Missing) -> JSONResponse:
        return problem(request, 404, error.template, params=error.params)

    for kind, template in UPSTREAMS.items():
        app.add_exception_handler(kind, upstream(template))

    @app.exception_handler(Exception)
    async def crashed(request: Request, error: Exception) -> JSONResponse:
        return problem(request, 500, "Internal error; see the service logs")
