# Build the ingest-worker binary and bundle it with ffmpeg + ffprobe.
#
# Context must be the backend/ repo root so we can pull the shared
# packages/contracts module via go workspace replace:
#
#   docker build -f apps/ingest-worker/Dockerfile -t cinema-ingest-worker backend/
#
FROM golang:1.25-alpine AS builder

WORKDIR /src

# Copy go module files first so the download layer caches aggressively.
COPY apps/ingest-worker/go.mod apps/ingest-worker/go.sum ./apps/ingest-worker/
COPY packages/contracts/go.mod ./packages/contracts/
COPY packages/contracts ./packages/contracts

WORKDIR /src/apps/ingest-worker
RUN go mod download

# Now the source.
COPY apps/ingest-worker/ ./

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath -ldflags="-s -w" \
    -o /out/ingest-worker \
    ./cmd/worker

# Runtime: Debian slim with ffmpeg available. Static binary + dynamic ffmpeg
# is the pragmatic middle ground — going fully static with a vendored ffmpeg
# would balloon the image without any real benefit.
FROM debian:bookworm-slim AS runtime

RUN apt-get update \
 && apt-get install -y --no-install-recommends ffmpeg ca-certificates \
 && rm -rf /var/lib/apt/lists/*

RUN useradd --system --uid 10001 --home /app --no-create-home worker
WORKDIR /app

COPY --from=builder /out/ingest-worker /app/ingest-worker

USER worker

ENTRYPOINT ["/app/ingest-worker"]
