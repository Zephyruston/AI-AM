import { useMemo, useState } from 'react'
import { Button, Card, DatePicker, Empty, Form, Input, Modal, Popconfirm, Select, Space, Table, message } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import dayjs from 'dayjs'
import { api, errorMessage } from '../api'
import PageHeader from '../components/PageHeader'
import StatusTag from '../components/StatusTag'
import type { Employee, RoleTemplate } from '../types'
import { formatDate } from '../utils'

interface EmployeeFormValues {
  employeeNo?: string
  fullName: string
  department?: string
  position?: string
  hireDate?: dayjs.Dayjs
  roleTemplateId?: string
  notes?: string
}

export default function EmployeesPage() {
  const queryClient = useQueryClient()
  const [search, setSearch] = useState('')
  const [status, setStatus] = useState<string>()
  const [open, setOpen] = useState(false)
  const [editing, setEditing] = useState<Employee | null>(null)
  const [form] = Form.useForm<EmployeeFormValues>()
  const employees = useQuery<Employee[]>({ queryKey: ['employees'], queryFn: async () => (await api.get('/admin/employees')).data.items || [] })
  const templates = useQuery<RoleTemplate[]>({ queryKey: ['role-templates'], queryFn: async () => (await api.get('/admin/role-templates')).data.items || [] })
  const filtered = useMemo(() => {
    const keyword = search.trim().toLowerCase()
    return (employees.data || []).filter((item) => {
      const matchesKeyword = !keyword || `${item.fullName} ${item.employeeNo} ${item.department} ${item.position}`.toLowerCase().includes(keyword)
      return matchesKeyword && (!status || item.status === status)
    })
  }, [employees.data, search, status])
  const save = useMutation({
    mutationFn: async (values: EmployeeFormValues) => {
      const payload = { ...values, hireDate: values.hireDate?.format('YYYY-MM-DD') }
      if (editing) await api.patch(`/admin/employees/${editing.id}`, { ...payload, expectedVersion: editing.version })
      else await api.post('/admin/employees', payload)
    },
    onSuccess: () => {
      message.success(editing ? '员工信息已更新' : '员工已创建，并按角色模板生成入职任务')
      setOpen(false)
      setEditing(null)
      form.resetFields()
      queryClient.invalidateQueries({ queryKey: ['employees'] })
      queryClient.invalidateQueries({ queryKey: ['lifecycle-tasks'] })
      queryClient.invalidateQueries({ queryKey: ['dashboard'] })
    },
    onError: (error) => message.error(errorMessage(error)),
  })
  const offboard = useMutation({
    mutationFn: async (employee: Employee) => api.post(`/admin/employees/${employee.id}/offboard`, { expectedVersion: employee.version }),
    onSuccess: () => {
      message.success('员工已离职，并生成交接任务')
      queryClient.invalidateQueries({ queryKey: ['employees'] })
      queryClient.invalidateQueries({ queryKey: ['lifecycle-tasks'] })
      queryClient.invalidateQueries({ queryKey: ['offboarding-risks'] })
    },
    onError: (error) => message.error(errorMessage(error)),
  })

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
    setOpen(true)
  }
  const openEdit = (employee: Employee) => {
    setEditing(employee)
    form.setFieldsValue({ ...employee, hireDate: employee.hireDate ? dayjs(employee.hireDate) : undefined })
    setOpen(true)
  }

  return (
    <>
      <PageHeader
        title="人员管理"
        subtitle="维护员工、岗位和角色模板；入职自动生成开通待办，离职自动生成交接待办。"
        extra={<Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新建员工</Button>}
      />
      <div className="page-body">
        <Card>
          <div className="section-toolbar">
            <div className="filter-bar">
              <Input.Search allowClear placeholder="搜索姓名、工号、部门或岗位" value={search} onChange={(event) => setSearch(event.target.value)} style={{ width: 320 }} />
              <Select allowClear placeholder="全部状态" value={status} onChange={setStatus} style={{ width: 130 }} options={[{ value: 'active', label: '在职' }, { value: 'offboarded', label: '已离职' }]} />
            </div>
            <div className="summary-line">
              <span>共 <b>{filtered.length}</b> 人</span>
              <span className="dot-sep">·</span>
              <span>在职 <b>{filtered.filter((item) => item.status === 'active').length}</b> 人</span>
            </div>
          </div>
          <Table
            rowKey="id"
            loading={employees.isLoading}
            dataSource={filtered}
            scroll={{ x: 900 }}
            locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无员工" /> }}
            columns={[
              {
                title: '员工',
                width: 170,
                render: (_, item) => (
                  <div className="person-cell">
                    <span className="avatar-initial">{item.fullName.slice(0, 1)}</span>
                    <div className="tool-cell-text"><b>{item.fullName}</b><span>{item.employeeNo || '未填工号'}</span></div>
                  </div>
                ),
              },
              { title: '部门', dataIndex: 'department', render: (value?: string) => value || '-' },
              { title: '岗位', dataIndex: 'position', render: (value?: string) => value || '-' },
              { title: '角色模板', dataIndex: 'roleTemplateId', render: (value?: string) => templates.data?.find((item) => item.id === value)?.name || '-' },
              { title: '入职日', dataIndex: 'hireDate', className: 'nowrap', render: formatDate },
              { title: '状态', dataIndex: 'status', width: 100, render: (value: string) => <StatusTag status={value} kind="employee" /> },
              {
                title: '操作',
                width: 130,
                render: (_, item) => (
                  <Space size={4}>
                    <Button size="small" type="text" onClick={() => openEdit(item)}>编辑</Button>
                    {item.status === 'active' ? (
                      <Popconfirm title="确认办理离职？" description="系统会生成权限回收、电脑回收和共享账号改密任务。" onConfirm={() => offboard.mutate(item)}>
                        <Button danger size="small" type="text">办理离职</Button>
                      </Popconfirm>
                    ) : null}
                  </Space>
                ),
              },
            ]}
          />
        </Card>
      </div>
      <Modal title={editing ? '编辑员工' : '新建员工'} open={open} onCancel={() => setOpen(false)} onOk={() => form.submit()} confirmLoading={save.isPending} width={640}>
        <Form form={form} layout="vertical" initialValues={{ hireDate: dayjs() }} onFinish={(values) => save.mutate(values)}>
          <div className="form-grid">
            <Form.Item name="fullName" label="姓名" rules={[{ required: true }]}><Input /></Form.Item>
            <Form.Item name="employeeNo" label="工号"><Input /></Form.Item>
            <Form.Item name="department" label="部门"><Input /></Form.Item>
            <Form.Item name="position" label="岗位"><Input /></Form.Item>
            <Form.Item name="hireDate" label="入职日"><DatePicker style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="roleTemplateId" label="入职角色模板"><Select allowClear options={(templates.data || []).filter((item) => item.isActive).map((item) => ({ value: item.id, label: item.name }))} /></Form.Item>
            <Form.Item name="notes" label="备注" style={{ gridColumn: '1 / -1' }}><Input.TextArea rows={3} /></Form.Item>
          </div>
        </Form>
      </Modal>
    </>
  )
}
