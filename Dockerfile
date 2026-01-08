FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 go build -o /bin/reasoningbank ./cmd/server

FROM alpine:3.19
ARG VERSION=dev
LABEL org.opencontainers.image.title="reasoningbank"
LABEL org.opencontainers.image.version="${VERSION}"
WORKDIR /app
COPY --from=builder /bin/reasoningbank /app/reasoningbank
COPY config/config.yaml /app/config.yaml
EXPOSE 8080
ENTRYPOINT ["/app/reasoningbank", "-config", "/app/config.yaml"]
