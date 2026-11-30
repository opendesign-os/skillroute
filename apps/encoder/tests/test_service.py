import pytest

from fakes import Upstream, embedder, skill
from src.domain.value_objects.scope import Scope
from src.infrastructure.external.embedding import Embedder
from src.services.encoder import Encoder, UnknownModel

EVERYONE = Scope()


async def top(encoder: Encoder, text: str, model: str | None = None, scope: Scope = EVERYONE) -> list[str]:
    return [hit.uri for hit in (await encoder.search(text, scope, 10, model))[1]]


@pytest.fixture
def models() -> dict[str, Embedder]:
    return {"old": embedder("old"), "new": embedder("new", Upstream(dims=128))}


async def test_instances_share_one_store(store):
    first = Encoder(store, {"fake": embedder()})
    second = Encoder(store, {"fake": embedder()})
    await first.put(skill("skill://p/a", "alpha"))
    assert await top(second, "alpha") == ["skill://p/a"]
    await first.patch("skill://p/a", "private")
    assert await top(second, "alpha") == []
    assert await top(second, "alpha", scope=Scope(user="p")) == ["skill://p/a"]
    await first.remove("skill://p/a")
    assert await top(second, "alpha", scope=Scope(user="p")) == []


async def test_switch_model(store, models):
    encoder = Encoder(store, models, default="old")
    await encoder.put(skill("skill://p/a", "alpha"))
    assert await top(encoder, "alpha", "new") == []
    assert await encoder.reencode("new") == 1
    assert await top(encoder, "alpha", "new") == ["skill://p/a"]
    await encoder.put(skill("skill://p/b", "beta"))
    assert (await top(encoder, "beta", "new"))[0] == "skill://p/b"
    switched = Encoder(store, models, default="new")
    assert (await switched.search("beta", Scope(), 10))[0] == "new"
    with pytest.raises(ValueError):
        await switched.drop("new")
    await switched.drop("old")
    assert await switched.status() == {"model": "new", "models": ["new"], "skills": 2}


async def test_reencode_catches_up_with_missed_changes(store, models):
    encoder = Encoder(store, models, default="old")
    await encoder.put(skill("skill://p/a", "alpha"))
    await encoder.put(skill("skill://p/b", "beta"))
    await encoder.reencode("new")
    await store.patch("old", "skill://p/a", "private", "changed")
    await store.remove("old", "skill://p/b")
    assert await encoder.reencode("new") == 1
    assert await store.record("new", "skill://p/a") == (skill("skill://p/a", "alpha", "private"), "changed")
    assert not await store.has("new", "skill://p/b")
    assert await encoder.reencode("new") == 0


async def test_model_commands_reject_bad_targets(store, models):
    encoder = Encoder(store, models, default="old")
    with pytest.raises(ValueError):
        await encoder.reencode("old")
    with pytest.raises(UnknownModel):
        await encoder.reencode("nope")
    with pytest.raises(UnknownModel):
        await encoder.drop("new")


def test_default_model_must_be_configured(store):
    with pytest.raises(UnknownModel):
        Encoder(store, {"old": embedder("old")}, default="new")
