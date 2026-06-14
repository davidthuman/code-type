
# Stage 1: Build Golang binary
FROM golang:1.24.4-alpine3.22 AS builder

WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o code-type .

# Stage 2: Distroless static image
FROM gcr.io/distroless/static-debian13:nonroot

COPY --from=builder /app/code-type /code-type
USER nonroot:nonroot

EXPOSE 8080
ENTRYPOINT ["/code-type"]
