# ============================================================
# Stage 1: Dependencies — cached layer for go mod download
# ============================================================
FROM golang:1.25-alpine AS deps

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download && go mod verify

# ============================================================
# Stage 2: Build — compile the binary with full optimizations
# ============================================================
FROM deps AS build

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -extldflags '-static'" \
    -trimpath \
    -o /app/server \
    ./cmd/server

# ============================================================
# Stage 3: Runtime — minimal scratch image
# ============================================================
FROM scratch

COPY --from=build /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

COPY --from=build /app/server /server
COPY config/config.yaml /config/config.yaml
COPY migrations/ /migrations/

EXPOSE 8080

ENTRYPOINT ["/server"]
