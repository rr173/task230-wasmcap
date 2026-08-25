# WebAssembly 模块能力边界验证服务

这是一个基于 Go 的纯后端运行时验证服务：解析 WebAssembly 模块描述中的导入项、导出入口、直接/间接调用边，计算可达宿主能力闭包，并按 allow/deny 策略生成越界路径和不可变能力证明。

## 核心闭环

上传模块描述 → 解析模块图 → 创建并激活能力策略 → 分析可达调用路径 → 生成越界发现 → 发布能力证明 → 封存模块并支持重启恢复。

## 模块描述

服务接收 JSON 描述，表达 WASM 运行时分析所需的语义对象：

```json
{
  "imports": [{"namespace":"host","name":"log","kind":"func","capability":"io.write"}],
  "functions": [{"name":"main","exported":true,"entry":true},{"name":"helper"}],
  "edges": [{"from":"main","to":"helper","kind":"direct","site":"main:0"},{"from":"helper","to":"host.log","kind":"direct","site":"helper:1"}]
}
```

`kind=indirect` 的边可以通过 `targets` 声明间接调用表目标。解析阶段会拒绝未知目标、重复边、空入口和非法导入。

## 标准命令

```bash
GOTOOLCHAIN=local go build ./...
GOTOOLCHAIN=local go vet ./...
GOTOOLCHAIN=local go test ./...
GOTOOLCHAIN=local go run ./cmd/wasmcap --smoke-test
GOTOOLCHAIN=local go run ./cmd/wasmcap --addr :8080 --db ./wasmcap.db
```

`--smoke-test` 使用临时 SQLite 文件完成上传、解析、策略激活、调用图分析、越界发现、证明发布、关闭数据库、重新打开并核对证明哈希的端到端自检。

## API

服务使用 `/api` 前缀，包含模块创建/解析、导入/函数/边/图查询、策略创建与激活、分析、发现确认或抑制、能力闭包、证明发布与查询、封存、统计、健康和自检等 25 条路由。

## 持久化

SQLite 使用 WAL 和单写连接，保存模块、导入项、函数、调用边、策略、分析、发现和证明。模块摘要、策略版本和证明版本均有唯一约束；发布证明不被后续分析覆盖，后续变化生成新版本。
