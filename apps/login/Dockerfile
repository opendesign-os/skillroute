FROM node:26.15.0-slim AS build
WORKDIR /src
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml tsconfig.base.json ./
RUN npm install --global "$(node -p 'require("./package.json").packageManager')"
COPY packages/typescript packages/typescript
COPY apps/login apps/login
RUN --mount=type=cache,target=/pnpm/store \
    pnpm install --frozen-lockfile --store-dir /pnpm/store --filter @skillroute/login...
RUN pnpm --filter @skillroute/login build

FROM node:26.15.0-slim
ENV NODE_ENV=production
WORKDIR /app
COPY --from=build /src/apps/login/.output .output
COPY --from=build /src/apps/login/migrations migrations
USER node
CMD ["node", "--import", "./.output/server/telemetry.mjs", ".output/server/index.mjs"]
