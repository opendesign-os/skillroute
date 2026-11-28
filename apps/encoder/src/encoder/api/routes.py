from typing import Annotated

from fastapi import APIRouter, Depends, HTTPException, Request

from encoder.api.schemas import (
    Duplicate,
    DuplicatesRequest,
    DuplicatesResponse,
    HealthResponse,
    PutResponse,
    Result,
    SearchRequest,
    SearchResponse,
    SimilarityRequest,
    SimilarityResponse,
    SkillRequest,
    VisibilityRequest,
)
from encoder.domain.skill import SCHEME, Scope, Skill
from encoder.service.encoder import Encoder

router = APIRouter(generate_unique_id_function=lambda route: route.name)


async def current(request: Request) -> Encoder:
    return request.app.state.encoder


Service = Annotated[Encoder, Depends(current)]


def uri_of(path: str) -> str:
    path = path.strip("/")
    if not path:
        raise HTTPException(400, "技能路径不能为空")
    return SCHEME + path


@router.put("/skills/{path:path}", summary="写入技能：编码技能和扩展问法，保存向量和过滤字段")
async def put(path: str, data: SkillRequest, encoder: Service) -> PutResponse:
    given = data.filter
    skill = Skill(
        uri_of(path),
        data.version,
        data.name,
        data.description,
        data.body,
        given.visibility,
        tuple(data.questions),
        tuple(given.os),
        tuple(given.commands),
    )
    return PutResponse(model=await encoder.put(skill))


@router.patch("/skills/{path:path}", status_code=204, summary="更新可见性")
async def patch(path: str, data: VisibilityRequest, encoder: Service) -> None:
    if not await encoder.patch(uri_of(path), data.visibility):
        raise HTTPException(404, "技能不存在")


@router.delete("/skills/{path:path}", status_code=204, summary="删除技能")
async def remove(path: str, encoder: Service) -> None:
    if not await encoder.remove(uri_of(path)):
        raise HTTPException(404, "技能不存在")


@router.post("/duplicates", summary="查近似重复，只查不写")
async def duplicates(data: DuplicatesRequest, encoder: Service) -> DuplicatesResponse:
    model, hits = await encoder.duplicates(data.uri, data.name, data.description, data.body, data.limit, data.model)
    return DuplicatesResponse(model=model, duplicates=[Duplicate(uri=hit.uri, similarity=hit.score) for hit in hits])


@router.post("/search", summary="在调用方可见的范围内检索技能")
async def search(data: SearchRequest, encoder: Service) -> SearchResponse:
    given = data.filter
    commands = None if given.commands is None else tuple(given.commands)
    scope = Scope(given.user, tuple(given.orgs), tuple(given.prefixes), given.os, commands)
    model, hits = await encoder.search(data.text, scope, data.limit, data.model)
    results = [Result(uri=hit.uri, score=hit.score, question=hit.question) for hit in hits]
    return SearchResponse(model=model, results=results)


@router.post("/similarity", summary="候选技能两两之间的残差相似度")
async def similarity(data: SimilarityRequest, encoder: Service) -> SimilarityResponse:
    model, matrix = await encoder.similarity(data.text, data.uris, data.model)
    return SimilarityResponse(model=model, overlap=matrix.round(6).tolist())


@router.get("/health", summary="默认模型、有向量的模型和技能数")
async def health(encoder: Service) -> HealthResponse:
    return HealthResponse(**await encoder.status())
