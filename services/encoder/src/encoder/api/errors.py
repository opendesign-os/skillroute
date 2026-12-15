import re
from collections.abc import Awaitable, Callable
from http import HTTPStatus
from typing import Any

import grpc
import openai
from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse
from qdrant_client.http.exceptions import ApiException
from starlette.exceptions import HTTPException

from encoder.models import ErrorDetail, ErrorModel
from encoder.services import Missing

PROBLEM = "application/problem+json"

DETAILS = {
    "Not Found": "接口不存在",
    "Method Not Allowed": "接口不支持 {method} 方法",
    "There was an error parsing the body": "读取请求体失败",
}

MESSAGES = {
    "missing": "缺少必填字段",
    "extra_forbidden": "未知字段",
    "string_type": "应为字符串",
    "int_type": "应为整数",
    "int_parsing": "应为整数",
    "int_from_float": "应为整数",
    "float_type": "应为数字",
    "float_parsing": "应为数字",
    "bool_type": "应为布尔值",
    "bool_parsing": "应为布尔值",
    "list_type": "应为数组",
    "dict_type": "应为对象",
    "model_type": "应为对象",
    "model_attributes_type": "应为对象",
    "literal_error": "应为以下值之一：{expected}",
    "enum": "应为以下值之一：{expected}",
    "greater_than_equal": "应大于或等于 {ge}",
    "greater_than": "应大于 {gt}",
    "less_than_equal": "应小于或等于 {le}",
    "less_than": "应小于 {lt}",
    "string_too_short": "长度应大于或等于 {min_length}",
    "string_too_long": "长度应小于或等于 {max_length}",
    "too_short": "元素个数应大于或等于 {min_length}",
    "too_long": "元素个数应小于或等于 {max_length}",
    "json_invalid": "不是有效的 JSON",
}

UPSTREAMS = {
    openai.APIError: "召回模型调用失败",
    ApiException: "向量库调用失败",
    grpc.aio.AioRpcError: "向量库调用失败",
}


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


def field(error: dict[str, Any]) -> ErrorDetail:
    context = dict(error.get("ctx") or {})
    if "expected" in context:
        context["expected"] = ", ".join(choice.strip("'") for choice in re.split(r", | or ", context["expected"]))
    message = MESSAGES.get(error["type"], "取值无效").format(**context)
    if error["type"] == "json_invalid":
        return ErrorDetail(message=message, location="body")
    if error["type"] == "missing":
        return ErrorDetail(message=message, location=location(error["loc"]))
    return ErrorDetail(message=message, location=location(error["loc"]), value=error.get("input"))


def upstream(prefix: str) -> Callable[[Request, Exception], Awaitable[JSONResponse]]:
    async def failed(request: Request, error: Exception) -> JSONResponse:
        reason = f"{error.code().name} {error.details()}" if isinstance(error, grpc.aio.AioRpcError) else error
        return problem(502, f"{prefix}：{reason}")

    return failed


def install(app: FastAPI) -> None:
    @app.exception_handler(HTTPException)
    async def refused(request: Request, error: HTTPException) -> JSONResponse:
        detail = str(error.detail)
        if detail in DETAILS:
            detail = DETAILS[detail].format(method=request.method)
        return problem(error.status_code, detail, headers=error.headers)

    @app.exception_handler(RequestValidationError)
    async def invalid(request: Request, error: RequestValidationError) -> JSONResponse:
        if isinstance(error.body, bytes):
            return problem(415, "不支持的请求体类型")
        return problem(422, "请求校验失败", [field(item) for item in error.errors()])

    @app.exception_handler(Missing)
    async def missing(request: Request, error: Missing) -> JSONResponse:
        return problem(404, str(error))

    for kind, prefix in UPSTREAMS.items():
        app.add_exception_handler(kind, upstream(prefix))

    @app.exception_handler(Exception)
    async def crashed(request: Request, error: Exception) -> JSONResponse:
        return problem(500, "内部错误，详见服务日志")
