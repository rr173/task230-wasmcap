# syntax=docker/dockerfile:1

# builder: identical Go toolchain to the local machine
FROM docker.m.daocloud.io/library/golang:1.26.3-bookworm AS builder
WORKDIR /src
COPY . .
ENV CGO_ENABLED=0 \
    GOTOOLCHAIN=local \
    GOPROXY=https://goproxy.cn,direct \
    GOSUMDB=sum.golang.google.cn
RUN go build -o /out/signlang ./cmd/signlang

# runtime: minimal image
FROM docker.m.daocloud.io/library/alpine:3.20
WORKDIR /app
COPY --from=builder /out/signlang /signlang
EXPOSE 8080
ENTRYPOINT ["/signlang"]
CMD ["--addr", ":8080", "--db", "/app/signlang.db"]
