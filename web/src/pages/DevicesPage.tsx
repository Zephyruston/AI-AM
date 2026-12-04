import { useMemo, useState } from 'react'
import { Button, Card, Empty, Form, Input, Modal, Popconfirm, Select, Space, Table, message } from 'antd'
import { LaptopOutlined, PlusOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, errorMessage } from '../api'
import PageHeader from '../components/PageHeader'
import StatusTag from '../components/StatusTag'
import type { Device, Employee } from '../types'
import { formatDate } from '../utils'

interface DeviceFormValues {
  assetTag: string
  hostname?: string
  serialNumber?: string
  osName?: string
  notes?: string
}

export default function DevicesPage() {
  const queryClient = useQueryClient()
  const [search, setSearch] = useState('')
  const [status, setStatus] = useState<string>()
  const [open, setOpen] = useState(false)
  const [assigning, setAssigning] = useState<Device | null>(null)
  const [form] = Form.useForm<DeviceFormValues>()
  const [assignForm] = Form.useForm<{ employeeId?: string }>()
  const devices = useQuery<Device[]>({ queryKey: ['devices'], queryFn: async () => (await api.get('/admin/devices')).data.items || [] })
  const employees = useQuery<Employee[]>({ queryKey: ['employees'], queryFn: async () => (await api.get('/admin/employees')).data.items || [] })
  const filtered = useMemo(() => {
    const keyword = search.trim().toLowerCase()
    return (devices.data || []).filter((item) => {
      const matchesKeyword = !keyword || `${item.assetTag} ${item.hostname} ${item.serialNumber} ${item.osName}`.toLowerCase().includes(keyword)
      return matchesKeyword && (!status || item.status === status)
    })
  }, [devices.data, search, status])
  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ['devices'] })
    queryClient.invalidateQueries({ queryKey: ['employees'] })
  }
  const create = useMutation({
    mutationFn: async (values: DeviceFormValues) => api.post('/admin/devices', values),
    onSuccess: () => { message.success('设备已创建'); setOpen(false); form.resetFields(); refresh() },
    onError: (error) => message.error(errorMessage(error)),
  })
  const assign = useMutation({
    mutationFn: async (values: { employeeId?: string }) => api.post(`/admin/devices/${assigning?.id}/assign`, { ...values, expectedVersion: assigning?.version }),
    onSuccess: () => { message.success('设备已改派'); setAssigning(null); assignForm.resetFields(); refresh() },
    onError: (error) => message.error(errorMessage(error)),
  })
  const retire = useMutation({
    mutationFn: async (device: Device) => api.post(`/admin/devices/${device.id}/retire`, { expectedVersion: device.version }),
    onSuccess: () => { message.success('设备已退役'); refresh() },
    onError: (error) => message.error(errorMessage(error)),
  })

  return (
    <>
      <PageHeader
        title="电脑设备"
        subtitle="台账与 AI 账号登录记录关联，回答“这个账号登录在哪几台电脑、谁在用”。"
        extra={<Button type="primary" icon={<PlusOutlined />} onClick={() => setOpen(true)}>新建设备</Button>}
      />
      <div className="page-body">
        <Card>
          <div className="section-toolbar">
            <div className="filter-bar">
              <Input.Search allowClear placeholder="搜索资产编号、电脑名称或序列号" value={search} onChange={(event) => setSearch(event.target.value)} style={{ width: 340 }} />
              <Select allowClear placeholder="全部状态" value={status} onChange={setStatus} style={{ width: 130 }} options={[{ value: 'active', label: '使用中' }, { value: 'retired', label: '已退役' }]} />
            </div>
            <div className="summary-line">
              <span>共 <b>{filtered.length}</b> 台设备</span>
              <span className="dot-sep">·</span>
              <span>使用中 <b>{filtered.filter((item) => item.status === 'active').length}</b> 台</span>
            </div>
          </div>
          <Table
            rowKey="id"
            loading={devices.isLoading}
            dataSource={filtered}
            scroll={{ x: 900 }}
            locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无设备" /> }}
            columns={[
              {
                title: '设备',
                width: 190,
                render: (_, item) => (
                  <div className="person-cell">
                    <span className="device-icon"><LaptopOutlined /></span>
                    <div className="tool-cell-text"><b>{item.assetTag}</b><span>{item.hostname || '未填电脑名称'}</span></div>
                  </div>
                ),
              },
              { title: '序列号', dataIndex: 'serialNumber', render: (value?: string) => value || '-' },
              { title: '操作系统', dataIndex: 'osName', render: (value?: string) => value || '-' },
              { title: '使用人', dataIndex: 'assignedEmployeeId', render: (value?: string) => employees.data?.find((item) => item.id === value)?.fullName || '-' },
              { title: '分配日', dataIndex: 'assignedAt', className: 'nowrap', render: formatDate },
              { title: '状态', dataIndex: 'status', width: 100, render: (value: string) => <StatusTag status={value} kind="device" /> },
              {
                title: '操作',
                width: 120,
                render: (_, item) => (
                  <Space size={4}>
                    <Button size="small" type="text" onClick={() => { setAssigning(item); assignForm.setFieldsValue({ employeeId: item.assignedEmployeeId }) }}>改派</Button>
                    {item.status === 'active' ? (
                      <Popconfirm title="确认退役该设备？" onConfirm={() => retire.mutate(item)}>
                        <Button danger size="small" type="text">退役</Button>
                      </Popconfirm>
                    ) : null}
                  </Space>
                ),
              },
            ]}
          />
        </Card>
      </div>
      <Modal title="新建设备" open={open} onCancel={() => setOpen(false)} onOk={() => form.submit()} confirmLoading={create.isPending}>
        <Form form={form} layout="vertical" onFinish={(values) => create.mutate(values)}>
          <div className="form-grid">
            <Form.Item name="assetTag" label="资产编号" rules={[{ required: true }]}><Input /></Form.Item>
            <Form.Item name="hostname" label="电脑名称"><Input /></Form.Item>
            <Form.Item name="serialNumber" label="序列号"><Input /></Form.Item>
            <Form.Item name="osName" label="操作系统"><Input placeholder="macOS / Windows / Linux" /></Form.Item>
            <Form.Item name="notes" label="备注" style={{ gridColumn: '1 / -1' }}><Input.TextArea rows={2} /></Form.Item>
          </div>
        </Form>
      </Modal>
      <Modal title={`改派设备 ${assigning?.assetTag || ''}`} open={assigning !== null} onCancel={() => setAssigning(null)} onOk={() => assignForm.submit()} confirmLoading={assign.isPending}>
        <Form form={assignForm} layout="vertical" onFinish={(values) => assign.mutate(values)}>
          <Form.Item name="employeeId" label="使用人"><Select allowClear options={(employees.data || []).filter((item) => item.status === 'active').map((item) => ({ value: item.id, label: item.fullName }))} /></Form.Item>
        </Form>
      </Modal>
    </>
  )
}
