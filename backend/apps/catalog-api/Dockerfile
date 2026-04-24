FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath -ldflags="-s -w" \
    -o /out/catalog-api \
    ./cmd/server

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath -ldflags="-s -w" \
    -o /out/catalog-sync \
    ./cmd/sync

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /out/catalog-api /app/catalog-api
COPY --from=builder /out/catalog-sync /app/catalog-sync

USER nonroot:nonroot
EXPOSE 8300

ENTRYPOINT ["/app/catalog-api"]
