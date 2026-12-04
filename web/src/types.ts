export interface Principal {
  sessionId?: string
  userId: string
  username: string
  displayName: string
  role: 'admin' | 'employee'
  employeeId?: string
}

export interface Employee {
  id: string
  employeeNo: string
  fullName: string
  department: string
  position: string
  status: 'active' | 'offboarded'
  hireDate?: string
  leaveDate?: string
  userId?: string
  roleTemplateId?: string
  notes: string
  createdAt: string
  updatedAt: string
  version: number
}

export interface Device {
  id: string
  assetTag: string
  hostname: string
  serialNumber: string
  osName: string
  status: 'active' | 'retired'
  assignedEmployeeId?: string
  assignedAt?: string
  retiredAt?: string
  notes: string
  createdAt: string
  updatedAt: string
  version: number
}

export interface Account {
  id: string
  tool: string
  planName: string
  accountIdentifier: string
  ownerEmployeeId?: string
  payerEmployeeId?: string
  billingCycle: 'monthly' | 'quarterly' | 'yearly'
  budgetMonthlyFen: number
  startDate?: string
  renewalDate?: string
  status: 'active' | 'archived'
  credentialRef?: string
  lastUsageConfirmedAt?: string
  notes: string
  createdAt: string
  updatedAt: string
  archivedAt?: string
  version: number
}

export interface Assignment {
  id: string
  accountId: string
  employeeId: string
  employeeName: string
  validFrom: string
  validTo?: string
  note: string
  createdAt: string
  version: number
}

export interface DeviceLogin {
  id: string
  accountId: string
  deviceId: string
  assetTag: string
  hostname: string
  employeeId: string
  employeeName: string
  loggedInAt: string
  loggedOutAt?: string
  lastSeenAt?: string
  note: string
  createdAt: string
  version: number
}

export interface CostAllocation {
  employeeId: string
  employeeName?: string
  amountFen: number
  isOverride: boolean
  note: string
}

export interface Payment {
  id: string
  accountId: string
  tool?: string
  amountFen: number
  paidOn: string
  serviceStart?: string
  serviceEnd?: string
  status: 'paid' | 'voided'
  note: string
  receiptRef?: string
  allocations: CostAllocation[]
  createdAt: string
  updatedAt: string
  version: number
}

export interface AccountDetail {
  account: Account
  assignments: Assignment[]
  deviceLogins: DeviceLogin[]
  payments: Payment[]
  coUserCount?: number
}

export interface AuditEvent {
  seq: number
  eventId: string
  aggregateType: string
  aggregateId: string
  aggregateVersion: number
  eventType: string
  actorUserId?: string
  actorName: string
  occurredAt: string
  payload: Record<string, unknown>
  eventHash: string
}

export interface RoleTemplateItem {
  id: string
  tool: string
  planName: string
  strategy: string
  taskTitle: string
  instructions: string
  sortOrder: number
}

export interface RoleTemplate {
  id: string
  name: string
  description: string
  isActive: boolean
  items: RoleTemplateItem[]
  createdAt: string
  updatedAt: string
  version: number
}

export interface LifecycleTask {
  id: string
  employeeId: string
  employeeName: string
  accountId?: string
  cycle: 'onboarding' | 'offboarding'
  taskType: string
  title: string
  instructions: string
  assigneeUserId?: string
  assigneeName?: string
  dueDate?: string
  status: 'open' | 'in_progress' | 'completed' | 'cancelled'
  completionNote: string
  completedAt?: string
  createdAt: string
  updatedAt: string
  version: number
}

export interface Notification {
  id: string
  userId: string
  type: string
  title: string
  body: string
  link: string
  dedupeKey: string
  readAt?: string
  createdAt: string
}

export interface RenewalItem {
  accountId: string
  tool: string
  planName: string
  renewalDate: string
  daysUntil: number
}

export interface IdleAccountItem {
  accountId: string
  tool: string
  planName: string
  reason: string
  lastUsageConfirmedAt?: string
}

export interface DuplicateCandidate {
  key: string
  accountIds: string[]
  employeeIds: string[]
  reason: string
}

export interface OffboardingRisk {
  employeeId: string
  employeeName: string
  activeAssignments: number
  activeDeviceLogins: number
  pendingCredentialTasks: number
  accountIds: string[]
}

export interface Dashboard {
  activeAccounts: number
  activeEmployees: number
  pendingTasks: number
  upcomingRenewals: RenewalItem[]
  idleAccounts: IdleAccountItem[]
  duplicateCandidates: DuplicateCandidate[]
  offboardingRisks: OffboardingRisk[]
}

export interface ReportRow {
  key: string
  label: string
  budgetFen: number
  actualFen: number
}

export interface MonthlyReport {
  month: string
  totalBudgetFen: number
  totalActualFen: number
  unallocatedActualFen: number
  byPerson: ReportRow[]
  byTool: ReportRow[]
}

export interface AppUser {
  id: string
  username: string
  displayName: string
  role: 'admin' | 'employee'
  status: 'active' | 'disabled'
  employeeId?: string
  passwordChangedAt?: string
  createdAt: string
  updatedAt: string
  version: number
}

export interface ImportResult {
  resource: string
  imported: number
  errors: Array<{ row: number; message: string }>
}
