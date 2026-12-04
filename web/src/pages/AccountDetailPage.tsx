import { useState } from 'react'
import { Alert, Button, DatePicker, Descriptions, Dropdown, Form, Input, InputNumber, Modal, Popconfirm, Select, Space, Table, Tabs, Typography, message, type MenuProps } from 'antd'
import { ArrowLeftOutlined, MoreOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useParams } from 'react-router-dom'
import dayjs from 'dayjs'
import { api, errorMessage } from '../api'
import { useAuth } from '../auth'
import PageHeader from '../components/PageHeader'
import StatusTag from '../components/StatusTag'
import ToolBadge from '../components/ToolBadge'
import type { AccountDetail, AuditEvent, Device, Employee, Payment } from '../types'
import { eventTypeLabel, formatDate, formatDateTime, formatMoney } from '../utils'

type ModalKind = 'assignment' | 'login' | 'payment' | 'edit' | 'allocation' | 'budget' | 'duplicate' | null

export default function AccountDetailPage() {
  const { id = '' } = useParams()
  const { principal } = useAuth()
  const queryClient = useQueryClient()
  const [modal, setModal] = useState<ModalKind>(null)
  const [selectedPayment, setSelectedPayment] = useState<Payment | null>(null)
  const [modalApi, modalContextHolder] = Modal.useModal()
  const [form] = Form.useForm()
  const admin = principal?.role === 'admin'
  const detail = useQuery<AccountDetail>({
    queryKey: ['account', id],
    queryFn: async () => (await api.get(`/accounts/${id}`)).data.detail,
  })
  const employees = useQuery<Employee[]>({
    queryKey: ['employees'],
    queryFn: async () => (await api.get('/admin/employees')).data.items,
    enabled: admin,
  })
  const devices = useQuery<Device[]>({
    queryKey: ['devices'],
    queryFn: async () => (await api.get('/admin/devices')).data.items,
    enabled: admin,
  })
  const audit = useQuery<AuditEvent[]>({
    queryKey: ['audit', id],
    queryFn: async () => (await api.get(`/admin/audit-events?accountId=${id}&limit=200`)).data.items,
    enabled: admin,
  })
  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ['account', id] })
    queryClient.invalidateQueries({ queryKey: ['accounts'] })
    queryClient.invalidateQueries({ queryKey: ['dashboard'] })
    queryClient.invalidateQueries({ queryKey: ['monthly-report'] })
    queryClient.invalidateQueries({ queryKey: ['audit', id] })
  }
  const command = useMutation({
    mutationFn: async ({ url, payload, method = 'post' }: { url: string; payload: unknown; method?: 'post' | 'patch' }) => api.request({ url, method, data: payload }),
    onSuccess: () => {
      message.success('操作已完成')
      setModal(null)
      form.resetFields()
      refresh()
    },
    onError: (error) => message.error(errorMessage(error)),
  })

  if (detail.isLoading) return <PageHeader title="账号详情" subtitle="加载中…" />
  if (detail.isError || !detail.data) return <Alert type="error" showIcon message="账号不存在或无权访问" />
  const data = detail.data
  const version = data.account.version
  const employeeName = (employeeID?: string) => employeeID ? employees.data?.find((item) => item.id === employeeID)?.fullName || '-' : '-'

  const openModal = (kind: ModalKind, payment?: Payment) => {
    form.resetFields()
    setSelectedPayment(payment || null)
    form.setFieldsValue({
      paidOn: dayjs(), loggedInAt: dayjs(), validFrom: dayjs(), amountFen: 0,
      periodMonth: dayjs().format('YYYY-MM'),
      tool: data.account.tool,
      planName: data.account.planName,
      accountIdentifier: data.account.accountIdentifier,
      ownerEmployeeId: data.account.ownerEmployeeId,
      payerEmployeeId: data.account.payerEmployeeId,
      billingCycle: data.account.billingCycle,
      budgetMonthlyFen: data.account.budgetMonthlyFen / 100,
      startDate: data.account.startDate ? dayjs(data.account.startDate) : undefined,
      renewalDate: data.account.renewalDate ? dayjs(data.account.renewalDate) : undefined,
      credentialRef: data.account.credentialRef,
      notes: data.account.notes,
      allocations: payment?.allocations?.map((item) => ({ employeeId: item.employeeId, amountFen: item.amountFen / 100, note: item.note })) || [{ employeeId: undefined, amountFen: 0, note: '' }],
    })
    setModal(kind)
  }
  const submit = () => {
    const values = form.getFieldsValue(true)
    if (modal === 'assignment') {
      command.mutate({ url: `/accounts/${id}/assignments`, payload: { ...values, expectedVersion: version, validFrom: values.validFrom?.format('YYYY-MM-DD') } })
    } else if (modal === 'login') {
      command.mutate({ url: `/accounts/${id}/device-logins`, payload: { ...values, expectedVersion: version, loggedInAt: values.loggedInAt?.format('YYYY-MM-DD') } })
    } else if (modal === 'payment') {
      command.mutate({ url: '/admin/payments', payload: { ...values, accountId: id, amountFen: Math.round((values.amountFen || 0) * 100), paidOn: values.paidOn?.format('YYYY-MM-DD'), serviceStart: values.serviceStart?.format('YYYY-MM-DD'), serviceEnd: values.serviceEnd?.format('YYYY-MM-DD') } })
    } else if (modal === 'edit') {
      command.mutate({ method: 'patch', url: `/accounts/${id}`, payload: { ...values, expectedVersion: version, budgetMonthlyFen: Math.round((values.budgetMonthlyFen || 0) * 100), startDate: values.startDate?.format('YYYY-MM-DD'), renewalDate: values.renewalDate?.format('YYYY-MM-DD') } })
    } else if (modal === 'allocation' && selectedPayment) {
      command.mutate({ url: `/admin/payments/${selectedPayment.id}/allocations`, payload: { expectedVersion: selectedPayment.version, allocations: (values.allocations || []).map((item: { employeeId: string; amountFen: number; note?: string }) => ({ employeeId: item.employeeId, amountFen: Math.round((item.amountFen || 0) * 100), note: item.note || '' })) } })
    } else if (modal === 'budget') {
      command.mutate({ url: `/accounts/${id}/budget-allocations`, payload: { expectedVersion: version, periodMonth: values.periodMonth, allocations: (values.allocations || []).map((item: { employeeId: string; amountFen: number; note?: string }) => ({ employeeId: item.employeeId, amountFen: Math.round((item.amountFen || 0) * 100), note: item.note || '' })) } })
    } else if (modal === 'duplicate') {
      command.mutate({ url: `/accounts/${id}/duplicate-dismissals`, payload: { expectedVersion: version, candidateKey: values.candidateKey, note: values.note } })
    }
  }

  const moreItems: MenuProps['items'] = [
    { key: 'assignment', label: '分配使用人' },
    { key: 'login', label: '登记电脑登录' },
    { key: 'budget', label: '修正预算分摊' },
    { key: 'duplicate', label: '标记非重复' },
    { type: 'divider' },
    { key: 'confirm', label: '确认最近有人使用' },
    { key: 'archive', label: '归档账号', danger: true },
  ]
  const handleMore: MenuProps['onClick'] = ({ key }) => {
    if (key === 'confirm') {
      modalApi.confirm({
        title: '确认最近仍有人使用？',
        content: '确认后，闲置计时会从今天重新开始。',
        okText: '确认使用',
        onOk: () => command.mutate({ url: `/accounts/${id}/confirm-use`, payload: { expectedVersion: version } }),
      })
      return
    }
    if (key === 'archive') {
      modalApi.confirm({
        title: '归档后不再续费提醒，确定继续？',
        content: '归档不会删除账号历史、付款和使用记录。',
        okText: '归档账号',
        okButtonProps: { danger: true },
        onOk: () => command.mutate({ url: `/accounts/${id}/archive`, payload: { expectedVersion: version } }),
      })
      return
    }
    openModal(key as ModalKind)
  }

  return (
    <>
      {modalContextHolder}
      <Link className="back-link" to="/accounts"><ArrowLeftOutlined /> 返回账号台账</Link>
      <PageHeader
        title={`${data.account.tool} · ${data.account.planName || '账号'}`}
        subtitle={admin ? '账号资料、使用关系、电脑登录、付款和审计均可在此维护。' : '仅展示你有权查看的账号信息。'}
        extra={admin ? (
          <>
            <Button onClick={() => openModal('edit')}>编辑资料</Button>
            <Button type="primary" onClick={() => openModal('payment')}>记录付款</Button>
            <Dropdown menu={{ items: moreItems, onClick: handleMore }} placement="bottomRight">
              <Button icon={<MoreOutlined />}>更多</Button>
            </Dropdown>
          </>
        ) : null}
      />
      {!admin ? <Alert type="info" showIcon message="共享账号仅显示共用人数，不展示其他员工身份、费用和凭据信息。" style={{ marginBottom: 16 }} /> : null}
      <div className="page-body">
        <div className="detail-panel">
          <div className="detail-hero">
            <div className="detail-hero-main">
              <ToolBadge tool={data.account.tool} size="lg" />
              <div>
                <h2>{data.account.accountIdentifier}</h2>
                <p>{data.account.tool} · {data.account.planName || '未填写套餐'}</p>
              </div>
              <StatusTag status={data.account.status} kind="account" />
            </div>
            <div className="detail-hero-meta">
              {admin ? <div className="detail-meta-item"><span>月预算</span><b>{formatMoney(data.account.budgetMonthlyFen)}</b></div> : null}
              <div className="detail-meta-item"><span>续费日</span><b>{formatDate(data.account.renewalDate)}</b></div>
              <div className="detail-meta-item"><span>最近确认使用</span><b>{formatDateTime(data.account.lastUsageConfirmedAt)}</b></div>
            </div>
          </div>
          <Descriptions className="detail-descriptions" column={{ xs: 1, md: 2 }} colon={false} size="small">
            <Descriptions.Item label="工具">{data.account.tool}</Descriptions.Item>
            <Descriptions.Item label="套餐">{data.account.planName || '-'}</Descriptions.Item>
            <Descriptions.Item label="账期">{data.account.billingCycle === 'quarterly' ? '季付' : data.account.billingCycle === 'yearly' ? '年付' : '月付'}</Descriptions.Item>
            {admin ? <Descriptions.Item label="归属人">{employeeName(data.account.ownerEmployeeId)}</Descriptions.Item> : null}
            {admin ? <Descriptions.Item label="付款人">{employeeName(data.account.payerEmployeeId)}</Descriptions.Item> : null}
            {admin ? <Descriptions.Item label="密码管理器条目">{data.account.credentialRef || '-'}</Descriptions.Item> : null}
            {!admin ? <Descriptions.Item label="共用人数">{data.coUserCount || 1} 人</Descriptions.Item> : null}
            <Descriptions.Item label="备注" span={2}>{data.account.notes || '-'}</Descriptions.Item>
          </Descriptions>
        </div>

        <div className="detail-panel" style={{ paddingBottom: 10 }}>
          <Tabs
            items={[
          {
            key: 'assignments',
            label: `使用人 (${data.assignments?.length || 0})`,
            children: admin ? (
              <Table
                rowKey="id"
                dataSource={data.assignments || []}
                pagination={false}
                scroll={{ x: 620 }}
                columns={[
                  { title: '员工', dataIndex: 'employeeName' },
                  { title: '生效日', dataIndex: 'validFrom' },
                  { title: '结束日', dataIndex: 'validTo', render: (value?: string) => value || '当前有效' },
                  { title: '备注', dataIndex: 'note' },
                  { title: '操作', render: (_, item) => item.validTo ? '-' : <Popconfirm title="撤销该使用权限？" onConfirm={() => command.mutate({ url: `/accounts/${id}/assignments/${item.id}/revoke`, payload: { expectedVersion: version } })}><Button danger size="small" type="text">撤销</Button></Popconfirm> },
                ]}
              />
            ) : <Alert type="info" showIcon message="普通员工不展示其他使用人身份。" />,
          },
          {
            key: 'logins',
            label: `电脑登录 (${data.deviceLogins?.length || 0})`,
            children: (
              <Table
                rowKey="id"
                dataSource={data.deviceLogins || []}
                pagination={false}
                scroll={{ x: 680 }}
                columns={[
                  { title: '电脑', dataIndex: 'assetTag', render: (value: string, item) => `${value} · ${item.hostname || '-'}` },
                  { title: '使用人', dataIndex: 'employeeName' },
                  { title: '登录日', dataIndex: 'loggedInAt' },
                  { title: '退出日', dataIndex: 'loggedOutAt', render: (value?: string) => value || '当前登录' },
                  { title: '最近确认', dataIndex: 'lastSeenAt', render: formatDateTime },
                  ...(admin ? [{ title: '操作', render: (_: unknown, item: (typeof data.deviceLogins)[number]) => item.loggedOutAt ? '-' : <Popconfirm title="关闭该登录记录？" onConfirm={() => command.mutate({ url: `/accounts/${id}/device-logins/${item.id}/close`, payload: { expectedVersion: version } })}><Button danger size="small" type="text">关闭</Button></Popconfirm> }] : []),
                ]}
              />
            ),
          },
          ...(admin ? [{
            key: 'payments',
            label: `付款与分摊 (${data.payments?.length || 0})`,
            children: (
              <Table
                rowKey="id"
                dataSource={data.payments || []}
                pagination={false}
                scroll={{ x: 720 }}
                expandable={{ expandedRowRender: (payment) => <Table rowKey="employeeId" size="small" pagination={false} dataSource={payment.allocations || []} columns={[{ title: '员工', dataIndex: 'employeeName' }, { title: '分摊金额', dataIndex: 'amountFen', render: formatMoney }, { title: '人工调整', dataIndex: 'isOverride', render: (value: boolean) => value ? '是' : '否' }]} /> }}
                columns={[
                  { title: '付款日', dataIndex: 'paidOn' },
                  { title: '金额', dataIndex: 'amountFen', render: formatMoney },
                  { title: '服务期', render: (_, item) => `${item.serviceStart || '-'} ~ ${item.serviceEnd || '-'}` },
                  { title: '状态', dataIndex: 'status', render: (value: string) => <StatusTag status={value} kind="payment" /> },
                  { title: '备注', dataIndex: 'note' },
                  { title: '操作', render: (_, item) => item.status === 'voided' ? '-' : <Space size={4}><Button size="small" type="text" onClick={() => openModal('allocation', item)}>修正分摊</Button><Popconfirm title="作废该付款记录？" onConfirm={() => command.mutate({ url: `/admin/payments/${item.id}/void`, payload: { expectedVersion: item.version } })}><Button danger size="small" type="text">作废</Button></Popconfirm></Space> },
                ]}
              />
            ),
          }, {
            key: 'audit',
            label: '操作记录',
            children: (
              <Table
                rowKey="seq"
                loading={audit.isLoading}
                dataSource={audit.data || []}
                scroll={{ x: 760 }}
                pagination={{ pageSize: 20, showSizeChanger: false }}
                columns={[
                  { title: '时间', dataIndex: 'occurredAt', render: formatDateTime },
                  { title: '操作人', dataIndex: 'actorName' },
                  { title: '操作', dataIndex: 'eventType', render: (value: string) => <span className="type-chip">{eventTypeLabel(value)}</span> },
                  { title: '详细数据', dataIndex: 'payload', render: (value: Record<string, unknown>) => <Typography.Text code className="inline-code">{JSON.stringify(value)}</Typography.Text> },
                ]}
              />
            ),
          }] : []),
        ]}
          />
        </div>
      </div>

      <Modal title={modal === 'assignment' ? '分配使用人' : modal === 'login' ? '登记电脑登录' : modal === 'payment' ? '记录付款' : modal === 'edit' ? '编辑账号资料' : modal === 'allocation' ? '修正付款分摊' : modal === 'budget' ? '修正月度预算分摊' : '标记非重复'} open={modal !== null} onCancel={() => setModal(null)} onOk={submit} confirmLoading={command.isPending} destroyOnClose width={modal === 'edit' ? 720 : 640}>
        <Form form={form} layout="vertical">
          {modal === 'assignment' ? <>
            <Form.Item name="employeeId" label="使用人" rules={[{ required: true }]}><Select options={(employees.data || []).filter((item) => item.status === 'active').map((item) => ({ value: item.id, label: item.fullName }))} /></Form.Item>
            <Form.Item name="validFrom" label="生效日"><DatePicker style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="note" label="备注"><Input.TextArea rows={2} /></Form.Item>
          </> : null}
          {modal === 'login' ? <>
            <Form.Item name="deviceId" label="电脑" rules={[{ required: true }]}><Select options={(devices.data || []).filter((item) => item.status === 'active').map((item) => ({ value: item.id, label: `${item.assetTag} · ${item.hostname}` }))} /></Form.Item>
            <Form.Item name="employeeId" label="使用人" rules={[{ required: true }]}><Select options={(employees.data || []).filter((item) => item.status === 'active').map((item) => ({ value: item.id, label: item.fullName }))} /></Form.Item>
            <Form.Item name="loggedInAt" label="登录日"><DatePicker style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="note" label="备注"><Input.TextArea rows={2} /></Form.Item>
          </> : null}
          {modal === 'payment' ? <>
            <Form.Item name="amountFen" label="金额（元）" rules={[{ required: true }]}><InputNumber min={0.01} precision={2} style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="paidOn" label="付款日" rules={[{ required: true }]}><DatePicker style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="serviceStart" label="服务开始"><DatePicker style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="serviceEnd" label="服务结束"><DatePicker style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="receiptRef" label="凭证引用"><Input placeholder="发票或财务系统引用" /></Form.Item>
            <Form.Item name="note" label="备注"><Input.TextArea rows={2} /></Form.Item>
            <Typography.Text type="secondary">未填服务期时，系统按付款月均摊给当月有效使用人。</Typography.Text>
          </> : null}
          {modal === 'edit' ? <>
            <Form.Item name="tool" label="工具" rules={[{ required: true }]}><Input /></Form.Item>
            <Form.Item name="planName" label="套餐"><Input /></Form.Item>
            <Form.Item name="accountIdentifier" label="账号标识" rules={[{ required: true }]}><Input /></Form.Item>
            <Form.Item name="billingCycle" label="付费周期"><Select options={[{ value: 'monthly', label: '月付' }, { value: 'quarterly', label: '季付' }, { value: 'yearly', label: '年付' }]} /></Form.Item>
            <Form.Item name="budgetMonthlyFen" label="月预算（元）"><InputNumber min={0} precision={2} style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="ownerEmployeeId" label="账号归属人"><Select allowClear options={(employees.data || []).map((item) => ({ value: item.id, label: item.fullName }))} /></Form.Item>
            <Form.Item name="payerEmployeeId" label="付款人"><Select allowClear options={(employees.data || []).map((item) => ({ value: item.id, label: item.fullName }))} /></Form.Item>
            <Form.Item name="startDate" label="开始日"><DatePicker style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="renewalDate" label="续费日"><DatePicker style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="credentialRef" label="密码管理器条目"><Input placeholder="密码管理器条目名称，不填写密码" /></Form.Item>
            <Form.Item name="notes" label="备注"><Input.TextArea rows={2} /></Form.Item>
          </> : null}
          {modal === 'allocation' || modal === 'budget' ? <>
            {modal === 'budget' ? <Form.Item name="periodMonth" label="预算月份" rules={[{ required: true, pattern: /^\d{4}-\d{2}$/ }]}><Input placeholder="例如 2026-12" /></Form.Item> : null}
            <Form.List name="allocations">
              {(fields, { add, remove }) => <>
                {fields.map((field) => (
                  <div key={field.key} className="sub-form-card">
                    <Form.Item name={[field.name, 'employeeId']} label="员工" rules={[{ required: true }]}><Select options={(employees.data || []).map((item) => ({ value: item.id, label: item.fullName }))} /></Form.Item>
                    <Form.Item name={[field.name, 'amountFen']} label="金额（元）" rules={[{ required: true }]}><InputNumber min={0} precision={2} style={{ width: '100%' }} /></Form.Item>
                    <Form.Item name={[field.name, 'note']} label="说明"><Input /></Form.Item>
                    <Button danger onClick={() => remove(field.name)}>删除</Button>
                  </div>
                ))}
                <Button onClick={() => add({ employeeId: undefined, amountFen: 0, note: '' })}>添加分摊</Button>
              </>}
            </Form.List>
            <Typography.Text type="secondary">分摊合计必须等于{modal === 'allocation' ? '付款金额' : '账号月预算'}。</Typography.Text>
          </> : null}
          {modal === 'duplicate' ? <>
            <Form.Item name="candidateKey" label="重复候选标识" rules={[{ required: true }]}><Input placeholder="从重复购买看板复制候选 key" /></Form.Item>
            <Form.Item name="note" label="说明"><Input.TextArea rows={3} placeholder="例如：两个账号分别用于不同客户或项目" /></Form.Item>
          </> : null}
        </Form>
      </Modal>
    </>
  )
}
