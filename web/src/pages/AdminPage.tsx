import { useState } from 'react'
import { Alert, Button, Card, Form, Input, Modal, Select, Space, Table, Tabs, Typography, Upload, message } from 'antd'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, downloadFile, errorMessage } from '../api'
import PageHeader from '../components/PageHeader'
import StatusTag from '../components/StatusTag'
import type { AppUser, Employee, ImportResult } from '../types'
import { resourceLabel } from '../utils'

interface UserFormValues {
  username: string
  displayName: string
  password: string
  role: 'admin' | 'employee'
  employeeId?: string
}

export default function AdminPage() {
  const queryClient = useQueryClient()
  const [userOpen, setUserOpen] = useState(false)
  const [form] = Form.useForm<UserFormValues>()
  const [resource, setResource] = useState('employees')
  const [file, setFile] = useState<File | null>(null)
  const [importResult, setImportResult] = useState<ImportResult | null>(null)
  const users = useQuery<AppUser[]>({ queryKey: ['users'], queryFn: async () => (await api.get('/admin/users')).data.items })
  const employees = useQuery<Employee[]>({ queryKey: ['employees'], queryFn: async () => (await api.get('/admin/employees')).data.items })
  const createUser = useMutation({
    mutationFn: async (values: UserFormValues) => api.post('/admin/users', values),
    onSuccess: () => { message.success('用户已创建'); setUserOpen(false); form.resetFields(); queryClient.invalidateQueries({ queryKey: ['users'] }) },
    onError: (error) => message.error(errorMessage(error)),
  })
  const disableUser = useMutation({
    mutationFn: async (user: AppUser) => api.patch(`/admin/users/${user.id}`, { expectedVersion: user.version, displayName: user.displayName, role: user.role, employeeId: user.employeeId, status: 'disabled' }),
    onSuccess: () => { message.success('用户已禁用'); queryClient.invalidateQueries({ queryKey: ['users'] }) },
    onError: (error) => message.error(errorMessage(error)),
  })
  const importCsv = useMutation({
    mutationFn: async () => {
      if (!file) throw new Error('请选择文件')
      const body = new FormData()
      body.append('file', file)
      return (await api.post(`/admin/imports/${resource}`, body, { headers: { 'Content-Type': 'multipart/form-data' } })).data.result as ImportResult
    },
    onSuccess: (result) => { setImportResult(result); message.success(`导入完成：${result.imported} 行`) },
    onError: (error) => message.error(errorMessage(error)),
  })

  return (
    <>
      <PageHeader title="系统管理" subtitle="管理登录用户，导入初始台账，导出表格文件或数据备份。" />
      <Tabs
        items={[
          {
            key: 'users',
            label: '登录用户',
            children: (
              <>
                <Button type="primary" onClick={() => setUserOpen(true)} style={{ marginBottom: 16 }}>新建用户</Button>
                <Table
                  rowKey="id"
                  loading={users.isLoading}
                  dataSource={users.data || []}
                  columns={[
                    { title: '用户名', dataIndex: 'username' },
                    { title: '姓名', dataIndex: 'displayName' },
                    { title: '角色', dataIndex: 'role', render: (value: string) => value === 'admin' ? '管理员' : '员工' },
                    { title: '关联员工', dataIndex: 'employeeId', render: (value?: string) => employees.data?.find((item) => item.id === value)?.fullName || '-' },
                    { title: '状态', dataIndex: 'status', render: (value: string) => <StatusTag status={value} kind="user" /> },
                    { title: '操作', render: (_, item) => item.status === 'active' ? <Button danger size="small" onClick={() => disableUser.mutate(item)}>禁用</Button> : '-' },
                  ]}
                />
              </>
            ),
          },
          {
            key: 'transfer',
            label: '导入导出',
            children: (
              <Space direction="vertical" size="large" style={{ width: '100%' }}>
                <Alert type="info" showIcon message="导出不包含本地密码、登录状态或 AI 账号密码；完整数据库备份请使用命令行备份工具。" />
                <Card title="表格导出">
                  <Space wrap>
                    <Select value={resource} onChange={setResource} options={['employees', 'devices', 'accounts', 'payments', 'tasks', 'audit'].map((value) => ({ value, label: resourceLabel(value) }))} style={{ width: 220 }} />
                    <Button onClick={() => downloadFile(`/admin/exports/${resource}`, `aiam-${resource}.csv`)}>下载表格文件</Button>
                    <Button onClick={() => downloadFile('/admin/exports/backup', 'aiam-backup.json')}>下载数据备份</Button>
                  </Space>
                </Card>
                <Card title="表格导入">
                  <Space direction="vertical" style={{ width: '100%' }}>
                    <Typography.Text>支持员工、电脑设备、AI 账号和付款记录。请先下载对应表格文件作为模板。</Typography.Text>
                    <Upload beforeUpload={(selected) => { setFile(selected); setImportResult(null); return false }} onRemove={() => setFile(null)} maxCount={1}>
                      <Button>选择表格文件</Button>
                    </Upload>
                    <Button type="primary" loading={importCsv.isPending} disabled={!file || !['employees', 'devices', 'accounts', 'payments'].includes(resource)} onClick={() => importCsv.mutate()}>开始导入</Button>
                    {importResult ? <Alert type={importResult.errors.length ? 'warning' : 'success'} showIcon message={`成功 ${importResult.imported} 行，失败 ${importResult.errors.length} 行`} description={importResult.errors.length ? importResult.errors.map((item) => `第 ${item.row} 行：${item.message}`).join('；') : undefined} /> : null}
                  </Space>
                </Card>
              </Space>
            ),
          },
        ]}
      />
      <Modal title="新建登录用户" open={userOpen} onCancel={() => setUserOpen(false)} onOk={() => form.submit()} confirmLoading={createUser.isPending}>
        <Form form={form} layout="vertical" initialValues={{ role: 'employee' }} onFinish={(values) => createUser.mutate(values)}>
          <Form.Item name="username" label="用户名" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="displayName" label="姓名" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="password" label="初始密码" rules={[{ required: true, min: 10 }]}><Input.Password /></Form.Item>
          <Form.Item name="role" label="角色"><Select options={[{ value: 'employee', label: '员工' }, { value: 'admin', label: '管理员' }]} /></Form.Item>
          <Form.Item name="employeeId" label="关联员工"><Select allowClear options={(employees.data || []).map((item) => ({ value: item.id, label: item.fullName }))} /></Form.Item>
        </Form>
      </Modal>
    </>
  )
}
