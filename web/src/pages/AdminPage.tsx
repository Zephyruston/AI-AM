import { useState } from 'react'
import { Alert, Button, Card, Empty, Form, Input, Modal, Popconfirm, Select, Space, Table, Tabs, Upload, message } from 'antd'
import { DownloadOutlined, PlusOutlined, UploadOutlined } from '@ant-design/icons'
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
  const users = useQuery<AppUser[]>({ queryKey: ['users'], queryFn: async () => (await api.get('/admin/users')).data.items || [] })
  const employees = useQuery<Employee[]>({ queryKey: ['employees'], queryFn: async () => (await api.get('/admin/employees')).data.items || [] })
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
      <div className="page-body">
        <Tabs
          items={[
            {
              key: 'users',
              label: `登录用户 (${users.data?.length || 0})`,
              children: (
                <Card>
                  <div className="section-toolbar">
                    <div className="summary-line"><span>共 <b>{users.data?.length || 0}</b> 个登录用户</span></div>
                    <Button type="primary" icon={<PlusOutlined />} onClick={() => setUserOpen(true)}>新建用户</Button>
                  </div>
                  <Table
                    rowKey="id"
                    loading={users.isLoading}
                    dataSource={users.data || []}
                    scroll={{ x: 640 }}
                    locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无登录用户" /> }}
                    columns={[
                      {
                        title: '用户',
                        render: (_, item) => (
                          <div className="person-cell">
                            <span className="avatar-initial">{item.displayName.slice(0, 1)}</span>
                            <div className="tool-cell-text"><b>{item.displayName}</b><span>{item.username}</span></div>
                          </div>
                        ),
                      },
                      { title: '角色', dataIndex: 'role', width: 100, render: (value: string) => <span className={`status-pill ${value === 'admin' ? 'info' : 'muted'}`}><i />{value === 'admin' ? '管理员' : '员工'}</span> },
                      { title: '关联员工', dataIndex: 'employeeId', render: (value?: string) => employees.data?.find((item) => item.id === value)?.fullName || '-' },
                      { title: '状态', dataIndex: 'status', width: 100, render: (value: string) => <StatusTag status={value} kind="user" /> },
                      {
                        title: '操作',
                        width: 90,
                        render: (_, item) => item.status === 'active' ? (
                          <Popconfirm title="确认禁用该用户？" description="禁用后该用户将无法登录系统。" onConfirm={() => disableUser.mutate(item)}>
                            <Button danger size="small" type="text">禁用</Button>
                          </Popconfirm>
                        ) : <span className="muted">-</span>,
                      },
                    ]}
                  />
                </Card>
              ),
            },
            {
              key: 'transfer',
              label: '导入导出',
              children: (
                <>
                  <Alert type="info" showIcon message="导出不包含本地密码、登录状态或 AI 账号密码；完整数据库备份请使用命令行备份工具。" />
                  <Card style={{ marginTop: 18 }}>
                    <div className="section-toolbar">
                      <div className="filter-bar">
                        <span className="muted">数据类型</span>
                        <Select value={resource} onChange={setResource} options={['employees', 'devices', 'accounts', 'payments', 'tasks', 'audit'].map((value) => ({ value, label: resourceLabel(value) }))} style={{ width: 200 }} />
                      </div>
                      <Space wrap>
                        <Button icon={<DownloadOutlined />} onClick={() => downloadFile(`/admin/exports/${resource}`, `aiam-${resource}.csv`)}>下载表格文件</Button>
                        <Button onClick={() => downloadFile('/admin/exports/backup', 'aiam-backup.json')}>下载数据备份</Button>
                      </Space>
                    </div>
                    <div className="transfer-grid">
                      <div className="transfer-block">
                        <h3>导入表格</h3>
                        <p>支持员工、电脑设备、AI 账号和付款记录。请先下载对应表格文件作为模板，金额字段使用人民币分。</p>
                        <Upload beforeUpload={(selected) => { setFile(selected); setImportResult(null); return false }} onRemove={() => setFile(null)} maxCount={1}>
                          <Button icon={<UploadOutlined />}>选择表格文件</Button>
                        </Upload>
                        <Button type="primary" loading={importCsv.isPending} disabled={!file || !['employees', 'devices', 'accounts', 'payments'].includes(resource)} onClick={() => importCsv.mutate()} style={{ marginTop: 12 }}>开始导入</Button>
                        {importResult ? <Alert style={{ marginTop: 14 }} type={importResult.errors.length ? 'warning' : 'success'} showIcon message={`成功 ${importResult.imported} 行，失败 ${importResult.errors.length} 行`} description={importResult.errors.length ? importResult.errors.map((item) => `第 ${item.row} 行：${item.message}`).join('；') : undefined} /> : null}
                      </div>
                      <div className="transfer-block muted">
                        <h3>导入说明</h3>
                        <p>逐行校验并写入，失败行会返回行号和原因；同一批次重试不会重复创建。账号导入不包含 AI 密码或凭据引用。</p>
                        <p>表格中的日期请使用 2026-01-15 这样的格式，金额单位为分。模板可在下载文件的表头中查看。</p>
                      </div>
                    </div>
                  </Card>
                </>
              ),
            },
          ]}
        />
      </div>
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
