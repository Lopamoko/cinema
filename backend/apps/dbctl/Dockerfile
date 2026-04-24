# Build from the backend/ repo root so migrations and the dbctl module can
# both be included in the image:
#
#   docker build -f apps/dbctl/Dockerfile -t cinema-dbctl backend/
#
FROM golang:1.23-alpine AS builder

WORKDIR /src

COPY apps/dbctl/go.mod apps/dbctl/go.sum ./
RUN go mod download

COPY apps/dbctl/ ./

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath -ldflags="-s -w" \
    -o /out/dbctl \
    .

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /out/dbctl /app/dbctl
# Migrations live outside the dbctl module, so we copy them from the build
# context (backend/db/migrations) rather than from the builder stage.
COPY db/migrations /app/migrations

USER nonroot:nonroot
ENV DBCTL_DIR=/app/migrations

ENTRYPOINT ["/app/dbctl"]
