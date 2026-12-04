export function formatMoney(fen: number): string {
  return new Intl.NumberFormat('zh-CN', {
    style: 'currency',
    currency: 'CNY',
    minimumFractionDigits: 2,
  }).format((fen || 0) / 100)
}

export function formatDate(value?: string): string {
  if (!value) return '-'
  if (/^\d{4}-\d{2}-\d{2}$/.test(value)) return value
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleDateString('zh-CN')
}

export function formatDateTime(value?: string): string {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString('zh-CN')
}

export function statusColor(status: string): string {
  switch (status) {
    case 'active':
    case 'paid':
    case 'completed':
      return 'green'
    case 'archived':
    case 'retired':
    case 'disabled':
    case 'cancelled':
      return 'default'
    case 'offboarded':
    case 'voided':
      return 'red'
    case 'in_progress':
      return 'blue'
    case 'open':
      return 'orange'
    default:
      return 'default'
  }
}

export type StatusKind = 'account' | 'employee' | 'device' | 'payment' | 'task' | 'user'

export function statusLabel(status: string, kind?: StatusKind): string {
  if (status === 'active') {
    if (kind === 'employee') return '在职'
    if (kind === 'account' || kind === 'device') return '使用中'
    if (kind === 'user') return '启用'
    return '正常'
  }
  const labels: Record<string, string> = {
    archived: '已归档',
    offboarded: '已离职',
    retired: '已退役',
    disabled: '已禁用',
    paid: '已支付',
    voided: '已作废',
    open: '待处理',
    in_progress: '进行中',
    completed: '已完成',
    cancelled: '已取消',
    resolved: '已解决',
  }
  return labels[status] || '未知'
}

export function notificationTypeLabel(type: string): string {
  const labels: Record<string, string> = {
    renewal_due: '续费提醒',
    account_flag: '账号异常',
  }
  return labels[type] || '通知'
}

export function notificationBody(body: string, type: string): string {
  if (type !== 'account_flag') return body
  if (body.startsWith('offboarding_risk:')) return '离职员工仍关联此账号，请完成权限回收、登录关闭和共享账号改密。'
  if (body.startsWith('duplicate:')) return '检测到重复购买候选，请确认是否保留。'
  if (body.startsWith('idle:')) return '账号可能处于闲置状态，请确认使用情况。'
  return body
}

export function eventTypeLabel(type: string): string {
  const labels: Record<string, string> = {
    AccountCreated: '创建账号',
    AccountUpdated: '更新账号',
    AccountArchived: '归档账号',
    AssignmentGranted: '分配使用人',
    AssignmentRevoked: '撤销使用人',
    DeviceLoginRecorded: '登记登录',
    DeviceLoginClosed: '关闭登录',
    PaymentRecorded: '记录付款',
    PaymentVoided: '作废付款',
    PaymentAllocationOverridden: '调整付款分摊',
    BudgetAllocationOverridden: '调整预算分摊',
    UsageConfirmed: '确认使用',
    DuplicateDismissed: '标记非重复',
    EmployeeCreated: '新建员工',
    EmployeeUpdated: '更新员工',
    EmployeeOffboarded: '办理离职',
    DeviceCreated: '新建设备',
    DeviceAssigned: '分配设备',
    DeviceRetired: '退役设备',
    LifecycleTasksGenerated: '生成入离职待办',
    TaskAssigned: '改派待办',
    TaskStatusChanged: '更新待办状态',
    NotificationIssued: '发出通知',
    NotificationRead: '阅读通知',
    AccountFlagRaised: '标记账号异常',
    AccountFlagResolved: '解除账号异常',
    UserCreated: '新建用户',
    UserUpdated: '更新用户',
    UserDisabled: '禁用用户',
    PasswordChanged: '修改密码',
    LoginSucceeded: '登录成功',
    LoginFailed: '登录失败',
  }
  return labels[type] || '其他操作'
}

export function resourceLabel(resource: string): string {
  const labels: Record<string, string> = {
    employees: '员工',
    devices: '电脑设备',
    accounts: 'AI 账号',
    payments: '付款记录',
    tasks: '入离职待办',
    audit: '操作记录',
  }
  return labels[resource] || '其他'
}

export function cycleLabel(cycle: string): string {
  return cycle === 'onboarding' ? '入职' : cycle === 'offboarding' ? '离职' : '其他'
}

export function taskTypeLabel(type: string): string {
  const labels: Record<string, string> = {
    provision_account: '开通账号',
    revoke_assignment: '回收账号权限',
    close_device_login: '关闭账号登录',
    return_device: '回收电脑',
    rotate_shared_credential: '共享账号改密',
    decide_account_disposition: '确认账号去向',
  }
  return labels[type] || '其他待办'
}
