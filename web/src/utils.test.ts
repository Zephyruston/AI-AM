import { describe, expect, it } from 'vitest'
import { eventTypeLabel, formatMoney, notificationBody, notificationTypeLabel, resourceLabel, statusColor, statusLabel, taskTypeLabel } from './utils'

describe('formatMoney', () => {
  it('formats integer fen as CNY', () => {
    expect(formatMoney(12345)).toContain('123.45')
    expect(formatMoney(0)).toContain('0.00')
  })
})

describe('statusColor', () => {
  it('maps active and offboarded states', () => {
    expect(statusColor('active')).toBe('green')
    expect(statusColor('offboarded')).toBe('red')
    expect(statusColor('archived')).toBe('default')
  })
})

describe('statusLabel', () => {
  it('uses context-aware Chinese labels', () => {
    expect(statusLabel('active', 'account')).toBe('使用中')
    expect(statusLabel('active', 'employee')).toBe('在职')
    expect(statusLabel('active', 'user')).toBe('启用')
    expect(statusLabel('archived')).toBe('已归档')
    expect(statusLabel('in_progress', 'task')).toBe('进行中')
    expect(statusLabel('unknown')).toBe('未知')
  })
})

describe('notificationTypeLabel', () => {
  it('returns Chinese labels for notification types', () => {
    expect(notificationTypeLabel('renewal_due')).toBe('续费提醒')
    expect(notificationTypeLabel('account_flag')).toBe('账号异常')
  })
})

describe('notificationBody', () => {
  it('replaces legacy internal flag keys with readable Chinese', () => {
    expect(notificationBody('idle: idle:account-1', 'account_flag')).toBe('账号可能处于闲置状态，请确认使用情况。')
    expect(notificationBody('duplicate: duplicate:employee-tool:a|ChatGPT:account-1', 'account_flag')).toBe('检测到重复购买候选，请确认是否保留。')
    expect(notificationBody('offboarding_risk: offboarding:employee-1:account-1', 'account_flag')).toBe('离职员工仍关联此账号，请完成权限回收、登录关闭和共享账号改密。')
    expect(notificationBody('ChatGPT Team 账号暂无使用人，请确认是否继续保留。', 'account_flag')).toBe('ChatGPT Team 账号暂无使用人，请确认是否继续保留。')
    expect(notificationBody('续费日 2026-12-08', 'renewal_due')).toBe('续费日 2026-12-08')
  })
})

describe('eventTypeLabel', () => {
  it('returns Chinese labels for audit events', () => {
    expect(eventTypeLabel('AccountCreated')).toBe('创建账号')
    expect(eventTypeLabel('PaymentRecorded')).toBe('记录付款')
  })
})

describe('resourceLabel', () => {
  it('returns Chinese labels for import and export resources', () => {
    expect(resourceLabel('employees')).toBe('员工')
    expect(resourceLabel('accounts')).toBe('AI 账号')
  })
})

describe('taskTypeLabel', () => {
  it('returns Chinese labels for lifecycle task types', () => {
    expect(taskTypeLabel('rotate_shared_credential')).toBe('共享账号改密')
    expect(taskTypeLabel('revoke_assignment')).toBe('回收账号权限')
  })
})
