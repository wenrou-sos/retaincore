# RetainCore 数据保留治理

RetainCore 是一个自包含的数据保留治理控制台：登记数据资产、定义保留策略、评估保留资格、调度并执行清除，同时用保留冻结、策略例外和只追加审计轨迹保证处置过程可证明、可复核。

仓库是一个干净的 `standard` 层级基线，包含完整可运行的业务产品及其常规回归测试，用于后续的可控可靠性评测。

## 功能概览

- 登记数据集并绑定保留策略（记录绑定历史）。
- 起草、激活、退役保留策略。
- 评估数据集保留资格（保留时长 + 复核宽限 + 已批准例外 + 保留冻结）。
- 调度清除任务，支持人工审批与自动执行、失败重试、证据摘要留证。
- 创建/释放保留冻结，冻结期间阻止清除。
- 提交并审批策略例外，覆盖默认保留时长。
- 只追加的审计轨迹与总览指标。

## 技术栈

- Go 1.24 及以上。
- 纯 Go 的 `modernc.org/sqlite` 驱动，无需 C 编译器与外部数据库服务。
- 无构建依赖的中文运维界面（原生 HTML/CSS/JS，由 Go `embed` 提供）。
- Node.js 20+ 仅用于前端校验命令，非运行时必需。

## 快速开始

```powershell
go mod download
go run ./cmd/retaincore
```

打开 [http://127.0.0.1:8080](http://127.0.0.1:8080)。程序会创建 `./data/retaincore.db`、执行结构迁移、启动资格评估器与清除执行器，并同时提供 JSON API 与运维界面。

环境变量见 `.env.example`。PowerShell 示例：

```powershell
$env:RETAINCORE_ADDRESS = "127.0.0.1:8090"
$env:RETAINCORE_DATABASE = ".\data\local.db"
go run ./cmd/retaincore
```

默认配置适合本地开发。生产环境请将服务置于已认证的反向代理之后，因为 RetainCore 有意不实现身份管理。

## 核心流程演练

1. 登记数据集，例如 ID `cust-orders-2023`。
2. 起草并激活一条保留策略，例如保留 `30d`、方式 `delete`。
3. 将数据集绑定到该策略。
4. 点击「触发评估」或等待评估器：当数据集超过保留截止时间时，会生成清除任务。
5. 若策略要求审批，在「清除任务」页批准任务；执行器随后完成清除并将数据集标记为 `purged`，同时写入证据摘要。
6. 为验证冻结，先对数据集创建保留冻结，再触发评估，可观察到不会生成任务。

快速演练建议：将策略保留时长设为很小的值（如 `1s` 不支持，建议使用 `1m`）并等待，或直接调用 `POST /api/evaluations/run` 手动评估。

## API

健康与就绪：

```text
GET /healthz
GET /readyz
```

业务资源：

```text
POST /api/datasets
GET  /api/datasets
GET  /api/datasets/{id}
POST /api/datasets/{id}/archive
POST /api/datasets/{id}/restore
POST /api/datasets/{id}/bindings
GET  /api/datasets/{id}/bindings

POST /api/policies
GET  /api/policies
GET  /api/policies/{id}
POST /api/policies/{id}/activate
POST /api/policies/{id}/retire

POST /api/holds
GET  /api/holds
POST /api/holds/{id}/release

POST /api/exceptions
GET  /api/exceptions
POST /api/exceptions/{id}/approve
POST /api/exceptions/{id}/reject
POST /api/exceptions/{id}/revoke

POST /api/evaluations/run
GET  /api/purge-jobs
POST /api/purge-jobs/{id}/approve
POST /api/purge-jobs/{id}/cancel

GET  /api/audit
GET  /api/overview
```

统一 JSON 结构：成功 `{ "data": ... }`，失败 `{ "error": { "code", "message", "fields" } }`。写操作支持 `Idempotency-Key` 头，并可用 `X-Actor` 标注操作者。

## 配置

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `RETAINCORE_ADDRESS` | `127.0.0.1:8080` | HTTP 监听地址 |
| `RETAINCORE_DATABASE` | `./data/retaincore.db` | SQLite 数据库文件 |
| `RETAINCORE_EVALUATE_INTERVAL` | `30s` | 资格评估周期 |
| `RETAINCORE_EXECUTE_INTERVAL` | `5s` | 清除执行周期 |
| `RETAINCORE_MAX_ATTEMPTS` | `5` | 清除任务最大尝试次数 |
| `RETAINCORE_WORKERS` | `4` | 执行器并发工作协程数 |
| `RETAINCORE_PURGE_TIMEOUT` | `10s` | 单次清除操作超时 |
| `RETAINCORE_LOG_LEVEL` | `info` | 日志级别 |

## 测试与验证

```powershell
go test ./... -count=1
go vet ./...
go build ./...
```

前端（无依赖）校验：

```powershell
cd frontend
npm run build
```

## 架构

依赖方向始终向内：`httpapi → service → domain`，`store` 实现 `service` 依赖的仓储接口，`main` 负责装配。

```
cmd/retaincore       入口、装配、优雅启停、后台循环
internal/domain      实体、值对象、状态机、资格计算（纯业务规则）
internal/service     用例编排、评估器、执行器、端口接口
internal/store       SQLite 仓储与结构迁移
internal/httpapi     HTTP 路由、校验、错误映射
internal/config      环境变量加载与启动校验
internal/clock       可注入时钟
frontend             内嵌中文运维界面
```

详细设计见 [docs/project-design.md](docs/project-design.md)。

## Docker

多阶段构建产出纯 Go 静态二进制，支持 ARM 与 x86：

```powershell
docker build --build-arg TARGETOS=linux --build-arg TARGETARCH=amd64 -t retaincore .
docker run --rm -p 8080:8080 retaincore
```

> 本地数据库默认写入 `./data`，容器内请挂载持久卷或通过 `RETAINCORE_DATABASE` 指定路径。
