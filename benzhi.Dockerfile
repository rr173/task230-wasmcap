# syntax=docker/dockerfile:1
FROM docker.m.daocloud.io/library/golang:1.26.3-bookworm AS builder

WORKDIR /app
ENV CGO_ENABLED=0 \
    GOTOOLCHAIN=local \
    GOPROXY=https://goproxy.cn,direct \
    GOSUMDB=sum.golang.google.cn

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build ./...
RUN go build -o /out/wasmcap ./cmd/wasmcap

FROM docker.m.daocloud.io/library/alpine:3.20
WORKDIR /app
COPY --from=builder /out/wasmcap /wasmcap
EXPOSE 8080
ENTRYPOINT ["/wasmcap"]
CMD ["--addr", ":8080", "--db", "/app/wasmcap.db"]
