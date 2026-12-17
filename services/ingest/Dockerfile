FROM node:26.15.0-slim AS console
WORKDIR /src
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml tsconfig.base.json ./
RUN npm install --global "$(node -p 'require("./package.json").packageManager')"
COPY packages/typescript packages/typescript
COPY apps/web apps/web
RUN --mount=type=cache,target=/pnpm/store \
    pnpm install --frozen-lockfile --store-dir /pnpm/store --filter @skillroute/web...
RUN pnpm --filter @skillroute/web exec vite build

FROM golang:1.27.5-alpine3.25 AS build
WORKDIR /src
COPY go.work go.work.sum ./
COPY clients/edge/go.mod clients/edge/go.sum clients/edge/
COPY services/router/go.mod services/router/go.sum services/router/
COPY packages/go packages/go
COPY services/ingest services/ingest
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ingest ./services/ingest

FROM alpine:3.25.0
RUN apk add --no-cache git && install -d -o nobody -g nobody /var/lib/skillroute/content
COPY --from=build /out/ingest /usr/local/bin/ingest
COPY --from=console /src/apps/web/dist /srv/console
ENV CONSOLE=/srv/console
WORKDIR /etc/skillroute
USER nobody
ENTRYPOINT ["/usr/local/bin/ingest"]
CMD ["serve"]
