import json
from pathlib import Path

from src.core.app import create

CONTRACT = Path(__file__).resolve().parents[1] / "docs" / "openapi.json"


def test_openapi_matches_the_contract():
    stored = json.loads(CONTRACT.read_text(encoding="utf-8"))
    assert stored == create(None).openapi(), (
        "docs/openapi.json 与代码不一致：运行 uv run main.py openapi > docs/openapi.json 重新生成"
    )
