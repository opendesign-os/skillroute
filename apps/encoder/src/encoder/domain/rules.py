def skill_text(name: str, description: str, body: str) -> str:
    return f"{name} | {description[:500]} | {body[:8000]}"


def query_text(template: str, text: str) -> str:
    return template.replace("{text}", text[:2000])
