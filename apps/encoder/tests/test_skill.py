from encoder.domain.skill import owner, paths


def test_owner_is_the_first_segment():
    assert owner("skill://acme/billing/refunds") == "acme"


def test_paths_are_whole_segment_prefixes():
    assert paths("skill://acme/billing/refunds") == ["acme", "acme/billing", "acme/billing/refunds"]
