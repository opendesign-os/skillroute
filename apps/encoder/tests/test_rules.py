from src.domain.services.rules import query_text, skill_text


def test_skill_text_truncates_description_and_body():
    name, description, body = skill_text("pdf", "d" * 600, "b" * 9000).split(" | ")
    assert (name, len(description), len(body)) == ("pdf", 500, 8000)


def test_query_text_fills_template_and_truncates():
    assert query_text("Instruct: find\nQuery:{text}", "x" * 3000) == "Instruct: find\nQuery:" + "x" * 2000


def test_query_text_keeps_braces_in_text():
    assert query_text("{text}", "use {json}") == "use {json}"
