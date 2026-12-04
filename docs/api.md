# AI-AM API 文档

## 基本约定

- 前缀：`/api/v1`
- 格式：JSON；时间使用 RFC3339 UTC；金额使用人民币整数分。
- 认证：本地账号登录后写入 `aiam_session` HttpOnly Cookie。
- 写请求：除登录外，业务写命令必须带 `Idempotency-Key`（1-128 字符）和 `X-CSRF-Token`。
- 并发控制：写命令 body 携带 `expectedVersion`；版本冲突返回 409。
- 分页：列表接口使用 `limit`、`offset`。
- 错误格式：

```json
{
  "error": {
    "code": "version_conflict",
    "message": "数据已被其他人修改，请刷新后重试"
  }
}
```

## 认证

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/auth/login` | `username`、`password`；返回 principal、csrfToken、expiresAt |
| GET | `/auth/me` | 当前登录用户 |
| GET | `/auth/csrf` | 轮换并返回 CSRF Token |
| POST | `/auth/logout` | 注销会话 |

## 账号与使用关系

| 方法 | 路径 | 权限 |
|---|---|---|
| GET | `/accounts` | 登录；员工只返回有效分配账号 |
| GET | `/accounts/:id` | 登录；按账号级权限过滤 |
| POST | `/accounts` | 管理员 |
| PATCH | `/accounts/:id` | 管理员 |
| POST | `/accounts/:id/archive` | 管理员 |
| POST | `/accounts/:id/assignments` | 管理员 |
| POST | `/accounts/:id/assignments/:assignmentId/revoke` | 管理员 |
| POST | `/accounts/:id/device-logins` | 管理员 |
| POST | `/accounts/:id/device-logins/:loginId/close` | 管理员 |
| POST | `/accounts/:id/confirm-use` | 管理员 |
| POST | `/accounts/:id/duplicate-dismissals` | 管理员 |
| POST | `/accounts/:id/budget-allocations` | 管理员 |

## 主数据

| 方法 | 路径 | 权限 |
|---|---|---|
| GET/POST | `/admin/employees` | 管理员 |
| GET/PATCH | `/admin/employees/:id` | 管理员 |
| POST | `/admin/employees/:id/offboard` | 管理员 |
| POST | `/admin/employees/:id/onboarding` | 管理员 |
| GET/POST | `/admin/devices` | 管理员 |
| GET | `/admin/devices/:id` | 管理员 |
| POST | `/admin/devices/:id/assign` | 管理员 |
| POST | `/admin/devices/:id/retire` | 管理员 |
| GET/POST | `/admin/users` | 管理员 |
| GET/PATCH | `/admin/users/:id` | 管理员 |

## 费用与报表

| 方法 | 路径 | 权限 |
|---|---|---|
| GET/POST | `/admin/payments` | 管理员 |
| POST | `/admin/payments/:id/void` | 管理员 |
| POST | `/admin/payments/:id/allocations` | 管理员 |
| GET | `/admin/reports/monthly?month=YYYY-MM` | 管理员 |

## 入离职、提醒与看板

| 方法 | 路径 | 权限 |
|---|---|---|
| GET/POST | `/admin/role-templates` | 管理员 |
| GET/PATCH | `/admin/role-templates/:id` | 管理员 |
| GET | `/admin/lifecycle-tasks` | 管理员 |
| POST | `/admin/lifecycle-tasks/:id/assign` | 管理员 |
| POST | `/admin/lifecycle-tasks/:id/status` | 管理员或任务负责人 |
| GET | `/admin/dashboard` | 管理员 |
| GET | `/admin/renewals` | 管理员 |
| GET | `/admin/idle-accounts` | 管理员 |
| GET | `/admin/duplicate-candidates` | 管理员 |
| GET | `/admin/offboarding-risks` | 管理员 |
| POST | `/admin/rules/run` | 管理员 |
| GET | `/me/tasks` | 登录 |
| GET | `/me/notifications` | 登录 |
| POST | `/me/notifications/:id/read` | 登录 |

## 导入导出与审计

| 方法 | 路径 | 权限 |
|---|---|---|
| POST | `/admin/imports/:resource` | 管理员；multipart 字段 `file` |
| GET | `/admin/exports/:resource` | 管理员；CSV |
| GET | `/admin/exports/backup` | 管理员；JSON |
| GET | `/admin/audit-events` | 管理员；支持 `accountId`、`actorUserId`、`eventType`、`limit`、`offset` |

导入资源：`employees`、`devices`、`accounts`、`payments`。导出资源 additionally 支持 `tasks`、`audit`。

## 事件类型

账号、人员、设备、付款、任务、通知和认证变更均追加到 `domain_events`。主要事件包括：

- `AccountCreated`、`AccountUpdated`、`AccountArchived`
- `AssignmentGranted`、`AssignmentRevoked`
- `DeviceLoginRecorded`、`DeviceLoginClosed`
- `PaymentRecorded`、`PaymentVoided`、`PaymentAllocationOverridden`
- `BudgetAllocationOverridden`、`UsageConfirmed`、`DuplicateDismissed`
- `EmployeeCreated`、`EmployeeUpdated`、`EmployeeOffboarded`
- `RoleTemplateCreated`、`RoleTemplateUpdated`
- `LifecycleTasksGenerated`、`TaskAssigned`、`TaskStatusChanged`
- `NotificationIssued`、`NotificationRead`
- `AccountFlagRaised`、`AccountFlagResolved`
- `UserCreated`、`UserUpdated`、`PasswordChanged`、`LoginSucceeded`、`LoginFailed`

事件 envelope 示例：

```json
{
  "seq": 12,
  "eventId": "uuid",
  "aggregateType": "account",
  "aggregateId": "uuid",
  "aggregateVersion": 2,
  "eventType": "AssignmentGranted",
  "actorUserId": "uuid",
  "occurredAt": "2026-12-04T10:00:00Z",
  "payload": { "employeeId": "uuid", "validFrom": "2026-12-04" }
}
```
