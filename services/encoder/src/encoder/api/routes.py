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
    description="Called by the ingest service inside the network, without authentication, when it derives the "
    "stable version of an active skill. Encodes the skill text and each expanded question, then replaces the "
    "vectors and filter fields of the skill in every model that has vectors, creating the collection of the "
    "default model on the first write. 415 when the body is not JSON, 422 when the path or a field is invalid, "
    "502 when the embedding model or Qdrant fails, 500 on any other error.",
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
    description="Called by the ingest service inside the network, without authentication, when only the "
    "visibility of a skill changed, so nothing is re-encoded. Sets the visibility of every vector of the skill "
    "in every model that has vectors. 404 when the default model has no vectors for the skill, which the caller "
    "then writes with set-skill; 415 when the body is not JSON, 422 when the path or a field is invalid, "
    "502 when Qdrant fails, 500 on any other error.",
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
    description="Called by the ingest service inside the network, without authentication, when a skill stops "
    "being active or no longer has a stable version. Deletes every vector of the skill from every model that "
    "has vectors. 404 when the default model has no vectors for the skill, 422 when the path names no skill, "
    "502 when Qdrant fails, 500 on any other error.",
    responses=problems(404, 422, 500, 502),
)
router.add_api_route(
    "/duplicates",
    search.duplicates,
    methods=["POST"],
    operation_id="find-duplicates",
    tags=["Search"],
    summary="Find near duplicates without writing",
    description="Called by the ingest service inside the network, without authentication, before a version goes "
    "to review; it writes nothing. Encodes the draft like a skill vector and returns existing skills whose skill "
    "vector reaches the duplicate threshold (0.95 by default), among public skills and skills of the same owner, "
    "skipping the URI of the draft. 404 when model is not configured, 415 when the body is not JSON, 422 when a "
    "field is invalid, 502 when the embedding model or Qdrant fails, 500 on any other error.",
    responses=problems(404, 415, 422, 500, 502),
)
router.add_api_route(
    "/search",
    search.search,
    methods=["POST"],
    operation_id="search",
    tags=["Search"],
    summary="Search skills visible to the caller",
    description="Called by the router inside the network, without authentication, for dense recall. Encodes text "
    "with the query template of the model, caching the vector per model and text, searches skill and question "
    "vectors within the filter and returns each skill once with its best score, or nothing when the model has no "
    "vectors yet. 404 when model is not configured, 415 when the body is not JSON, 422 when a field is invalid, "
    "502 when the embedding model or Qdrant fails, 500 on any other error.",
    responses=problems(404, 415, 422, 500, 502),
)
router.add_api_route(
    "/similarity",
    search.similarity,
    methods=["POST"],
    operation_id="compare-skills",
    tags=["Search"],
    summary="Pairwise residual similarity between candidate skills",
    description="Called by the router inside the network, without authentication, to tell complementary "
    "candidates from substitutes. Encodes text, removes the request direction from the skill vector of each "
    "candidate and returns the pairwise cosine similarity of what remains. 404 when model is not configured, "
    "415 when the body is not JSON, 422 when a field is invalid, 502 when the embedding model or Qdrant fails, "
    "500 on any other error.",
    responses=problems(404, 415, 422, 500, 502),
)
router.add_api_route(
    "/health",
    health.health,
    methods=["GET"],
    operation_id="health",
    tags=["Operations"],
    summary="Default model, models with vectors and skill count",
    description="For operators, and for the console through the gateway, which exposes only this endpoint of the "
    "encoder; no authentication. Reports the default model, the models that have vectors and the number of "
    "skills. 502 when Qdrant fails, 500 on any other error.",
    responses=problems(500, 502),
)


def install(app: FastAPI) -> None:
    app.include_router(router)
    errors.install(app)
    contract.install(app)
