import { useMemo, useState } from 'react'
import { Button, DatePicker, Form, Input, InputNumber, Modal, Select, Space, Table, Typography, message } from 'antd'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import dayjs from 'dayjs'
import { api, errorMessage } from '../api'
import { useAuth } from '../auth'
import PageHeader from '../components/PageHeader'
import StatusTag from '../components/StatusTag'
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

export default function AccountsPage() {
  const { principal } = useAuth()
  const queryClient = useQueryClient()
  const [search, setSearch] = useState('')
  const [open, setOpen] = useState(false)
  const [form] = Form.useForm<AccountFormValues>()
  const admin = principal?.role === 'admin'
  const accounts = useQuery<Account[]>({
    queryKey: ['accounts'],
    queryFn: async () => (await api.get('/accounts')).data.items,
  })
  const employees = useQuery<Employee[]>({
    queryKey: ['employees'],
    queryFn: async () => (await api.get('/admin/employees')).data.items,
    enabled: admin,
  })
  const filtered = useMemo(() => {
    const keyword = search.toLowerCase()
    return (accounts.data || []).filter((item) => `${item.tool} ${item.planName} ${item.accountIdentifier}`.toLowerCase().includes(keyword))
  }, [accounts.data, search])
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
        extra={admin ? <Button type="primary" onClick={() => setOpen(true)}>新建账号</Button> : null}
      />
      <Space style={{ marginBottom: 16 }}>
        <Input.Search allowClear placeholder="搜索工具、套餐或账号" value={search} onChange={(event) => setSearch(event.target.value)} style={{ width: 320 }} />
      </Space>
      <Table
        rowKey="id"
        loading={accounts.isLoading}
        dataSource={filtered}
        columns={[
          { title: '工具', dataIndex: 'tool' },
          { title: '套餐', dataIndex: 'planName' },
          { title: '账号', dataIndex: 'accountIdentifier' },
          { title: '账期', dataIndex: 'billingCycle', render: (value: string) => value === 'quarterly' ? '季付' : value === 'yearly' ? '年付' : '月付' },
          { title: '月预算', dataIndex: 'budgetMonthlyFen', render: admin ? formatMoney : () => '-' },
          { title: '续费日', dataIndex: 'renewalDate', render: formatDate },
          { title: '状态', dataIndex: 'status', render: (value: string) => <StatusTag status={value} kind="account" /> },
          { title: '操作', render: (_, item) => <Link to={`/accounts/${item.id}`}>详情</Link> },
        ]}
      />
      <Modal title="新建 AI 账号" open={open} onCancel={() => setOpen(false)} onOk={() => form.submit()} confirmLoading={createAccount.isPending} width={720}>
        <Form form={form} layout="vertical" initialValues={{ billingCycle: 'monthly', budgetMonthlyFen: 0 }} onFinish={(values) => createAccount.mutate(values)}>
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
          <Form.Item name="notes" label="备注"><Input.TextArea rows={2} /></Form.Item>
          <Typography.Text type="secondary">金额按人民币录入。</Typography.Text>
        </Form>
      </Modal>
    </>
  )
}
