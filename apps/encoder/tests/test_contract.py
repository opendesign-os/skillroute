import json
import os
from pathlib import Path

from encoder.api.app import create

CONTRACT = Path(__file__).resolve().parents[1] / "openapi.json"


def test_openapi_matches_the_contract(encoder):
    spec = create(encoder).openapi()
    if os.environ.get("UPDATE_OPENAPI"):
        CONTRACT.write_text(json.dumps(spec, ensure_ascii=False, indent=2) + "\n", encoding="utf-8", newline="\n")
    assert json.loads(CONTRACT.read_text(encoding="utf-8")) == spec
