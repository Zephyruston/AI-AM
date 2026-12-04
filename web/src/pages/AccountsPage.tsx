import { useMemo, useState } from 'react'
import { Button, Card, DatePicker, Empty, Form, Input, InputNumber, Modal, Select, Table, Typography, message } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import dayjs from 'dayjs'
import { api, errorMessage } from '../api'
import { useAuth } from '../auth'
import PageHeader from '../components/PageHeader'
import StatusTag from '../components/StatusTag'
import ToolBadge from '../components/ToolBadge'
import type { Account, Employee } from '../types'
import { formatDate, formatMoney } from '../utils'

interface AccountFormValues {
  tool: string
  planName: string
  accountIdentifier: string
  ownerEmployeeId?: string
  payerEmployeeId?: string
  billingCycle: 'monthly' | 'quarterly' | 'yearly'
  budgetMonthlyFen: number
  startDate?: dayjs.Dayjs
  renewalDate?: dayjs.Dayjs
  credentialRef?: string
  notes?: string
}

const cycleLabel = (value: string) => value === 'quarterly' ? '季付' : value === 'yearly' ? '年付' : '月付'

function renewalHint(value?: string) {
  if (!value) return null
  const days = dayjs(value).startOf('day').diff(dayjs().startOf('day'), 'day')
  if (days < 0) return { text: '已到期', className: 'due urgent' }
  if (days === 0) return { text: '今天到期', className: 'due urgent' }
  if (days <= 7) return { text: `剩余 ${days} 天`, className: 'due urgent' }
  if (days <= 30) return { text: `剩余 ${days} 天`, className: 'due soon' }
  return null
}

export default function AccountsPage() {
  const { principal } = useAuth()
  const queryClient = useQueryClient()
  const [search, setSearch] = useState('')
  const [tool, setTool] = useState<string>()
  const [status, setStatus] = useState<string>()
  const [cycle, setCycle] = useState<string>()
  const [open, setOpen] = useState(false)
  const [form] = Form.useForm<AccountFormValues>()
  const admin = principal?.role === 'admin'
  const accounts = useQuery<Account[]>({
    queryKey: ['accounts'],
    queryFn: async () => (await api.get('/accounts')).data.items || [],
  })
  const employees = useQuery<Employee[]>({
    queryKey: ['employees'],
    queryFn: async () => (await api.get('/admin/employees')).data.items || [],
    enabled: admin,
  })
  const tools = useMemo(() => Array.from(new Set((accounts.data || []).map((item) => item.tool))).sort(), [accounts.data])
  const filtered = useMemo(() => {
    const keyword = search.trim().toLowerCase()
    return (accounts.data || []).filter((item) => {
      const matchesKeyword = !keyword || `${item.tool} ${item.planName} ${item.accountIdentifier}`.toLowerCase().includes(keyword)
      return matchesKeyword && (!tool || item.tool === tool) && (!status || item.status === status) && (!cycle || item.billingCycle === cycle)
    })
  }, [accounts.data, search, tool, status, cycle])
  const hasFilter = Boolean(search || tool || status || cycle)
  const totalBudget = filtered.reduce((sum, item) => sum + (item.budgetMonthlyFen || 0), 0)
  const createAccount = useMutation({
    mutationFn: async (values: AccountFormValues) => {
      await api.post('/accounts', {
        ...values,
        budgetMonthlyFen: Math.round((values.budgetMonthlyFen || 0) * 100),
        startDate: values.startDate?.format('YYYY-MM-DD'),
        renewalDate: values.renewalDate?.format('YYYY-MM-DD'),
      })
    },
    onSuccess: () => {
      message.success('账号已创建')
      setOpen(false)
      form.resetFields()
      queryClient.invalidateQueries({ queryKey: ['accounts'] })
      queryClient.invalidateQueries({ queryKey: ['dashboard'] })
    },
    onError: (error) => message.error(errorMessage(error)),
  })

  return (
    <>
      <PageHeader
        title="AI 账号台账"
        subtitle="每个账号的工具、套餐、归属、费用、续费、使用人和电脑都在这里。"
        extra={admin ? <Button type="primary" icon={<PlusOutlined />} onClick={() => setOpen(true)}>新建账号</Button> : null}
      />
      <div className="page-body">
        <Card>
          <div className="section-toolbar">
            <div className="filter-bar">
              <Input.Search allowClear placeholder="搜索工具、套餐或账号" value={search} onChange={(event) => setSearch(event.target.value)} style={{ width: 300 }} />
              <Select allowClear placeholder="全部工具" value={tool} onChange={setTool} style={{ width: 140 }} options={tools.map((value) => ({ value, label: value }))} />
              <Select allowClear placeholder="全部状态" value={status} onChange={setStatus} style={{ width: 130 }} options={[{ value: 'active', label: '使用中' }, { value: 'archived', label: '已归档' }]} />
              <Select allowClear placeholder="全部账期" value={cycle} onChange={setCycle} style={{ width: 130 }} options={[{ value: 'monthly', label: '月付' }, { value: 'quarterly', label: '季付' }, { value: 'yearly', label: '年付' }]} />
              {hasFilter ? <Button type="link" onClick={() => { setSearch(''); setTool(undefined); setStatus(undefined); setCycle(undefined) }}>清除筛选</Button> : null}
            </div>
            <div className="summary-line">
              <span>共 <b>{filtered.length}</b> 个账号</span>
              <span className="dot-sep">·</span>
              <span>在用 <b>{filtered.filter((item) => item.status === 'active').length}</b> 个</span>
              {admin ? <><span className="dot-sep">·</span><span>月预算合计 <b>{formatMoney(totalBudget)}</b></span></> : null}
            </div>
          </div>
          <Table
            rowKey="id"
            loading={accounts.isLoading}
            dataSource={filtered}
            scroll={{ x: 860 }}
            locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={hasFilter ? '没有符合条件的账号' : '暂无账号'} /> }}
            columns={[
              {
                title: '工具 / 套餐',
                width: 210,
                render: (_, item) => (
                  <div className="tool-cell">
                    <ToolBadge tool={item.tool} />
                    <div className="tool-cell-text"><b>{item.tool}</b><span>{item.planName || '未填写套餐'}</span></div>
                  </div>
                ),
              },
              { title: '账号', dataIndex: 'accountIdentifier', width: 220 },
              { title: '账期', dataIndex: 'billingCycle', width: 90, render: cycleLabel },
              ...(admin ? [{ title: '月预算', dataIndex: 'budgetMonthlyFen', align: 'right' as const, width: 120, render: formatMoney }] : []),
              {
                title: '续费日',
                dataIndex: 'renewalDate',
                width: 140,
                className: 'nowrap',
                render: (value?: string) => {
                  const hint = renewalHint(value)
                  return <div>{formatDate(value)}{hint ? <div className={hint.className}>{hint.text}</div> : null}</div>
                },
              },
              { title: '状态', dataIndex: 'status', width: 110, render: (value: string) => <StatusTag status={value} kind="account" /> },
              { title: '', width: 76, render: (_, item) => <Link className="row-link" to={`/accounts/${item.id}`}>详情</Link> },
            ]}
          />
        </Card>
      </div>

      <Modal title="新建 AI 账号" open={open} onCancel={() => setOpen(false)} onOk={() => form.submit()} confirmLoading={createAccount.isPending} width={720}>
        <Form form={form} layout="vertical" initialValues={{ billingCycle: 'monthly', budgetMonthlyFen: 0 }} onFinish={(values) => createAccount.mutate(values)}>
          <div className="form-grid">
            <Form.Item name="tool" label="工具" rules={[{ required: true }]}><Input placeholder="ChatGPT / Claude / Codex" /></Form.Item>
            <Form.Item name="planName" label="套餐"><Input placeholder="Team / Pro / Plus" /></Form.Item>
            <Form.Item name="accountIdentifier" label="账号标识" rules={[{ required: true }]}><Input placeholder="登录邮箱或账号标识" /></Form.Item>
            <Form.Item name="billingCycle" label="付费周期"><Select options={[{ value: 'monthly', label: '月付' }, { value: 'quarterly', label: '季付' }, { value: 'yearly', label: '年付' }]} /></Form.Item>
            <Form.Item name="budgetMonthlyFen" label="月预算（元）"><InputNumber min={0} precision={2} style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="ownerEmployeeId" label="账号归属人"><Select allowClear options={(employees.data || []).map((item) => ({ value: item.id, label: item.fullName }))} /></Form.Item>
            <Form.Item name="payerEmployeeId" label="付款人"><Select allowClear options={(employees.data || []).map((item) => ({ value: item.id, label: item.fullName }))} /></Form.Item>
            <Form.Item name="startDate" label="开始日"><DatePicker style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="renewalDate" label="续费日"><DatePicker style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="credentialRef" label="密码管理器条目"><Input placeholder="密码管理器条目名称，不填写密码" /></Form.Item>
            <Form.Item name="notes" label="备注" style={{ gridColumn: '1 / -1' }}><Input.TextArea rows={2} /></Form.Item>
          </div>
          <Typography.Text type="secondary" className="form-hint">金额按人民币录入，系统只保存密码管理器条目，不保存 AI 密码。</Typography.Text>
        </Form>
      </Modal>
    </>
  )
}
