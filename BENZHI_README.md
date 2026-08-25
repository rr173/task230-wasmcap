基于 Go 实现的 WebAssembly 模块能力边界验证纯后端服务，解析调用图并生成宿主能力越界路径与不可变证明。

# BENZHI 评测说明

## 项目类型与能力

这是纯后端运行时分析服务，不是管理后台、工单系统或图形模拟器。服务接收模块语义描述，校验导入项和直接/间接调用边，沿导出入口计算可达能力闭包，再根据 allow/deny/unknown 策略生成发现和 SHA-256 能力证明。

## 标准构建、测试和启动命令

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go build -o wasmcap ./cmd/wasmcap
./wasmcap --smoke-test
./wasmcap --addr :8080 --db ./wasmcap.db
```

启动后真实服务入口为 `http://localhost:8080`，API 前缀为 `/api`。健康检查：

```bash
curl http://localhost:8080/api/health
curl http://localhost:8080/api/selfcheck
```

## 核心自检

`--smoke-test` 不依赖外部服务，会在临时 SQLite 文件中执行：创建模块、解析导入/函数/直接与间接调用边、激活 deny 策略、计算能力路径、生成越界发现、发布证明、关闭并重新打开同一数据库，并核对模块、图、发现、证明和根哈希均可恢复。

## Docker 契约

使用仓库内 `benzhi.Dockerfile` 和 `build_benzhi_docker.sh`，不要使用项目自带的其他 Dockerfile 作为 Benzhi 构建入口：

```bash
bash build_benzhi_docker.sh wasmcap linux/amd64
docker run --rm wasmcap --smoke-test
bash build_benzhi_docker.sh wasmcap linux/arm64
docker run --rm wasmcap --smoke-test
```

构建器固定为 `docker.m.daocloud.io/library/golang:1.26.3-bookworm`，运行时固定为 `docker.m.daocloud.io/library/alpine:3.20`，CGO 关闭并使用 Go module mode。
