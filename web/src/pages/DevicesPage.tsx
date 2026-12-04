import { useState } from 'react'
import { Button, Form, Input, Modal, Popconfirm, Select, Space, Table, message } from 'antd'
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
  const [open, setOpen] = useState(false)
  const [assigning, setAssigning] = useState<Device | null>(null)
  const [form] = Form.useForm<DeviceFormValues>()
  const [assignForm] = Form.useForm<{ employeeId?: string }>()
  const devices = useQuery<Device[]>({ queryKey: ['devices'], queryFn: async () => (await api.get('/admin/devices')).data.items })
  const employees = useQuery<Employee[]>({ queryKey: ['employees'], queryFn: async () => (await api.get('/admin/employees')).data.items })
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
      <PageHeader title="电脑设备" subtitle="台账与 AI 账号登录记录关联，回答“这个账号登录在哪几台电脑、谁在用”。" extra={<Button type="primary" onClick={() => setOpen(true)}>新建设备</Button>} />
      <Table
        rowKey="id"
        loading={devices.isLoading}
        dataSource={devices.data || []}
        columns={[
          { title: '资产编号', dataIndex: 'assetTag' },
          { title: '电脑名称', dataIndex: 'hostname' },
          { title: '序列号', dataIndex: 'serialNumber' },
          { title: '操作系统', dataIndex: 'osName' },
          { title: '使用人', dataIndex: 'assignedEmployeeId', render: (value?: string) => employees.data?.find((item) => item.id === value)?.fullName || '-' },
          { title: '分配日', dataIndex: 'assignedAt', render: formatDate },
          { title: '状态', dataIndex: 'status', render: (value: string) => <StatusTag status={value} kind="device" /> },
          { title: '操作', render: (_, item) => <Space><Button size="small" onClick={() => { setAssigning(item); assignForm.setFieldsValue({ employeeId: item.assignedEmployeeId }) }}>改派</Button>{item.status === 'active' ? <Popconfirm title="确认退役该设备？" onConfirm={() => retire.mutate(item)}><Button danger size="small">退役</Button></Popconfirm> : null}</Space> },
        ]}
      />
      <Modal title="新建设备" open={open} onCancel={() => setOpen(false)} onOk={() => form.submit()} confirmLoading={create.isPending}>
        <Form form={form} layout="vertical" onFinish={(values) => create.mutate(values)}>
          <Form.Item name="assetTag" label="资产编号" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="hostname" label="电脑名称"><Input /></Form.Item>
          <Form.Item name="serialNumber" label="序列号"><Input /></Form.Item>
          <Form.Item name="osName" label="操作系统"><Input placeholder="macOS / Windows / Linux" /></Form.Item>
          <Form.Item name="notes" label="备注"><Input.TextArea rows={2} /></Form.Item>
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
