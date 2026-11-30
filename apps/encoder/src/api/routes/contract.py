from typing import Any

from fastapi import FastAPI

from src.api.middlewares.errors import PROBLEM

DESCRIPTION = """skillroute 编码服务的接口：编码和保存技能向量、在调用方可见的范围内检索、残差相似度、近似重复。

- 路径里的 {skill} 是去掉 skill:// 的技能 URI，整体 URL 编码，如 acme%2Fbilling%2Frefunds。
- 检索类接口可带 model 指定模型，默认用默认模型；写入、更新和删除作用于所有已有向量的模型。"""

DESCRIPTIONS = {
    "200": "成功",
    "201": "已创建",
    "202": "已受理，在后台处理",
    "204": "成功，没有响应体",
    "401": "未认证",
    "403": "没有权限",
    "404": "资源不存在或看不到",
    "409": "状态冲突",
    "413": "请求体过大",
    "415": "不支持的请求体类型",
    "422": "请求校验失败",
    "500": "内部错误",
    "502": "外部系统调用失败",
    "503": "服务不可用",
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
