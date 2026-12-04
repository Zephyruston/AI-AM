import { Button, Card, Empty, Table, type TableColumnsType } from 'antd'
import { BarChartOutlined, LockOutlined, ClockCircleOutlined, WarningOutlined } from '@ant-design/icons'
import { useQuery } from '@tanstack/react-query'
import { Link, useNavigate } from 'react-router-dom'
import dayjs from 'dayjs'
import { api } from '../api'
import { useAuth } from '../auth'
import MetricCard from '../components/MetricCard'
import PageHeader from '../components/PageHeader'
import StatusTag from '../components/StatusTag'
import ToolBadge from '../components/ToolBadge'
import type { Account, Dashboard, LifecycleTask, MonthlyReport, Notification, RenewalItem } from '../types'
import { formatDate, formatMoney } from '../utils'

function daysLabel(days: number) {
  const tone = days <= 7 ? 'urgent' : days <= 14 ? 'soon' : ''
  return <span className={`due ${tone}`}>{days} 天</span>
}

export default function DashboardPage() {
  const { principal } = useAuth()
  const navigate = useNavigate()
  const month = dayjs().format('YYYY-MM')
  const admin = principal?.role === 'admin'
  const dashboard = useQuery<Dashboard>({
    queryKey: ['dashboard'],
    queryFn: async () => (await api.get('/admin/dashboard')).data.dashboard,
    enabled: admin,
  })
  const report = useQuery<MonthlyReport>({
    queryKey: ['monthly-report', month],
    queryFn: async () => (await api.get(`/admin/reports/monthly?month=${month}`)).data.report,
    enabled: admin,
  })
  const accounts = useQuery<Account[]>({
    queryKey: ['accounts'],
    queryFn: async () => (await api.get('/accounts')).data.items || [],
    enabled: !admin,
  })
  const tasks = useQuery<LifecycleTask[]>({
    queryKey: ['my-tasks'],
    queryFn: async () => (await api.get('/me/tasks')).data.items || [],
    enabled: !admin,
  })
  const notifications = useQuery<Notification[]>({
    queryKey: ['my-notifications'],
    queryFn: async () => (await api.get('/me/notifications')).data.items || [],
    enabled: !admin,
  })

  if (!admin) {
    const accountItems = accounts.data || []
    const taskItems = tasks.data || []
    const unread = (notifications.data || []).filter((item) => !item.readAt).length
    return (
      <>
        <PageHeader title={`你好，${principal?.displayName || principal?.username}`} subtitle="这里只展示你有权使用的账号和与你有关的待办。" />
        <div className="page-body">
          <div className="metric-grid metric-grid-3">
            <MetricCard title="我的 AI 账号" value={accountItems.length} suffix="个" note="只统计当前有效使用" />
            <MetricCard title="我的待办" value={taskItems.filter((item) => item.status !== 'completed' && item.status !== 'cancelled').length} suffix="项" note="入离职交接与开通任务" />
            <MetricCard title="未读通知" value={unread} suffix="条" note={<><Link to="/notifications">查看通知</Link></>} />
          </div>
          <Card
            title="我的账号"
            extra={<Link className="card-link" to="/accounts">全部账号 →</Link>}
          >
            <Table
              rowKey="id"
              dataSource={accountItems}
              pagination={false}
              scroll={{ x: 620 }}
              locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无可用账号" /> }}
              columns={[
                {
                  title: '工具 / 套餐',
                  render: (_, item) => (
                    <div className="tool-cell">
                      <ToolBadge tool={item.tool} size="sm" />
                      <div className="tool-cell-text"><b>{item.tool}</b><span>{item.planName || '未填写套餐'}</span></div>
                    </div>
                  ),
                },
                { title: '账号', dataIndex: 'accountIdentifier' },
                { title: '续费日', dataIndex: 'renewalDate', render: formatDate },
                { title: '状态', dataIndex: 'status', render: (value: string) => <StatusTag status={value} kind="account" /> },
                { title: '', width: 72, render: (_, item) => <Link className="row-link" to={`/accounts/${item.id}`}>详情</Link> },
              ]}
            />
          </Card>
          <Card
            title="我的待办"
            extra={<Link className="card-link" to="/notifications">查看通知 →</Link>}
          >
            {taskItems.length ? (
              <div className="simple-list">
                {taskItems.map((item) => (
                  <div className="simple-row" key={item.id}>
                    <div className="simple-main">
                      <b>{item.title}</b>
                      <span>{item.employeeName} · 截止 {formatDate(item.dueDate)}</span>
                    </div>
                    <StatusTag status={item.status} kind="task" />
                  </div>
                ))}
              </div>
            ) : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无待办" />}
          </Card>
        </div>
      </>
    )
  }

  const data = dashboard.data
  const budget = report.data?.totalBudgetFen || 0
  const actual = report.data?.totalActualFen || 0
  const scale = Math.max(budget, actual, 1)
  const budgetPos = budget > 0 ? Math.min((budget / scale) * 100, 100) : 0
  const actualPos = Math.min((actual / scale) * 100, 100)
  const over = actual > budget ? actual - budget : 0
  const usage = budget > 0 ? Math.round((actual / budget) * 100) : (actual > 0 ? 100 : 0)
  const renewals = (data?.upcomingRenewals || []) as RenewalItem[]
  const idleCount = data?.idleAccounts?.length || 0
  const duplicateCount = data?.duplicateCandidates?.length || 0
  const offboardingCount = data?.offboardingRisks?.length || 0
  const riskTotal = idleCount + duplicateCount + offboardingCount
  const toolMix = (report.data?.byTool || []).slice(0, 3)
  const maxToolActual = Math.max(...toolMix.map((item) => item.actualFen), 1)
  const nextRenewalDays = renewals.length ? Math.min(...renewals.map((item) => item.daysUntil)) : null

  const renewalColumns: TableColumnsType<RenewalItem> = [
    {
      title: '工具 / 套餐',
      render: (_, item) => (
        <div className="tool-cell">
          <ToolBadge tool={item.tool} size="sm" />
          <div className="tool-cell-text"><b>{item.tool}</b><span>{item.planName || '未填写套餐'}</span></div>
        </div>
      ),
    },
    { title: '续费日', dataIndex: 'renewalDate', className: 'nowrap', render: formatDate },
    { title: '剩余', dataIndex: 'daysUntil', render: (value: number) => daysLabel(value) },
    { title: '', width: 64, render: (_, item) => <Link className="row-link" to={`/accounts/${item.accountId}`}>详情</Link> },
  ]

  return (
    <>
      <PageHeader
        title="仪表盘"
        subtitle="账号、费用、续费和入离职风险一屏掌握。"
        extra={(
          <>
            <Button icon={<BarChartOutlined />} onClick={() => navigate('/reports')}>查看报表</Button>
            <Button type="primary" onClick={() => navigate('/accounts')}>进入账号台账</Button>
          </>
        )}
      />
      <div className="page-body">
        <div className="metric-grid">
          <MetricCard
            title="活跃账号"
            value={data?.activeAccounts || 0}
            suffix="个"
            note={<>在职员工 <b>{data?.activeEmployees || 0}</b> 人 · 覆盖全公司</>}
          />
          <MetricCard
            title="本月实际支出"
            value={formatMoney(actual)}
            note={<><span className={`delta ${usage > 100 ? 'warn' : 'neutral'}`}>预算使用 {usage}%</span> {dayjs(report.data?.month || month).format('YYYY 年 M 月')}</>}
          />
          <MetricCard
            title="月度预算"
            value={formatMoney(budget)}
            note={over > 0 ? <>已超支 <span className="text-danger">{formatMoney(over)}</span></> : <>预算内 · 剩余 {formatMoney(Math.max(budget - actual, 0))}</>}
          />
          <MetricCard
            title="30 天内续费"
            value={renewals.length}
            suffix="个"
            note={nextRenewalDays === null ? '近期暂无续费' : <>最近 <span className={nextRenewalDays <= 7 ? 'text-danger' : 'text-warning'}>{nextRenewalDays} 天</span>到期 · 建议提前确认使用人</>}
          />
        </div>

        <div className="dashboard-grid">
          <div className="dashboard-stack">
            <Card
              title={<div>本月预算执行<p className="card-title-note">按账号预算汇总，共享账号费用默认均摊给使用人。</p></div>}
              extra={<Link className="card-link" to="/reports">费用报表 →</Link>}
            >
              <div className="budget-top">
                <div className="big-money">{formatMoney(actual)}<small>实际支出</small></div>
                <span className={`budget-pill${over > 0 ? '' : ' ok'}`}>{over > 0 ? `超出预算 ${formatMoney(over)}` : '预算内'}</span>
              </div>
              <div className="budget-bar-wrap">
                <div className="budget-bar">
                  <span className="budget-fill" style={{ width: `${over > 0 ? budgetPos : actualPos}%` }} />
                  {over > 0 ? <span className="budget-over" style={{ width: `${Math.max(actualPos - budgetPos, 2)}%` }} /> : null}
                </div>
                <span className="budget-marker" style={{ left: `${budgetPos}%` }} />
              </div>
              <div className="budget-meta">
                <span>预算线 <b>{formatMoney(budget)}</b></span>
                <span>已使用 <b>{usage}%</b>{report.data?.unallocatedActualFen ? <> · 未分摊 <b>{formatMoney(report.data.unallocatedActualFen)}</b></> : null}</span>
              </div>
              {toolMix.length ? (
                <div className="mix-grid">
                  {toolMix.map((item, index) => (
                    <div className="mix-item" key={item.key}>
                      <div className="mix-top">
                        <b>{item.label}</b>
                        <span>{formatMoney(item.actualFen)} · {actual ? Math.round((item.actualFen / actual) * 100) : 0}%</span>
                      </div>
                      <div className="mini-bar"><i className={index === 1 ? 'b' : index === 2 ? 'c' : ''} style={{ width: `${Math.max((item.actualFen / maxToolActual) * 100, 3)}%` }} /></div>
                    </div>
                  ))}
                </div>
              ) : null}
            </Card>

            <Card
              title={<div>30 天内续费<p className="card-title-note">按到期时间排序，提前确认使用人再付款。</p></div>}
              extra={<Link className="card-link" to="/accounts">全部账号 →</Link>}
            >
              <Table
                rowKey="accountId"
                dataSource={renewals}
                pagination={false}
                scroll={{ x: 640 }}
                locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="30 天内暂无续费" /> }}
                columns={renewalColumns}
              />
            </Card>
          </div>

          <div className="dashboard-stack">
            <Card
              title={<div>风险与异常<p className="card-title-note">系统每 15 分钟巡检一次</p></div>}
              extra={<span className="status-pill muted">共 {riskTotal} 项</span>}
            >
              <div className="risk-list">
                <div className="risk-row">
                  <span className="risk-ic warn"><ClockCircleOutlined /></span>
                  <div className="risk-main">
                    <div className="risk-title">闲置账号 {idleCount}</div>
                    <div className="risk-desc">没有有效使用人，或超过 60 天未确认使用。</div>
                  </div>
                </div>
                <div className="risk-row">
                  <span className="risk-ic danger"><WarningOutlined /></span>
                  <div className="risk-main">
                    <div className="risk-title">重复购买候选 {duplicateCount}</div>
                    <div className="risk-desc">同一员工在同一工具下有多个有效账号。</div>
                  </div>
                </div>
                <div className="risk-row">
                  <span className="risk-ic danger"><WarningOutlined /></span>
                  <div className="risk-main">
                    <div className="risk-title">离职遗留风险 {offboardingCount}</div>
                    <div className="risk-desc">离职员工仍有关联账号、登录或未完成的改密任务。</div>
                  </div>
                </div>
              </div>
            </Card>

            <Card title="安全与审计">
              <div className="risk-list">
                <div className="risk-row">
                  <span className="risk-ic info"><LockOutlined /></span>
                  <div className="risk-main">
                    <div className="risk-title">不保存 AI 密码</div>
                    <div className="risk-desc">账号密码只保留在密码管理器，系统仅记录条目引用。</div>
                  </div>
                </div>
                <div className="risk-row">
                  <span className="risk-ic warn"><ClockCircleOutlined /></span>
                  <div className="risk-main">
                    <div className="risk-title">操作留痕</div>
                    <div className="risk-desc">所有业务变更都会记录，可校验、可追溯。</div>
                  </div>
                </div>
              </div>
            </Card>
          </div>
        </div>
      </div>
    </>
  )
}
