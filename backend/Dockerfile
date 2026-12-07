FROM golang:1.22-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git ca-certificates

COPY go.mod ./
COPY . .
RUN go mod tidy && \
    CGO_ENABLED=0 GOOS=linux go build -o /out/api ./cmd/api && \
    CGO_ENABLED=0 GOOS=linux go build -o /out/worker ./cmd/worker

FROM alpine:3.20 AS api
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata wget
ENV TZ=Asia/Jakarta
COPY --from=builder /out/api /app/api
RUN mkdir -p /app/uploads
EXPOSE 8080
CMD ["/app/api"]

FROM alpine:3.20 AS worker
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Jakarta
COPY --from=builder /out/worker /app/worker
CMD ["/app/worker"]

