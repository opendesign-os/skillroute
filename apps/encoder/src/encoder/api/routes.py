from typing import Any

from fastapi import APIRouter, FastAPI

from encoder.api import contract, errors, health, search, skills
from encoder.models import ErrorModel


def problems(*codes: int) -> dict[int | str, dict[str, Any]]:
    return {code: {"model": ErrorModel} for code in codes}


router = APIRouter()
router.add_api_route(
    "/skills/{skill:path}",
    skills.put,
    methods=["PUT"],
    operation_id="set-skill",
    tags=["技能"],
    summary="写入技能：编码技能和扩展问法，保存向量和过滤字段",
    responses=problems(415, 422, 500, 502),
)
router.add_api_route(
    "/skills/{skill:path}",
    skills.patch,
    methods=["PATCH"],
    status_code=204,
    operation_id="update-skill",
    tags=["技能"],
    summary="更新可见性",
    responses=problems(404, 415, 422, 500, 502),
)
router.add_api_route(
    "/skills/{skill:path}",
    skills.remove,
    methods=["DELETE"],
    status_code=204,
    operation_id="delete-skill",
    tags=["技能"],
    summary="删除技能",
    responses=problems(404, 422, 500, 502),
)
router.add_api_route(
    "/duplicates",
    search.duplicates,
    methods=["POST"],
    operation_id="find-duplicates",
    tags=["检索"],
    summary="查近似重复，只查不写",
    responses=problems(404, 415, 422, 500, 502),
)
router.add_api_route(
    "/search",
    search.search,
    methods=["POST"],
    operation_id="search",
    tags=["检索"],
    summary="在调用方可见的范围内检索技能",
    responses=problems(404, 415, 422, 500, 502),
)
router.add_api_route(
    "/similarity",
    search.similarity,
    methods=["POST"],
    operation_id="compare-skills",
    tags=["检索"],
    summary="候选技能两两之间的残差相似度",
    responses=problems(404, 415, 422, 500, 502),
)
router.add_api_route(
    "/health",
    health.health,
    methods=["GET"],
    operation_id="health",
    tags=["运维"],
    summary="默认模型、有向量的模型和技能数",
    responses=problems(500, 502),
)


def install(app: FastAPI) -> None:
    app.include_router(router)
    errors.install(app)
    contract.install(app)
