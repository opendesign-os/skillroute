from fastapi import APIRouter

from src.api.controllers import health, search, skills
from src.schemas.error import ErrorModel

router = APIRouter(responses={"default": {"model": ErrorModel, "description": "错误"}})
router.add_api_route(
    "/skills/{skill:path}",
    skills.put,
    methods=["PUT"],
    operation_id="set-skill",
    tags=["技能"],
    summary="写入技能：编码技能和扩展问法，保存向量和过滤字段",
)
router.add_api_route(
    "/skills/{skill:path}",
    skills.patch,
    methods=["PATCH"],
    status_code=204,
    operation_id="update-skill",
    tags=["技能"],
    summary="更新可见性",
)
router.add_api_route(
    "/skills/{skill:path}",
    skills.remove,
    methods=["DELETE"],
    status_code=204,
    operation_id="delete-skill",
    tags=["技能"],
    summary="删除技能",
)
router.add_api_route(
    "/duplicates",
    search.duplicates,
    methods=["POST"],
    operation_id="find-duplicates",
    tags=["检索"],
    summary="查近似重复，只查不写",
)
router.add_api_route(
    "/search",
    search.search,
    methods=["POST"],
    operation_id="search",
    tags=["检索"],
    summary="在调用方可见的范围内检索技能",
)
router.add_api_route(
    "/similarity",
    search.similarity,
    methods=["POST"],
    operation_id="compare-skills",
    tags=["检索"],
    summary="候选技能两两之间的残差相似度",
)
router.add_api_route(
    "/health",
    health.health,
    methods=["GET"],
    operation_id="health",
    tags=["运维"],
    summary="默认模型、有向量的模型和技能数",
)
