# RetainCore 数据保留治理 —— 项目设计

## 1. 问题、用户与非目标

### 问题

企业持续产生的数据资产（订单快照、日志、画像、报表等）具有不同的敏感性、用途和法务要求。数据不能无限期保存，也不能在达到保留期限前被随意删除。运营团队需要一套可审计、可证明、可复核的系统来回答三个问题：

1. 某份数据应当保留多久？
2. 它现在是否已经达到可以清除的时点？
3. 清除动作是否按策略执行、失败后能否自动重试，并且留下了不可篡改的证据？

### 目标用户

- **数据治理专员**：登记数据资产，为资产绑定保留策略，申请并复核清除。
- **法务/合规人员**：对涉及诉讼或监管的数据下发「保留冻结」，阻止清除。
- **策略管理员**：起草、启用、退役保留策略。
- **审计人员**：查看清除证据与审计轨迹，确认处置符合策略。

### 非目标

- 不实现身份认证与权限模型（应由反向代理或网关提供）。
- 不真正搬运、删除外部存储中的原始数据；本系统负责判定、调度与留证，真实的删除动作由可插拔的清除适配器执行。
- 不实现分布式调度或跨服务事务；单实例进程 + 本地 SQLite 即可运行。
- 不做通用的报表、看板或数据导出产品。

## 2. 业务实体与不变量

### 数据集 Dataset

| 字段 | 说明 |
|---|---|
| id | 全局唯一、不可变的标识符，形如 `cust-orders-2023` |
| name | 展示名，可为中文 |
| category | 分类键，例如 `customer` / `logs` / `analytics` |
| classification | 敏感级别：`public` / `internal` / `confidential` / `restricted` |
| owner | 负责人 |
| created_at / last_modified_at | 时间戳，用于保留期计算 |
| status | `active` / `archived` / `purged` |

**不变量：**

- `id` 符合 `[a-z0-9][a-z0-9-]{1,63}`，且唯一、不可变。
- `classification` 必须是上述四档之一。
- `last_modified_at` 不得早于 `created_at`。
- `purged` 是终态，不能迁移到任何其他状态；`archived` 与 `active` 可双向迁移。

### 保留策略 RetentionPolicy

| 字段 | 说明 |
|---|---|
| id | 策略唯一标识 |
| name / description | 名称与说明 |
| retention_duration | 保留时长，自 `last_modified_at` 起算 |
| purge_method | 清除方式：`delete` / `anonymize` / `export_then_delete` |
| requires_approval | 清除前是否需要人工审批 |
| review_days | 复核宽限天数，叠加在保留时长之后 |
| status | `draft` / `active` / `retired` |
| version | 版本号，每次变更递增 |

**不变量：**

- `retention_duration > 0`。
- 策略修订不可变：修改活动策略会生成新版本，历史版本保留不变。
- 只有 `active` 策略能被绑定；`retired` 策略不可再绑定。

### 策略绑定 PolicyBinding

关联一个数据集与一个策略版本，含 `effective_at`。一个数据集在同一时刻至多有一条生效绑定；换绑会保留历史绑定记录，便于审计「当时适用哪条策略」。

### 保留冻结 LegalHold

| 字段 | 说明 |
|---|---|
| id / name / reason | 标识、名称、冻结原因 |
| dataset_ids | 受冻结约束的数据集列表 |
| expires_at | 可选过期时间 |
| status | `active` / `released` |

**不变量：**

- 处于 `active` 冻结中的数据集不得被判定为可清除，也不得创建新的清除任务。
- `released` 是终态；释放后不可重新激活同一条冻结（需要新冻结则新建）。

### 策略例外 Exception

为特定数据集覆盖默认保留时长，需人工审批：

| 字段 | 说明 |
|---|---|
| dataset_id / policy_id | 被覆盖的数据集与策略 |
| retention_duration | 覆盖后的保留时长 |
| reason | 例外原因 |
| status | `pending` / `approved` / `rejected` / `revoked` |

**不变量：**

- 只有 `approved` 例外参与资格计算；`rejected`、`revoked` 不参与。
- 例外必须指向 `active` 策略与未被清除的数据集。

### 清除任务 PurgeJob

| 字段 | 说明 |
|---|---|
| id | 任务标识 |
| dataset_id / policy_id | 目标数据集与适用策略 |
| idempotency_key | 幂等键，同一 `dataset+policy` 评估批次全局唯一 |
| state | `pending` / `scheduled` / `awaiting_approval` / `approved` / `running` / `completed` / `failed` / `cancelled` |
| attempt_count / max_attempts | 已尝试次数与上限 |
| scheduled_at / executed_at / completed_at | 时间戳 |
| evidence_digest | 清除证据摘要（SHA-256） |
| last_error | 最近一次失败信息 |

**状态机（见第 4 节）。**

### 审计记录 AuditRecord

`id`、`occurred_at`、`actor`、`action`、`entity_type`、`entity_id`、`details`（JSON）。审计记录只追加、不可修改、不可删除。

## 3. 端到端工作流

### 工作流 A：登记数据集并绑定保留策略

`创建数据集 → 校验字段与分类 → 持久化 → 绑定活动策略（记录绑定历史）`。

失败行为：字段非法返回 400 并给出字段级错误；策略不存在或非 `active` 返回 409；数据集已存在返回 409。

### 工作流 B：策略生命周期

`起草策略（draft）→ 校验时长/方式 → 激活（active）→ 退役（retired）`。

修订活动策略会生成 `version+1` 的新版本；已退役策略无法再激活。每次状态变化写入审计。

### 工作流 C：资格评估与清除调度

评估器周期性（默认 30 秒）或手动触发（`POST /api/evaluations/run`）遍历所有「active 数据集 + active 策略绑定」：

1. 计算保留截止时间 = `last_modified_at + retention_duration + review_days`（若存在 `approved` 例外则用覆盖时长）。
2. 若 `now < 截止时间`，跳过。
3. 若数据集处于 `active` 冻结，跳过。
4. 若已存在未完成（`pending/scheduled/awaiting_approval/approved/running`）的任务，跳过（幂等）。
5. 创建清除任务，初始状态按策略 `requires_approval` 决定为 `scheduled` 或 `awaiting_approval`。

该工作流体现**时间判断 + 幂等去重**。

### 工作流 D：清除执行与重试

执行器周期拉取 `scheduled` / `approved` 任务：

1. 标记为 `running`，调用清除适配器（本地适配器模拟真实删除并返回证据摘要）。
2. 成功 → `completed`，写入证据摘要与审计。
3. 失败 → `failed`，`attempt_count+1`；若未达 `max_attempts` 则回到 `scheduled` 等待重试，否则保持 `failed` 并记录 `last_error`。

该工作流体现**并发执行 + 失败重试 + 终态幂等**。

### 工作流 E：保留冻结

`创建冻结 → 阻止评估与清除 → 释放冻结`。冻结可设置 `expires_at`，评估器在冻结过期后视为已释放（逻辑判断，不改变状态行）。冻结存在时，对已有 `pending/scheduled/awaiting_approval` 的任务执行取消。

### 工作流 F：策略例外审批

`提交例外（pending）→ 审批通过（approved）/ 驳回（rejected）→ 撤销（revoked）`。只有 `approved` 例外改变资格计算。

## 4. 状态转换与失败行为

清除任务状态机：

```text
pending
  └─> scheduled
        ├─> awaiting_approval   (策略要求审批时)
        │     ├─> approved      (人工批准)
        │     └─> cancelled     (驳回或取消)
        └─> approved            (无需审批时)
              └─> running
                    ├─> completed
                    └─> failed
                          ├─> scheduled   (尝试次数未超限，自动重试)
                          └─> failed      (尝试次数超限，终态)

scheduled / awaiting_approval / approved ──> cancelled  (冻结或人工取消)
```

策略状态机：`draft → active → retired`（不可逆）。保留冻结状态机：`active → released`（不可逆）。例外状态机：`pending → approved | rejected`，`approved → revoked`。

失败行为约定：所有外部动作（清除适配器）都设置超时；执行器在进程退出时等待正在运行的任务收尾；SQLite 写操作失败返回可操作错误并回滚事务。

## 5. 包与模块职责

依赖方向始终向内（transport → application → domain；transport/application → ports → store 实现）：

| 包 | 职责 |
|---|---|
| `internal/domain` | 实体、值对象、状态机、资格计算的纯函数，不依赖任何基础设施 |
| `internal/service` | 用例编排、评估器、执行器、端口接口（Store / Clock / 清除适配器） |
| `internal/store` | SQLite 仓储实现、迁移、幂等记录 |
| `internal/httpapi` | HTTP 路由、请求校验、错误映射、JSON 序列化 |
| `internal/config` | 环境变量加载与启动校验 |
| `internal/clock` | 可注入时钟，便于确定性测试 |
| `cmd/retaincore` | 装配、优雅启动/关闭、后台循环 |
| `frontend` | 内嵌的中文运维界面（HTML/CSS/JS，无构建依赖） |

## 6. 持久化与迁移策略

使用纯 Go 的 `modernc.org/sqlite` 驱动，免 CGO，支持 ARM/x86 Docker 镜像。表：`datasets`、`retention_policies`、`policy_bindings`、`legal_holds`、`hold_datasets`、`exceptions`、`purge_jobs`、`audit_records`、`schema_migrations`。

迁移在启动时于一个事务内按版本号顺序执行，记录到 `schema_migrations`；任何一步失败则回滚并拒绝启动。默认数据目录 `./data`，数据库文件 `retaincore.db`。

## 7. API 与事件契约

统一 JSON 响应：成功为 `{ "data": ... }`，失败为 `{ "error": { "code", "message", "fields" } }`。写操作支持 `Idempotency-Key` 头。健康检查 `GET /healthz`，就绪检查 `GET /readyz`。

```text
POST /api/datasets                      登记数据集
GET  /api/datasets                      查询数据集
GET  /api/datasets/{id}                 数据集详情
POST /api/datasets/{id}/archive         归档
POST /api/datasets/{id}/restore         恢复
POST /api/datasets/{id}/bindings        绑定策略

POST /api/policies                      起草策略
GET  /api/policies                      查询策略
POST /api/policies/{id}/activate        激活策略
POST /api/policies/{id}/retire          退役策略

POST /api/holds                         创建保留冻结
GET  /api/holds                         查询冻结
POST /api/holds/{id}/release            释放冻结

POST /api/exceptions                    提交策略例外
GET  /api/exceptions                    查询例外
POST /api/exceptions/{id}/approve       批准例外
POST /api/exceptions/{id}/reject        驳回例外
POST /api/exceptions/{id}/revoke        撤销例外

POST /api/evaluations/run               手动触发资格评估
GET  /api/purge-jobs                    查询清除任务
POST /api/purge-jobs/{id}/approve       批准待审批任务
POST /api/purge-jobs/{id}/cancel        取消任务

GET  /api/audit                         查询审计轨迹
GET  /api/overview                      总览指标
```

## 8. 并发、幂等与校验规则

- **并发**：执行器使用固定数量的工作协程消费任务队列；每个任务在同一时刻只被一个协程处理（通过 SQLite 原子更新抢占 `running`）。
- **幂等**：评估创建任务以 `dataset_id + policy_version` 为幂等键去重；清除完成以任务 ID 为幂等边界，重复执行不会产生第二条审计证据。
- **时钟**：所有时间判断通过 `internal/clock` 注入，测试使用固定时钟，运行使用真实时钟。
- **校验**：ID 格式、敏感级别枚举、时长解析（如 `30d`）、百分比无关的数值范围、必填字段均在领域层集中校验。

## 9. 测试计划与运行方式

- 领域层：状态机、资格计算、时长解析、不变量校验。
- 服务层：评估/执行的编排与幂等、重试逻辑、冻结阻断。
- 存储层：迁移幂等、仓储约束（唯一键、终态）。
- 传输层：请求校验、错误映射、路由。

运行：

```powershell
go test ./... -count=1
go vet ./...
go build ./...
python scripts/audit_project.py --repo . --go-workdir . --target standard --frontend auto
```

## 10. 实现切片

1. 领域实体与状态机（含测试）。
2. 存储层与迁移（含测试）。
3. 服务层：数据集/策略/冻结/例外用例。
4. 评估器与执行器（含重试、幂等）。
5. HTTP 传输层与装配。
6. 中文前端界面。
7. 运行时验证与干净基线。
