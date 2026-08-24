基于 Go 实现的手语视频动作边界标注 Web 项目，一款后端服务，完成视频帧级动作起止边界标注、多人标注意见分歧裁决与不可变语料版本冻结。

# BENZHI 评测说明

本说明供评测系统（benzhi）使用，描述构建、运行与自检契约。

## 项目类型

手语视频动作边界标注台：面向手语语言学研究者，对视频帧、手部轨迹与语义单位进行动作边界标注、重叠表达标记、多人分歧裁决，并冻结为不可变语料版本。

## 标准构建命令

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go build -o signlang ./cmd/signlang
```

环境固定：Go 1.26.3，`CGO_ENABLED=0`，SQLite 使用纯 Go 驱动 `modernc.org/sqlite`（无需 CGO）。

## 运行与 API

```bash
./signlang --addr :8080 --db signlang.db
```

- HTTP 路由统一前缀 `/api`，根路径 `/` 提供逐帧标注单页 UI。
- 主要 API：
  - `POST /api/samples` 导入视频样本
  - `POST /api/samples/{id}/speakers` 登记说话人
  - `GET /api/samples/{id}/frames` 列出帧
  - `GET /api/samples/{id}/suggest-spans` 按手部可见帧建议候选边界
  - `POST /api/samples/{id}/segments` 提交动作段
  - `GET /api/samples/{id}/segments`、`/boundary-stats`
  - `POST /api/segments/{id}/opinions` 提交分歧意见
  - `POST /api/segments/{id}/adjudicate` 裁决
  - `GET /api/samples/{id}/divergence` 分歧计数
  - `POST /api/samples/{id}/corpus/freeze` 冻结语料版本
  - `GET /api/metrics`、`GET /api/selfcheck`

## Docker 双架构

评测镜像由 `benzhi.Dockerfile` 构建，ENTRYPOINT 为 `/signlang`，默认 CMD 启动长驻 HTTP 服务。镜像需支持 `linux/amd64` 与 `linux/arm64` 双架构。

## --smoke-test 契约（Docker 门禁唯一判据）

```bash
./signlang --smoke-test
```

该命令不启动长驻服务，而是：导入样本 → 双人标注产生分歧 → 提交意见 → 裁决 → 冻结语料版本 → **关闭并重新打开同一 SQLite 数据库验证持久化与重启恢复**，最后以退出码 0 结束并打印 `smoke test passed: ...`。Docker 门禁对两平台分别执行 `docker buildx build --load` + `docker run --smoke-test`，均需 exit 0。

## 持久化与重启恢复

SQLite 持久化样本、帧、动作段、意见、裁决与语料版本；服务重启后通过 `Recover` 恢复导入中样本状态。同一帧摘要幂等，冻结语料版本不可覆盖（仅生成替代版本）。
