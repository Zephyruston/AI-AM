# AI-AM：公司 AI 账号管理

面向约 20 人团队的单公司内部工具，用“一本账”管理 ChatGPT、Claude、Codex 等 AI 账号：账号套餐、归属付款、使用人、电脑登录、月费、续费、入离职交接、权限和审计。

后端使用 Go + Gin，前端使用 React + TypeScript，数据库为 SQLite。前端构建产物嵌入 Go 二进制，运行时只需要一个二进制和一个 SQLite 文件。

## 已实现功能

- **一本账**：工具、套餐、账号标识、归属人、付款人、账期、月预算、续费日、凭据引用。
- **人对电脑**：员工、电脑设备、账号使用人、电脑登录记录均保留有效日期和历史。
- **管住钱**：人民币整数分记账；月度预算、实际付款、按人/按工具报表；共享账号默认均摊，管理员可修正付款和月预算分摊。
- **跟着人走**：角色模板生成入职任务；离职生成停用权限、关闭登录、回收设备、共享改密和账号处置任务。
- **管住权限**：管理员看全部；员工只看自己有效使用的账号，且看不到费用、凭据引用、其他员工身份和审计。
- **不存 AI 密码**：只保存密码管理器条目 ID 或保险库路径；本地登录密码使用 Argon2id 哈希。
- **提醒与异常**：续费前 30/14/7/3 天站内提醒；闲置、重复购买、离职遗留风险看板。
- **Append-only 审计**：所有业务变更追加事件；数据库禁止更新/删除事件；SHA-256 哈希链校验；投影可重建。
- **导入导出**：CSV 导入人员、设备、账号、付款；CSV/JSON 导出；SQLite 一致性备份与恢复。
- **安全基线**：会话 Cookie、CSRF、登录限流、请求体限制、CSP/安全响应头、API 字段级权限和导出脱敏。

## 技术架构

```text
React + TypeScript + Ant Design
            |
            | /api/v1
            v
Go + Gin（认证、RBAC、CSRF、幂等、API）
            |
            v
Command Service -> domain_events（append-only + hash chain）
            |
            v
Projector -> 只读投影（users/employees/devices/accounts/...）
            |
            v
SQLite（WAL、外键、busy_timeout）
```

- `domain_events` 是事实来源；投影表只由 projector 写入，可随时重放恢复。
- 每个业务写命令要求 `expectedVersion` 和 `Idempotency-Key`，避免并发覆盖和重复提交。
- 定时巡检每 15 分钟运行一次，也支持管理员手动触发。

## 快速开始

要求：Go 1.27+、Node.js 22+。

```bash
# 1. 构建前端和单二进制
cd web
npm ci
npm run build
cd ..
make build

# 2. 初始化管理员（密码交互式输入，不出现在命令行参数中）
export AIAM_DB_PATH="$PWD/data/aiam.db"
./bin/aiam bootstrap-admin --username admin --display-name "Administrator"

# 3. 本地 HTTP 调试需关闭 Secure Cookie；生产环境必须使用 HTTPS
AIAM_ADDR=127.0.0.1:8080 AIAM_SECURE_COOKIE=false ./bin/aiam serve
```

打开 `http://127.0.0.1:8080`。开发前端可另开 `cd web && npm run dev`，Vite 会将 `/api` 代理到 `localhost:8080`。

## 一键演示

想直接查看完整界面和业务流程时，可运行：

```bash
make demo
# 等价于 ./scripts/demo.sh
```

脚本会构建前后端，每次运行都先备份已有的 `data/demo-aiam.db` 为 `data/demo-aiam.db.before-demo-reset-*`，再重新生成全新示例数据，并启动在 `http://127.0.0.1:8081`；不会使用或覆盖 `data/aiam.db`。演示数据包含员工、设备、共享/个人/闲置/重复/归档账号、月付/季付/年付账期、跨月付款历史、未分摊成本、续费提醒、已读/未读通知、入职待办和离职遗留风险。

首次运行会生成 `data/demo-credentials.txt`（权限 `600`），其中包含管理员和员工演示账号的随机密码；脚本不会在终端打印密码。可用以下变量调整默认值：

```bash
AIAM_DEMO_ADDR=127.0.0.1:8082 make demo
AIAM_DEMO_DB_PATH="$PWD/data/my-demo.db" make demo
```

## 常用命令

```bash
./bin/aiam migrate
./bin/aiam bootstrap-admin --username admin --display-name "Administrator"
./bin/aiam reset-password --username admin
./bin/aiam seed-demo
./bin/aiam rebuild-projections
./bin/aiam verify-audit
./bin/aiam backup --out /var/backups/aiam/aiam-$(date +%Y%m%d-%H%M%S).db
./bin/aiam restore --file /var/backups/aiam/aiam-YYYYMMDD-HHMMSS.db
```

恢复已有数据库需停止服务并显式传 `--force`。恢复后会自动执行迁移和审计校验。

## 配置

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `AIAM_ADDR` | `:8080` | 监听地址 |
| `AIAM_DB_PATH` | `data/aiam.db` | SQLite 文件路径 |
| `AIAM_SESSION_TTL` | `12h` | 登录会话时长 |
| `AIAM_SECURE_COOKIE` | `true` | 生产 HTTPS 保持开启；本地 HTTP 调试设为 `false` |
| `AIAM_STATIC_DIR` | 空 | 可选：开发时指定前端静态目录，默认使用内嵌产物 |

示例见 [.env.example](.env.example)，systemd 示例见 [deploy/aiam.service](deploy/aiam.service)。

## CSV 模板

管理员可在“系统管理 → 导入导出”下载对应 CSV 作为表头模板。

- `employees`：`employeeNo,fullName,department,position,hireDate,roleTemplateId,notes`
- `devices`：`assetTag,hostname,serialNumber,osName,notes`
- `accounts`：`tool,planName,accountIdentifier,ownerEmployeeId,payerEmployeeId,billingCycle,budgetMonthlyFen,startDate,renewalDate,credentialRef,notes`
- `payments`：`accountId,amountFen,paidOn,serviceStart,serviceEnd,note,receiptRef`

金额字段单位为**分**，日期格式为 `YYYY-MM-DD`。导入逐行执行并返回失败行号；同一批次重试使用同一 `Idempotency-Key` 不会重复创建。

## 测试与构建

```bash
make test       # Go 测试 + 前端 Vitest
make lint       # go vet + TypeScript 类型检查
make test-e2e   # Playwright（首次需 npx playwright install chromium）
make audit      # npm audit
make build      # 前端构建 + CGO_ENABLED=0 单二进制构建
```

CI 配置位于 [.github/workflows/ci.yml](.github/workflows/ci.yml)。

## 安全与备份说明

- AI 账号密码、验证码、API Key 不进入数据库、事件、日志或导出。
- 本地登录密码只存 Argon2id 哈希；会话令牌只存 SHA-256 哈希。
- CSV/JSON 导出不包含本地密码哈希、会话或 AI 账号密码；账号 CSV 不导出凭据引用。
- 完整 SQLite 备份包含本地密码哈希，必须限制文件权限并加密存储。
- 事件表有 append-only 触发器；`verify-audit` 可发现哈希链断裂或事件被改写。
- 生产环境建议使用 TLS 反向代理、只监听 `127.0.0.1`，并定期备份和演练恢复。

## 边界

当前版本是单公司、单进程、人民币、站内提醒的管理工具；不直连 AI 厂商、不自动续费或改密、不做真实用量采集、不支持多租户。闲置判断基于“无人分配”或“超过 60 天未确认使用”，不代表厂商真实用量。

更多内容见 [API 文档](docs/api.md) 和 [运维手册](docs/operations.md)。
