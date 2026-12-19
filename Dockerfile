# syntax=docker/dockerfile:1
FROM node:26.15.0-slim AS apps
WORKDIR /src
ARG npm_config_registry
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml tsconfig.base.json ./
RUN npm install --global "$(node -p 'require("./package.json").packageManager')"
COPY packages/typescript packages/typescript
COPY apps/web apps/web
COPY apps/login apps/login
RUN --mount=type=cache,target=/pnpm/store \
    pnpm install --frozen-lockfile --store-dir /pnpm/store --filter @skillroute/web... --filter @skillroute/login...
COPY docs/openapi.json docs/openapi.json
RUN pnpm --filter @skillroute/web exec vite build && pnpm --filter @skillroute/login build

FROM golang:1.27.5-alpine3.25 AS services
WORKDIR /src
ARG GOPROXY
COPY go.work go.work.sum ./
COPY clients/edge/go.mod clients/edge/go.sum clients/edge/
COPY packages/go packages/go
COPY services/ingest services/ingest
COPY services/router services/router
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./services/ingest ./services/router

FROM python:3.12.16-slim-trixie AS encoder
COPY --from=ghcr.io/astral-sh/uv:0.13.10 /uv /bin/uv
ENV UV_COMPILE_BYTECODE=1 UV_LINK_MODE=copy UV_PYTHON_DOWNLOADS=0
WORKDIR /app
COPY pyproject.toml uv.lock ./
COPY services/encoder services/encoder
RUN --mount=type=cache,target=/root/.cache/uv \
    uv sync --locked --no-dev --no-editable --package skillroute-encoder

FROM python:3.12.16-slim-trixie
RUN sed -i 's|http://deb.debian.org|https://deb.debian.org|' /etc/apt/sources.list.d/debian.sources \
    && apt-get update \
    && apt-get install -y --no-install-recommends git libatomic1 \
    && rm -rf /var/lib/apt/lists/* \
    && pip install --no-cache-dir --root-user-action=ignore supervisor==4.3.0 \
    && install -d -o nobody -g nogroup /var/lib/skillroute/content \
    && install -d /etc/skillroute/ingest /etc/skillroute/router /etc/skillroute/encoder
COPY --from=node:26.15.0-slim /usr/local/bin/node /usr/local/bin/
COPY --from=caddy:2.11.9-alpine /usr/bin/caddy /usr/local/bin/
COPY --from=services /out/ /usr/local/bin/
COPY --from=encoder /app/.venv /app/.venv
COPY --from=apps /src/apps/web/dist /srv/console
COPY --from=apps /src/apps/login/.output /srv/login/.output
COPY --from=apps /src/apps/login/migrations /srv/login/migrations
COPY <<'EOF' /etc/caddy/Caddyfile
{
	servers {
		trusted_proxies static private_ranges
		trusted_proxies_strict
	}
}

(upstream) {
	reverse_proxy {args[0]} {
		header_up X-Forwarded-For {client_ip}
	}
}

:{$PORT} {
	handle /auth/* {
		import upstream 127.0.0.1:3000
	}

	@issuer path /.well-known/oauth-authorization-server/auth /.well-known/openid-configuration/auth
	handle @issuer {
		rewrite * /auth/.well-known/{http.request.uri.path.1}
		import upstream 127.0.0.1:3000
	}

	@router path /api /api/* /mcp /.well-known/oauth-protected-resource/api /.well-known/oauth-protected-resource/mcp
	handle @router {
		import upstream 127.0.0.1:8300
	}

	@encoder {
		method GET
		path /encoder/health
	}
	handle @encoder {
		uri strip_prefix /encoder
		import upstream 127.0.0.1:8100
	}

	handle {
		import upstream 127.0.0.1:8200
	}
}
EOF
COPY <<'EOF' /etc/supervisord.conf
[supervisord]
nodaemon=true
logfile=/dev/null
logfile_maxbytes=0
pidfile=/tmp/supervisord.pid

[program:gateway]
command=caddy run --config /etc/caddy/Caddyfile --adapter caddyfile
environment=XDG_CONFIG_HOME="/tmp",XDG_DATA_HOME="/tmp"
autorestart=true
redirect_stderr=true
stdout_logfile=/dev/stdout
stdout_logfile_maxbytes=0

[program:login]
command=bash -c 'until : 2>/dev/null </dev/tcp/127.0.0.1/8200; do sleep 1; done; exec node --import ./.output/server/telemetry.mjs .output/server/index.mjs'
directory=/srv/login
environment=PORT="3000",BETTER_AUTH_URL="%(ENV_URL)s"
autorestart=true
redirect_stderr=true
stdout_logfile=/dev/stdout
stdout_logfile_maxbytes=0

[program:ingest]
command=ingest serve
directory=/etc/skillroute/ingest
environment=PORT="8200"
autorestart=true
redirect_stderr=true
stdout_logfile=/dev/stdout
stdout_logfile_maxbytes=0

[program:router]
command=router serve
directory=/etc/skillroute/router
environment=PORT="8300",URL="%(ENV_URL)s/api"
autorestart=true
redirect_stderr=true
stdout_logfile=/dev/stdout
stdout_logfile_maxbytes=0

[program:encoder]
command=encoder serve
directory=/etc/skillroute/encoder
environment=PORT="8100",OPENAI_MODEL="%(ENV_EMBEDDING_MODEL)s"
autorestart=true
redirect_stderr=true
stdout_logfile=/dev/stdout
stdout_logfile_maxbytes=0
EOF
COPY --chmod=755 <<'EOF' /usr/local/bin/migrate
#!/bin/sh
set -e
ingest migrate --config /etc/skillroute/ingest/config.yaml
router migrate --config /etc/skillroute/router/config.yaml
cd /srv/login
BETTER_AUTH_URL="$URL" exec node .output/migrate.cjs
EOF
ENV PORT=8080 HOST=127.0.0.1 NODE_ENV=production PATH=/app/.venv/bin:$PATH CONSOLE=/srv/console \
    ENCODER_URL=http://127.0.0.1:8100 INGEST_URL=http://127.0.0.1:8200 \
    STORAGE_URL="file:///var/lib/skillroute/content?create_dir=true&no_tmp_dir=true&metadata=skip"
USER nobody
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=10s --start-period=30s --retries=3 \
    CMD python -c "import socket, urllib.request; urllib.request.urlopen('http://127.0.0.1:$PORT/auth/api/ok', timeout=5); [socket.create_connection(('127.0.0.1', port), timeout=5).close() for port in (8100, 8200, 8300)]"
CMD ["supervisord", "-c", "/etc/supervisord.conf"]
