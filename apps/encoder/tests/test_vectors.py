import asyncio

import numpy as np
import pytest
from pydantic import ValidationError
from qdrant_client import AsyncQdrantClient, models

from fakes import skill
from src.core.config import Settings
from src.domain.value_objects.scope import Scope
from src.repositories.vectors import Store


def vector(*values: float) -> np.ndarray:
    result = np.zeros(4, dtype=np.float32)
    result[: len(values)] = values
    return result / np.linalg.norm(result)


def rows(*vectors: np.ndarray) -> np.ndarray:
    return np.stack(vectors)


async def found(store: Store, scope: Scope) -> set[str]:
    return {hit.uri for hit in await store.search("m", vector(1, 0), scope, 10)}


@pytest.fixture
async def filled(store: Store) -> Store:
    await store.save("m", skill("skill://platform/pdf/extract"), "r", rows(vector(1, 0)))
    await store.save("m", skill("skill://acme/billing/refunds", visibility="internal"), "r", rows(vector(1, 0.1)))
    await store.save("m", skill("skill://acme/billing2/invoice", visibility="private"), "r", rows(vector(1, 0.2)))
    await store.save("m", skill("skill://alice/notes", visibility="private"), "r", rows(vector(1, 0.3)))
    return store


async def test_public_is_visible_to_everyone(filled):
    assert await found(filled, Scope(user="bob")) == {"skill://platform/pdf/extract"}


async def test_owner_sees_own_private_skills(filled):
    assert "skill://alice/notes" in await found(filled, Scope(user="alice"))


async def test_internal_needs_org_membership(filled):
    visible = await found(filled, Scope(user="bob", orgs=("acme",)))
    assert "skill://acme/billing/refunds" in visible
    assert "skill://acme/billing2/invoice" not in visible


async def test_prefix_matches_whole_segments(filled):
    visible = await found(filled, Scope(user="bob", prefixes=("acme/billing",)))
    assert "skill://acme/billing/refunds" in visible
    assert "skill://acme/billing2/invoice" not in visible


async def test_prefix_can_grant_a_single_skill(filled):
    visible = await found(filled, Scope(user="bob", prefixes=("acme/billing2/invoice",)))
    assert "skill://acme/billing2/invoice" in visible


async def test_environment_excludes_incompatible_skills(store):
    await store.save("m", skill("skill://p/a", os=("linux",)), "r", rows(vector(1)))
    await store.save("m", skill("skill://p/b", commands=("docker",)), "r", rows(vector(1)))
    await store.save("m", skill("skill://p/c"), "r", rows(vector(1)))
    every = {"skill://p/a", "skill://p/b", "skill://p/c"}
    assert await found(store, Scope(os="windows", commands=("git",))) == {"skill://p/c"}
    assert await found(store, Scope(os="linux", commands=("docker", "git"))) == every
    assert await found(store, Scope(commands=())) == {"skill://p/a", "skill://p/c"}
    assert await found(store, Scope()) == every


async def test_hidden_skills_do_not_take_slots(store):
    for i in range(60):
        await store.save("m", skill(f"skill://x/hidden{i}", visibility="private"), "r", rows(vector(1, 0)))
    await store.save("m", skill("skill://p/visible"), "r", rows(vector(0, 1)))
    hits = await store.search("m", vector(1, 0), Scope(user="bob"), 50)
    assert [hit.uri for hit in hits] == ["skill://p/visible"]


async def test_best_row_per_skill_reports_the_question(store):
    await store.save("m", skill("skill://p/a", questions=("怎么退款",)), "r", rows(vector(0, 1), vector(1, 0)))
    await store.save("m", skill("skill://p/b"), "r", rows(vector(0.9, 0.1)))
    hits = await store.search("m", vector(1, 0), Scope(), 10)
    assert [(hit.uri, hit.question) for hit in hits] == [("skill://p/a", "怎么退款"), ("skill://p/b", None)]


async def test_near_checks_same_owner_and_public_and_skips_itself(filled):
    hits = await filled.near("m", vector(1, 0.1), "skill://bob/draft", 0.9, 10)
    assert {hit.uri for hit in hits} == {"skill://platform/pdf/extract"}
    hits = await filled.near("m", vector(1, 0.1), "skill://acme/billing/refunds", 0.9, 10)
    assert {hit.uri for hit in hits} == {"skill://platform/pdf/extract", "skill://acme/billing2/invoice"}


async def test_saving_again_drops_leftover_questions(store):
    many = rows(vector(1), vector(0, 1), vector(0, 0, 1))
    await store.save("m", skill("skill://p/a", questions=("q1", "q2")), "r1", many)
    await store.save("m", skill("skill://p/a", questions=("q1",)), "r2", rows(vector(1), vector(0, 1)))
    assert (await store.client.count("m", exact=True)).count == 2


async def test_patch_record_and_remove(filled):
    await filled.patch("m", "skill://alice/notes", "public", "r2")
    assert "skill://alice/notes" in await found(filled, Scope(user="bob"))
    assert await filled.record("m", "skill://alice/notes") == (skill("skill://alice/notes"), "r2")
    await filled.remove("m", "skill://alice/notes")
    assert not await filled.has("m", "skill://alice/notes")
    assert await filled.record("m", "skill://alice/notes") is None


async def test_revisions_and_count(filled):
    assert await filled.count("m") == 4
    assert set((await filled.revisions("m")).values()) == {"r"}


async def test_vectors_follow_request_order(filled):
    uris = ["skill://alice/notes", "skill://missing/x", "skill://platform/pdf/extract"]
    matrix = await filled.vectors("m", uris, 4)
    assert np.allclose(matrix[0], vector(1, 0.3), atol=1e-3)
    assert not matrix[1].any()
    assert np.allclose(matrix[2], vector(1, 0), atol=1e-3)


async def test_missing_collection_reads_as_empty(store):
    assert await store.search("none", vector(1), Scope(), 10) == []
    assert await store.count("none") == 0
    assert await store.revisions("none") == {}
    assert not await store.has("none", "skill://p/a")


async def test_concurrent_first_writes_create_the_collection_once(store):
    await asyncio.gather(*(store.save("m", skill(f"skill://p/s{i}"), "r", rows(vector(1, i))) for i in range(5)))
    assert await store.count("m") == 5


async def test_collection_options_become_qdrant_models():
    options = Settings().collection
    store = Store(AsyncQdrantClient(location=":memory:"), options)
    assert isinstance(store.options["quantization_config"], models.ScalarQuantization)
    assert store.options["hnsw_config"].full_scan_threshold == 100
    await store.save("m", skill("skill://p/a"), "r", rows(vector(1)))
    assert await store.count("m") == 1


def test_invalid_collection_options_fail_early():
    with pytest.raises(ValidationError):
        Store(AsyncQdrantClient(location=":memory:"), {"hnsw_config": {"m": "many"}})
