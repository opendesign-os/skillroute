from http import HTTPStatus
from typing import Any

import grpc
import openai
from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse
from qdrant_client.http.exceptions import ApiException
from starlette.exceptions import HTTPException

from src.schemas.error import ErrorDetail, ErrorModel
from src.services.encoder import UnknownModel

PROBLEM = "application/problem+json"


def problem(status: int, detail: str, errors: list[ErrorDetail] | None = None, headers=None) -> JSONResponse:
    body = ErrorModel(title=HTTPStatus(status).phrase, status=status, detail=detail, errors=errors or [])
    content = body.model_dump(mode="json", exclude_defaults=True)
    return JSONResponse(content, status_code=status, headers=headers, media_type=PROBLEM)


def location(path: tuple[str | int, ...]) -> str:
    text = ""
    for part in path:
        if isinstance(part, int):
            text += f"[{part}]"
        else:
            text += f".{part}" if text else str(part)
    return text


def install(app: FastAPI) -> None:
    @app.exception_handler(HTTPException)
    async def refused(request: Request, error: HTTPException) -> JSONResponse:
        return problem(error.status_code, str(error.detail), headers=error.headers)

    @app.exception_handler(RequestValidationError)
    async def invalid(request: Request, error: RequestValidationError) -> JSONResponse:
        errors = [
            ErrorDetail(message=item["msg"], location=location(item["loc"]), value=item.get("input"))
            for item in error.errors()
        ]
        return problem(422, "请求校验失败", errors)

    @app.exception_handler(UnknownModel)
    async def unknown(request: Request, error: UnknownModel) -> JSONResponse:
        return problem(404, str(error))

    @app.exception_handler(openai.APIError)
    async def model_failed(request: Request, error: openai.APIError) -> JSONResponse:
        return problem(502, f"召回模型调用失败：{error}")

    @app.exception_handler(ApiException)
    async def store_failed(request: Request, error: ApiException) -> JSONResponse:
        return problem(502, f"向量库调用失败：{error}")

    @app.exception_handler(grpc.aio.AioRpcError)
    async def store_unreachable(request: Request, error: grpc.aio.AioRpcError) -> JSONResponse:
        return problem(502, f"向量库调用失败：{error.code().name} {error.details()}")

    @app.exception_handler(Exception)
    async def crashed(request: Request, error: Exception) -> JSONResponse:
        return problem(500, "内部错误，详见服务日志")

    generate = app.openapi

    def openapi() -> dict[str, Any]:
        if app.openapi_schema is None:
            for operations in generate()["paths"].values():
                for operation in operations.values():
                    content = operation["responses"]["default"]["content"]
                    content[PROBLEM] = content.pop("application/json")
        return app.openapi_schema

    app.openapi = openapi
