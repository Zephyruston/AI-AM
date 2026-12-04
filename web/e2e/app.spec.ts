import { expect, test, type Page } from '@playwright/test'

const employeePrincipal = {
  userId: 'user-alice',
  username: 'alice',
  displayName: 'Alice',
  role: 'employee',
  employeeId: 'employee-alice',
}

async function mockUnauthenticated(page: Page) {
  await page.route('**/api/v1/auth/me', (route) =>
    route.fulfill({ status: 401, contentType: 'application/json', body: JSON.stringify({ error: { code: 'unauthorized', message: '请先登录' } }) }),
  )
}

async function mockLogin(page: Page, principal: { userId: string; username: string; displayName: string; role: string; employeeId?: string }) {
  await page.route('**/api/v1/auth/login', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ principal, csrfToken: 'csrf-test-token', expiresAt: new Date(Date.now() + 3_600_000).toISOString() }),
    }),
  )
  await page.route('**/api/v1/auth/csrf', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ csrfToken: 'csrf-test-token' }) }),
  )
}

test('employee can login and only sees assigned accounts', async ({ page }) => {
  await mockUnauthenticated(page)
  await mockLogin(page, employeePrincipal)
  await page.route('**/api/v1/accounts', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        items: [{
          id: 'account-1',
          tool: 'ChatGPT',
          planName: 'Team',
          accountIdentifier: 't***@example.com',
          billingCycle: 'quarterly',
          budgetMonthlyFen: 0,
          status: 'active',
          notes: '',
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString(),
          version: 1,
        }],
      }),
    }),
  )
  await page.route('**/api/v1/me/tasks', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ items: [] }) }))
  await page.route('**/api/v1/me/notifications', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        items: [{
          id: 'notification-1',
          userId: 'user-alice',
          type: 'account_flag',
          title: '账号异常提醒',
          body: 'idle: idle:account-1',
          link: '/accounts/account-1',
          dedupeKey: 'flag:idle:account-1',
          createdAt: new Date().toISOString(),
        }],
      }),
    }),
  )

  await page.goto('/login')
  await page.getByPlaceholder('用户名').fill('alice')
  await page.getByPlaceholder('密码').fill('alice-password-123')
  await page.getByRole('button', { name: /登\s*录/ }).click()

  await expect(page).toHaveURL(/\/$/)
  await expect(page.getByText('你好，Alice')).toBeVisible()
  await expect(page.getByText('ChatGPT')).toBeVisible()
  await expect(page.getByText('t***@example.com')).toBeVisible()
  await expect(page.getByText('系统管理')).toHaveCount(0)
  await page.screenshot({ path: 'test-results/employee-dashboard.png', fullPage: true })
  await page.getByRole('link', { name: '全部账号' }).click()
  await expect(page).toHaveURL(/\/accounts$/)
  await expect(page.getByText('季付')).toBeVisible()
  await expect(page.getByText('使用中')).toBeVisible()
  await expect(page.getByText('active', { exact: true })).toHaveCount(0)
  await page.screenshot({ path: 'test-results/employee-accounts.png', fullPage: true })
  await page.getByRole('menuitem', { name: /站内通知/ }).click()
  await expect(page).toHaveURL(/\/notifications$/)
  await expect(page.getByText('账号可能处于闲置状态，请确认使用情况。')).toBeVisible()
  await expect(page.getByText('idle: idle:account-1', { exact: true })).toHaveCount(0)
  await page.screenshot({ path: 'test-results/employee-notifications.png', fullPage: true })
})

test('admin sees dashboard metrics and risk panels', async ({ page }) => {
  await mockUnauthenticated(page)
  await mockLogin(page, { ...employeePrincipal, userId: 'user-admin', username: 'admin', displayName: 'Administrator', role: 'admin', employeeId: undefined })
  await page.route('**/api/v1/admin/dashboard', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        dashboard: {
          activeAccounts: 3,
          activeEmployees: 2,
          pendingTasks: 1,
          upcomingRenewals: null,
          idleAccounts: null,
          duplicateCandidates: null,
          offboardingRisks: null,
        },
      }),
    }),
  )
  await page.route('**/api/v1/admin/reports/monthly**', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        report: { month: '2026-12', totalBudgetFen: 10000, totalActualFen: 5000, unallocatedActualFen: 0, byPerson: [], byTool: [] },
      }),
    }),
  )
  await page.route('**/api/v1/accounts', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ items: [] }) }))
  await page.route('**/api/v1/me/notifications', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ items: null }) }))

  await page.goto('/login')
  await page.getByPlaceholder('用户名').fill('admin')
  await page.getByPlaceholder('密码').fill('admin-password-123')
  await page.getByRole('button', { name: /登\s*录/ }).click()

  await expect(page).toHaveURL(/\/$/)
  await expect(page.getByText('活跃账号')).toBeVisible()
  await expect(page.locator('.ant-statistic').filter({ hasText: '活跃账号' }).getByText('3', { exact: true })).toBeVisible()
  await expect(page.getByText('闲置账号 0')).toBeVisible()
  await expect(page.getByText('系统管理')).toBeVisible()
  await page.screenshot({ path: 'test-results/admin-dashboard.png', fullPage: true })
})

test('admin sees employee names instead of ids on account detail', async ({ page }) => {
  await mockUnauthenticated(page)
  await mockLogin(page, { ...employeePrincipal, userId: 'user-admin', username: 'admin', displayName: 'Administrator', role: 'admin', employeeId: undefined })
  const account = {
    id: 'account-1',
    tool: 'GitHub Copilot',
    planName: 'Business',
    accountIdentifier: 'demo-copilot@example.com',
    ownerEmployeeId: 'employee-chen',
    payerEmployeeId: 'employee-wang',
    billingCycle: 'quarterly',
    budgetMonthlyFen: 10000,
    status: 'active',
    credentialRef: 'demo-vault/copilot',
    notes: '',
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString(),
    version: 1,
  }
  await page.route('**/api/v1/admin/dashboard', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ dashboard: { activeAccounts: 1, activeEmployees: 2, pendingTasks: 0, upcomingRenewals: [], idleAccounts: [], duplicateCandidates: [], offboardingRisks: [] } }),
    }),
  )
  await page.route('**/api/v1/admin/reports/monthly**', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ report: { month: '2026-12', totalBudgetFen: 10000, totalActualFen: 0, unallocatedActualFen: 0, byPerson: [], byTool: [] } }),
    }),
  )
  await page.route('**/api/v1/accounts', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ items: [account] }) }))
  await page.route('**/api/v1/accounts/account-1', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ detail: { account, assignments: [], deviceLogins: [], payments: [] } }),
    }),
  )
  await page.route('**/api/v1/admin/employees', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ items: [
        { id: 'employee-chen', fullName: '陈宇', status: 'active' },
        { id: 'employee-wang', fullName: '王敏', status: 'active' },
      ] }),
    }),
  )
  await page.route('**/api/v1/admin/devices', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ items: [] }) }))
  await page.route('**/api/v1/admin/audit-events**', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ items: [] }) }))
  await page.route('**/api/v1/me/notifications', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ items: [] }) }))

  await page.goto('/login')
  await page.getByPlaceholder('用户名').fill('admin')
  await page.getByPlaceholder('密码').fill('admin-password-123')
  await page.getByRole('button', { name: /登\s*录/ }).click()
  await expect(page).toHaveURL(/\/$/)
  await page.getByRole('menuitem', { name: /AI 账号/ }).click()
  await page.getByRole('link', { name: '详情' }).click()

  await expect(page).toHaveURL(/\/accounts\/account-1$/)
  await expect(page.getByText('陈宇', { exact: true })).toBeVisible()
  await expect(page.getByText('王敏', { exact: true })).toBeVisible()
  await expect(page.getByText('employee-chen', { exact: true })).toHaveCount(0)
  await expect(page.getByText('employee-wang', { exact: true })).toHaveCount(0)
  await page.screenshot({ path: 'test-results/admin-account-detail.png', fullPage: true })
})
