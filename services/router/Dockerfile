FROM golang:1.27.5-alpine3.25 AS build
WORKDIR /src
COPY go.work go.work.sum ./
COPY clients/edge/go.mod clients/edge/go.sum clients/edge/
COPY services/ingest/go.mod services/ingest/go.sum services/ingest/
COPY packages/go packages/go
COPY services/router services/router
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/router ./services/router

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/router /usr/local/bin/router
WORKDIR /etc/skillroute
ENTRYPOINT ["/usr/local/bin/router"]
CMD ["serve"]
