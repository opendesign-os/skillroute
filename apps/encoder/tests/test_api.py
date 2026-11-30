import asyncio

import grpc

from fakes import Upstream, connect, embedder, payload
from src.services.encoder import Encoder


def uris(response) -> list[str]:
    return [item["uri"] for item in response.json()["results"]]


async def test_put_then_search(client):
    body = payload("refunds", "issue customer refunds for invoices", questions=("怎么给客户退款",))
    response = await client.put("/skills/acme/billing/refunds", json=body)
    assert response.status_code == 200
    assert response.json() == {"model": "fake"}
    result = (await client.post("/search", json={"text": "怎么给客户退款", "filter": {"user": "bob"}})).json()
    assert result["model"] == "fake"
    assert result["results"][0]["uri"] == "skill://acme/billing/refunds"
    assert result["results"][0]["question"] == "怎么给客户退款"


async def test_owner_comes_from_the_uri(client):
    await client.put("/skills/alice/notes", json=payload("notes", "personal notes", visibility="private"))
    assert uris(await client.post("/search", json={"text": "notes", "filter": {"user": "bob"}})) == []
    found = await client.post("/search", json={"text": "notes", "filter": {"user": "alice"}})
    assert uris(found) == ["skill://alice/notes"]


async def test_patch_changes_visibility(client):
    await client.put("/skills/alice/notes", json=payload("notes", "personal notes"))
    assert (await client.patch("/skills/alice/notes", json={"visibility": "private"})).status_code == 204
    assert uris(await client.post("/search", json={"text": "notes", "filter": {"user": "bob"}})) == []


async def test_patch_and_delete_unknown_skill(client):
    assert (await client.patch("/skills/acme/missing", json={"visibility": "public"})).status_code == 404
    assert (await client.delete("/skills/acme/missing")).status_code == 404


async def test_delete_removes_skill(client):
    await client.put("/skills/acme/tools/lint", json=payload("lint", "lint python code"))
    assert (await client.delete("/skills/acme/tools/lint")).status_code == 204
    assert uris(await client.post("/search", json={"text": "lint python"})) == []


async def test_empty_path_is_rejected(client):
    assert (await client.delete("/skills/")).status_code == 422


async def test_encoded_path_names_the_same_skill(client):
    await client.put("/skills/acme%2Ftools%2Flint", json=payload("lint", "lint python code"))
    assert (await client.delete("/skills/acme/tools/lint")).status_code == 204


async def test_invalid_request_is_a_problem(client):
    body = payload("lint", "lint python code", visibility="secret")
    response = await client.put("/skills/acme/tools/lint", json=body)
    assert response.status_code == 422
    assert response.headers["content-type"] == "application/problem+json"
    problem = response.json()
    assert problem["title"] == "Unprocessable Entity"
    assert problem["detail"] == "请求校验失败"
    assert [(error["location"], error["value"]) for error in problem["errors"]] == [("body.visibility", "secret")]


async def test_search_filters_by_environment(client):
    await client.put("/skills/acme/ops/deploy", json=payload("deploy", "deploy containers", commands=("docker",)))
    body = {"text": "deploy containers", "filter": {"commands": ["git"]}}
    assert uris(await client.post("/search", json=body)) == []
    body["filter"]["commands"] = ["docker", "git"]
    assert uris(await client.post("/search", json=body)) == ["skill://acme/ops/deploy"]


async def test_duplicates_check_owner_and_public_and_skip_itself(client):
    text = "extract tables from pdf files into excel"
    await client.put("/skills/acme/pdf/extract", json=payload("extract", text))
    await client.put("/skills/zeta/pdf/extract", json=payload("extract", text, visibility="private"))
    body = {"uri": "skill://acme/pdf/extract2", "name": "extract", "description": "extract skill", "body": text}
    result = (await client.post("/duplicates", json=body)).json()
    assert [item["uri"] for item in result["duplicates"]] == ["skill://acme/pdf/extract"]
    body["uri"] = "skill://acme/pdf/extract"
    assert (await client.post("/duplicates", json=body)).json()["duplicates"] == []


async def test_similarity_returns_matrix_in_request_order(client):
    await client.put("/skills/p/a", json=payload("a", "convert pdf to excel tables"))
    await client.put("/skills/p/b", json=payload("b", "convert pdf to excel sheets"))
    await client.put("/skills/p/c", json=payload("c", "translate subtitles for videos"))
    body = {"text": "pdf", "uris": ["skill://p/a", "skill://p/b", "skill://p/c", "skill://p/missing"]}
    matrix = (await client.post("/similarity", json=body)).json()["overlap"]
    assert [len(row) for row in matrix] == [4, 4, 4, 4]
    assert matrix[0][1] > matrix[0][2]
    assert matrix[3] == [0.0, 0.0, 0.0, 0.0]


async def test_unknown_model_is_404(client):
    response = await client.post("/search", json={"text": "x", "model": "nope"})
    assert response.status_code == 404
    assert response.headers["content-type"] == "application/problem+json"
    assert response.json() == {"title": "Not Found", "status": 404, "detail": "未知模型：nope"}


async def test_query_vectors_are_cached(client, upstream):
    await client.put("/skills/p/a", json=payload("a", "alpha"))
    await client.post("/search", json={"text": "alpha"})
    calls = len(upstream.texts)
    await client.post("/search", json={"text": "alpha"})
    assert len(upstream.texts) == calls


async def test_concurrent_identical_searches_share_one_model_call(client, upstream):
    await client.put("/skills/p/a", json=payload("a", "alpha"))
    upstream.delay = 0.05
    calls = len(upstream.texts)
    responses = await asyncio.gather(*(client.post("/search", json={"text": "alpha"}) for _ in range(50)))
    assert {response.status_code for response in responses} == {200}
    assert len(upstream.texts) == calls + 1


async def test_concurrent_searches_run_in_parallel(client, upstream):
    await client.put("/skills/p/a", json=payload("a", "alpha"))
    upstream.delay = 0.05
    responses = await asyncio.gather(*(client.post("/search", json={"text": f"alpha {i}"}) for i in range(50)))
    assert {response.status_code for response in responses} == {200}
    assert all(uris(response) == ["skill://p/a"] for response in responses)
    assert upstream.peak >= 10


async def test_health(client):
    await client.put("/skills/p/a", json=payload("a", "alpha"))
    assert (await client.get("/health")).json() == {"model": "fake", "models": ["fake"], "skills": 1}


async def test_model_failure_is_502(store):
    async with connect(Encoder(store, {"fake": embedder("fake", Upstream(status=500))})) as client:
        assert (await client.post("/search", json={"text": "x"})).status_code == 502


async def test_store_timeout_is_502(client, encoder, monkeypatch):
    async def timeout(*args):
        raise grpc.aio.AioRpcError(grpc.StatusCode.DEADLINE_EXCEEDED, grpc.aio.Metadata(), grpc.aio.Metadata(), "slow")

    monkeypatch.setattr(encoder.store, "search", timeout)
    response = await client.post("/search", json={"text": "x"})
    assert response.status_code == 502
    assert response.json() == {
        "title": "Bad Gateway",
        "status": 502,
        "detail": "向量库调用失败：DEADLINE_EXCEEDED slow",
    }
