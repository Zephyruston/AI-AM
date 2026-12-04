import { Alert, Card, Col, Empty, List, Row, Space, Statistic, Table, Tag, Typography } from 'antd'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { api } from '../api'
import { useAuth } from '../auth'
import PageHeader from '../components/PageHeader'
import StatusTag from '../components/StatusTag'
import type { Account, Dashboard, LifecycleTask, MonthlyReport, Notification } from '../types'
import { formatDate, formatMoney } from '../utils'

export default function DashboardPage() {
  const { principal } = useAuth()
  const month = new Date().toISOString().slice(0, 7)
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
    queryFn: async () => (await api.get('/accounts')).data.items,
  })
  const tasks = useQuery<LifecycleTask[]>({
    queryKey: ['my-tasks'],
    queryFn: async () => (await api.get('/me/tasks')).data.items,
    enabled: !admin,
  })
  const notifications = useQuery<Notification[]>({
    queryKey: ['my-notifications'],
    queryFn: async () => (await api.get('/me/notifications')).data.items,
    enabled: !admin,
  })

  if (admin) {
    const data = dashboard.data
    return (
      <>
        <PageHeader title="仪表盘" subtitle="账号、费用、续费和入离职风险一屏掌握。" />
        <Row gutter={[16, 16]}>
          <Col xs={12} md={6}><Card><Statistic title="活跃账号" value={data?.activeAccounts || 0} /></Card></Col>
          <Col xs={12} md={6}><Card><Statistic title="在职员工" value={data?.activeEmployees || 0} /></Card></Col>
          <Col xs={12} md={6}><Card><Statistic title="待处理任务" value={data?.pendingTasks || 0} /></Card></Col>
          <Col xs={12} md={6}><Card><Statistic title="本月实际支出" value={formatMoney(report.data?.totalActualFen || 0)} /></Card></Col>
        </Row>
        <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
          <Col xs={24} xl={14}>
            <Card title="30 天内续费" extra={<Link to="/accounts">查看账号</Link>}>
              <Table
                rowKey="accountId"
                dataSource={data?.upcomingRenewals || []}
                pagination={false}
                columns={[
                  { title: '工具', dataIndex: 'tool' },
                  { title: '套餐', dataIndex: 'planName' },
                  { title: '续费日', dataIndex: 'renewalDate' },
                  { title: '剩余', dataIndex: 'daysUntil', render: (value: number) => <Tag color={value <= 7 ? 'red' : 'orange'}>{value} 天</Tag> },
                  { title: '操作', render: (_, item) => <Link to={`/accounts/${item.accountId}`}>详情</Link> },
                ]}
              />
            </Card>
          </Col>
          <Col xs={24} xl={10}>
            <Card title="风险与异常">
              <Space direction="vertical" size="middle" style={{ width: '100%' }}>
                <Alert type="warning" showIcon message={`闲置账号 ${data?.idleAccounts?.length || 0}`} description="没有有效使用人，或超过 60 天未确认使用。" />
                <Alert type="error" showIcon message={`重复购买候选 ${data?.duplicateCandidates?.length || 0}`} description="同一员工/同一套餐存在重叠账号。" />
                <Alert type="error" showIcon message={`离职遗留风险 ${data?.offboardingRisks?.length || 0}`} description="离职员工仍有分配、登录或未完成改密任务。" />
              </Space>
            </Card>
          </Col>
        </Row>
        <Card title="最近待办" style={{ marginTop: 16 }} extra={<Link to="/lifecycle">进入入离职工作台</Link>}>
          <List
            dataSource={[]}
            locale={{ emptyText: <Empty description="暂无待办" /> }}
            renderItem={() => null}
          />
        </Card>
      </>
    )
  }

  return (
    <>
      <PageHeader title={`你好，${principal?.displayName || principal?.username}`} subtitle="这里只展示你有权使用的账号和与你有关的待办。" />
      <Row gutter={[16, 16]}>
        <Col xs={24} md={8}><Card><Statistic title="我的 AI 账号" value={accounts.data?.length || 0} /></Card></Col>
        <Col xs={24} md={8}><Card><Statistic title="我的待办" value={tasks.data?.filter((item) => item.status !== 'completed').length || 0} /></Card></Col>
        <Col xs={24} md={8}><Card><Statistic title="未读通知" value={notifications.data?.filter((item) => !item.readAt).length || 0} /></Card></Col>
      </Row>
      <Card title="我的账号" style={{ marginTop: 16 }} extra={<Link to="/accounts">全部账号</Link>}>
        <Table
          rowKey="id"
          dataSource={accounts.data || []}
          pagination={false}
          columns={[
            { title: '工具', dataIndex: 'tool' },
            { title: '套餐', dataIndex: 'planName' },
            { title: '账号', dataIndex: 'accountIdentifier' },
            { title: '续费日', dataIndex: 'renewalDate', render: formatDate },
            { title: '状态', dataIndex: 'status', render: (value: string) => <StatusTag status={value} kind="account" /> },
            { title: '操作', render: (_, item) => <Link to={`/accounts/${item.id}`}>详情</Link> },
          ]}
        />
      </Card>
      <Card title="我的待办" style={{ marginTop: 16 }} extra={<Link to="/notifications">查看通知</Link>}>
        <List
          dataSource={tasks.data || []}
          locale={{ emptyText: <Empty description="暂无待办" /> }}
          renderItem={(item) => (
            <List.Item>
              <List.Item.Meta title={item.title} description={`${item.employeeName} · ${formatDate(item.dueDate)}`} />
              <StatusTag status={item.status} kind="task" />
            </List.Item>
          )}
        />
      </Card>
    </>
  )
}
