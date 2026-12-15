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
    tags=["Skills"],
    summary="Write a skill: encode it with its expanded questions and store the vectors and filter fields",
    responses=problems(415, 422, 500, 502),
)
router.add_api_route(
    "/skills/{skill:path}",
    skills.patch,
    methods=["PATCH"],
    status_code=204,
    operation_id="update-skill",
    tags=["Skills"],
    summary="Update visibility",
    responses=problems(404, 415, 422, 500, 502),
)
router.add_api_route(
    "/skills/{skill:path}",
    skills.remove,
    methods=["DELETE"],
    status_code=204,
    operation_id="delete-skill",
    tags=["Skills"],
    summary="Delete a skill",
    responses=problems(404, 422, 500, 502),
)
router.add_api_route(
    "/duplicates",
    search.duplicates,
    methods=["POST"],
    operation_id="find-duplicates",
    tags=["Search"],
    summary="Find near duplicates without writing",
    responses=problems(404, 415, 422, 500, 502),
)
router.add_api_route(
    "/search",
    search.search,
    methods=["POST"],
    operation_id="search",
    tags=["Search"],
    summary="Search skills visible to the caller",
    responses=problems(404, 415, 422, 500, 502),
)
router.add_api_route(
    "/similarity",
    search.similarity,
    methods=["POST"],
    operation_id="compare-skills",
    tags=["Search"],
    summary="Pairwise residual similarity between candidate skills",
    responses=problems(404, 415, 422, 500, 502),
)
router.add_api_route(
    "/health",
    health.health,
    methods=["GET"],
    operation_id="health",
    tags=["Operations"],
    summary="Default model, models with vectors and skill count",
    responses=problems(500, 502),
)


def install(app: FastAPI) -> None:
    app.include_router(router)
    errors.install(app)
    contract.install(app)
