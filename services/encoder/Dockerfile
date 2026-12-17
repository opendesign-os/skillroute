FROM python:3.12.16-slim-trixie AS build
COPY --from=ghcr.io/astral-sh/uv:0.13.10 /uv /bin/uv
ENV UV_COMPILE_BYTECODE=1 UV_LINK_MODE=copy UV_PYTHON_DOWNLOADS=0
WORKDIR /app
RUN --mount=type=cache,target=/root/.cache/uv \
    --mount=type=bind,source=uv.lock,target=uv.lock \
    --mount=type=bind,source=pyproject.toml,target=pyproject.toml \
    --mount=type=bind,source=services/encoder/pyproject.toml,target=services/encoder/pyproject.toml \
    uv sync --locked --no-dev --no-install-workspace --package skillroute-encoder
COPY pyproject.toml uv.lock ./
COPY services/encoder services/encoder
RUN --mount=type=cache,target=/root/.cache/uv \
    uv sync --locked --no-dev --no-editable --package skillroute-encoder

FROM python:3.12.16-slim-trixie
COPY --from=build /app/.venv /app/.venv
ENV PATH=/app/.venv/bin:$PATH
WORKDIR /etc/skillroute
USER nobody
ENTRYPOINT ["encoder"]
CMD ["serve"]
