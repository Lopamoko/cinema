# Build context is apps/moderation-api/ — self-contained (no go workspace tie-ins).
#
#   docker build -f apps/moderation-api/Dockerfile -t cinema-moderation-api apps/moderation-api
#
FROM node:22-alpine AS builder

WORKDIR /src

# package*.json first for deterministic layer caching.
COPY package.json package-lock.json* ./
RUN npm ci --no-audit --no-fund

COPY tsconfig*.json nest-cli.json ./
COPY src ./src

RUN npm run build && npm prune --omit=dev

# ---------------------------------------------------------------------------
FROM node:22-alpine AS runtime

RUN addgroup -S app && adduser -S -G app app
WORKDIR /app

COPY --from=builder --chown=app:app /src/node_modules ./node_modules
COPY --from=builder --chown=app:app /src/dist ./dist
COPY --from=builder --chown=app:app /src/package.json ./package.json

USER app
EXPOSE 8100

CMD ["node", "dist/main.js"]
