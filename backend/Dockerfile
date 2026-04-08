FROM golang:1.21-alpine AS builder
WORKDIR /src

RUN apk add --no-cache git build-base

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/codeweave-server ./cmd/server

FROM alpine:3.20 AS runtime
WORKDIR /app

RUN apk add --no-cache ca-certificates docker-cli && \
    addgroup -S app && adduser -S app -G app

COPY --from=builder /out/codeweave-server /app/codeweave-server

EXPOSE 8080 6060
USER app

CMD ["/app/codeweave-server"]
