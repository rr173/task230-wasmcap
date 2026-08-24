# 手语视频动作边界标注台 (task230-signlang)

面向手语语言学研究者，对视频帧、手部轨迹与语义单位进行动作边界标注、重叠表达标记、多人分歧裁决，并冻结为不可变语料版本。

## 业务闭环

导入视频帧摘要与说话人 → 系统按手部可见帧建议候选动作段 → 标注者调整边界、添加语义标签 → 多人对同一动作段提交分歧意见 → 裁决者采纳边界并发布语料版本（旧版本保留为替代）。

## 核心状态机

- 视频样本：`importing → annotating → adjudicating → published → sealed`
- 动作段：`candidate → annotated / overlapping / invalid`
- 标注意见：`draft → submitted → conflict → adjudicated`
- 语料版本：`editing → shared → frozen → superseded`

## 关键不变量

- 帧序号不得倒退；同一 (sample, index) 幂等。
- 动作段起止帧必须合法（start ≤ end，且不超过帧数）。
- 冻结语料版本不可覆盖，仅生成替代版本。
- 分歧保留各方原意见，裁决前不得静默合并。

## 标准命令

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test  ./...
./signlang --smoke-test          # 离线端到端自检
./signlang --addr :8080 --db signlang.db   # 长驻服务（根路径为标注 UI）
```

## 目录结构

```
cmd/signlang/main.go       入口（--smoke-test / --addr / --db）
internal/model             实体与错误
internal/store             SQLite 持久化（建表迁移 + CRUD）
internal/sample            样本与帧、候选边界建议
internal/gesture           动作段与重叠检测
internal/conflict          分歧与裁决
internal/corpus            语料快照与冻结
internal/service          业务编排
internal/httpapi          /api 路由
internal/webui            逐帧标注单页
internal/demo             端到端自检种子
```
