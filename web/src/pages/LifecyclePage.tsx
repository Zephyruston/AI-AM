import { useMemo, useState } from 'react'
import { Button, Card, Empty, Form, Input, InputNumber, Modal, Popconfirm, Select, Space, Switch, Table, Tabs, message } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, errorMessage } from '../api'
import PageHeader from '../components/PageHeader'
import StatusTag from '../components/StatusTag'
import type { AppUser, LifecycleTask, RoleTemplate } from '../types'
import { cycleLabel, formatDate, taskTypeLabel } from '../utils'

interface TemplateItemValues {
  tool: string
  planName?: string
  strategy: string
  taskTitle: string
  instructions?: string
}

interface TemplateFormValues {
  name: string
  description?: string
  isActive: boolean
  items: TemplateItemValues[]
}

export default function LifecyclePage() {
  const queryClient = useQueryClient()
  const [templateOpen, setTemplateOpen] = useState(false)
  const [editingTemplate, setEditingTemplate] = useState<RoleTemplate | null>(null)
  const [assigning, setAssigning] = useState<LifecycleTask | null>(null)
  const [cycle, setCycle] = useState<string>()
  const [status, setStatus] = useState<string>()
  const [templateForm] = Form.useForm<TemplateFormValues>()
  const [assignForm] = Form.useForm<{ assigneeUserId?: string }>()
  const tasks = useQuery<LifecycleTask[]>({ queryKey: ['lifecycle-tasks'], queryFn: async () => (await api.get('/admin/lifecycle-tasks')).data.items || [] })
  const templates = useQuery<RoleTemplate[]>({ queryKey: ['role-templates'], queryFn: async () => (await api.get('/admin/role-templates')).data.items || [] })
  const users = useQuery<AppUser[]>({ queryKey: ['users'], queryFn: async () => (await api.get('/admin/users')).data.items || [] })
  const filteredTasks = useMemo(() => (tasks.data || []).filter((item) => (!cycle || item.cycle === cycle) && (!status || item.status === status)), [tasks.data, cycle, status])
  const openCount = (tasks.data || []).filter((item) => item.status === 'open').length
  const doingCount = (tasks.data || []).filter((item) => item.status === 'in_progress').length
  const doneCount = (tasks.data || []).filter((item) => item.status === 'completed').length
  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ['lifecycle-tasks'] })
    queryClient.invalidateQueries({ queryKey: ['role-templates'] })
    queryClient.invalidateQueries({ queryKey: ['dashboard'] })
  }
  const saveTemplate = useMutation({
    mutationFn: async (values: TemplateFormValues) => {
      if (editingTemplate) await api.patch(`/admin/role-templates/${editingTemplate.id}`, { ...values, expectedVersion: editingTemplate.version })
      else await api.post('/admin/role-templates', values)
    },
    onSuccess: () => { message.success('角色模板已保存'); setTemplateOpen(false); setEditingTemplate(null); templateForm.resetFields(); refresh() },
    onError: (error) => message.error(errorMessage(error)),
  })
  const assignTask = useMutation({
    mutationFn: async (values: { assigneeUserId?: string }) => api.post(`/admin/lifecycle-tasks/${assigning?.id}/assign`, { ...values, expectedVersion: assigning?.version }),
    onSuccess: () => { message.success('任务已改派'); setAssigning(null); assignForm.resetFields(); refresh() },
    onError: (error) => message.error(errorMessage(error)),
  })
  const updateTask = useMutation({
    mutationFn: async ({ task, status: nextStatus }: { task: LifecycleTask; status: string }) => api.post(`/admin/lifecycle-tasks/${task.id}/status`, { expectedVersion: task.version, status: nextStatus, completionNote: nextStatus === 'completed' ? '管理员标记完成' : '' }),
    onSuccess: () => { message.success('任务状态已更新'); refresh() },
    onError: (error) => message.error(errorMessage(error)),
  })

  const openCreateTemplate = () => {
    setEditingTemplate(null)
    templateForm.resetFields()
    templateForm.setFieldsValue({ isActive: true, items: [{ tool: '', strategy: 'reuse_or_create', taskTitle: '' }] })
    setTemplateOpen(true)
  }
  const openEditTemplate = (template: RoleTemplate) => {
    setEditingTemplate(template)
    templateForm.setFieldsValue({ name: template.name, description: template.description, isActive: template.isActive, items: template.items })
    setTemplateOpen(true)
  }

  return (
    <>
      <PageHeader title="入离职工作台" subtitle="按角色模板生成入职开通任务；离职时生成权限回收、电脑回收、共享账号改密和确认账号去向任务。" />
      <div className="page-body">
        <Tabs
          items={[
            {
              key: 'tasks',
              label: `入离职待办 (${tasks.data?.length || 0})`,
              children: (
                <Card>
                  <div className="section-toolbar">
                    <div className="filter-bar">
                      <Select allowClear placeholder="全部类型" value={cycle} onChange={setCycle} style={{ width: 130 }} options={[{ value: 'onboarding', label: '入职' }, { value: 'offboarding', label: '离职' }]} />
                      <Select allowClear placeholder="全部状态" value={status} onChange={setStatus} style={{ width: 130 }} options={[{ value: 'open', label: '待处理' }, { value: 'in_progress', label: '进行中' }, { value: 'completed', label: '已完成' }, { value: 'cancelled', label: '已取消' }]} />
                    </div>
                    <div className="summary-line">
                      <span>待处理 <b>{openCount}</b></span>
                      <span className="dot-sep">·</span>
                      <span>进行中 <b>{doingCount}</b></span>
                      <span className="dot-sep">·</span>
                      <span>已完成 <b>{doneCount}</b></span>
                    </div>
                  </div>
                  <Table
                    rowKey="id"
                    loading={tasks.isLoading}
                    dataSource={filteredTasks}
                    scroll={{ x: 980 }}
                    locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无待办" /> }}
                    columns={[
                      { title: '员工', dataIndex: 'employeeName', width: 100 },
                      { title: '类型', dataIndex: 'cycle', width: 84, render: (value: string) => <span className={`cycle-chip ${value}`}>{cycleLabel(value)}</span> },
                      {
                        title: '任务',
                        render: (_, item) => <div className="task-cell"><b>{item.title}</b><span>{taskTypeLabel(item.taskType)}</span></div>,
                      },
                      { title: '负责人', dataIndex: 'assigneeName', width: 140, className: 'nowrap', render: (value?: string) => value || <span className="muted">未指派</span> },
                      { title: '截止日', dataIndex: 'dueDate', width: 110, className: 'nowrap', render: formatDate },
                      { title: '状态', dataIndex: 'status', width: 100, render: (value: string) => <StatusTag status={value} kind="task" /> },
                      {
                        title: '操作',
                        width: 140,
                        render: (_, item) => (
                          <Space size={4}>
                            <Button size="small" type="text" onClick={() => { setAssigning(item); assignForm.setFieldsValue({ assigneeUserId: item.assigneeUserId }) }}>改派</Button>
                            {item.status !== 'completed' && item.status !== 'cancelled' ? (
                              <Popconfirm title="标记任务完成？" onConfirm={() => updateTask.mutate({ task: item, status: 'completed' })}>
                                <Button size="small" type="text" className="action-success">完成</Button>
                              </Popconfirm>
                            ) : (
                              <Popconfirm title="重新打开任务？" onConfirm={() => updateTask.mutate({ task: item, status: 'open' })}>
                                <Button size="small" type="text">重开</Button>
                              </Popconfirm>
                            )}
                          </Space>
                        ),
                      },
                    ]}
                  />
                </Card>
              ),
            },
            {
              key: 'templates',
              label: `角色模板 (${templates.data?.length || 0})`,
              children: (
                <Card>
                  <div className="section-toolbar">
                    <div className="summary-line"><span>共 <b>{templates.data?.length || 0}</b> 个角色模板</span></div>
                    <Button type="primary" icon={<PlusOutlined />} onClick={openCreateTemplate}>新建角色模板</Button>
                  </div>
                  <Table
                    rowKey="id"
                    loading={templates.isLoading}
                    dataSource={templates.data || []}
                    locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无角色模板" /> }}
                    columns={[
                      { title: '模板名', dataIndex: 'name', render: (value: string) => <b style={{ color: 'var(--ink)' }}>{value}</b> },
                      { title: '说明', dataIndex: 'description', render: (value?: string) => value || '-' },
                      { title: '开通工具', render: (_, item) => `${item.items.length} 项` },
                      { title: '状态', dataIndex: 'isActive', render: (value: boolean) => <span className={`status-pill ${value ? 'ok' : 'muted'}`}><i />{value ? '启用' : '停用'}</span> },
                      { title: '操作', width: 80, render: (_, item) => <Button size="small" type="text" onClick={() => openEditTemplate(item)}>编辑</Button> },
                    ]}
                  />
                </Card>
              ),
            },
          ]}
        />
      </div>

      <Modal title={editingTemplate ? '编辑角色模板' : '新建角色模板'} open={templateOpen} onCancel={() => setTemplateOpen(false)} onOk={() => templateForm.submit()} confirmLoading={saveTemplate.isPending} width={820}>
        <Form form={templateForm} layout="vertical" initialValues={{ isActive: true }} onFinish={(values) => saveTemplate.mutate(values)}>
          <div className="form-grid">
            <Form.Item name="name" label="模板名称" rules={[{ required: true }]}><Input placeholder="例如：研发工程师" /></Form.Item>
            <Form.Item name="description" label="说明"><Input.TextArea rows={2} /></Form.Item>
          </div>
          <Form.Item name="isActive" label="启用" valuePropName="checked"><Switch /></Form.Item>
          <Form.List name="items">
            {(fields, { add, remove }) => (
              <>
                {fields.map((field) => (
                  <div key={field.key} className="sub-form-card">
                    <div className="form-grid">
                      <Form.Item name={[field.name, 'tool']} label="工具" rules={[{ required: true }]}><Input placeholder="ChatGPT / Claude / Codex" /></Form.Item>
                      <Form.Item name={[field.name, 'planName']} label="套餐"><Input placeholder="Team / Pro" /></Form.Item>
                      <Form.Item name={[field.name, 'strategy']} label="开通策略"><Select options={[{ value: 'reuse_or_create', label: '优先复用，否则新建' }, { value: 'reuse_only', label: '只复用现有账号' }, { value: 'create_new', label: '新开账号' }]} /></Form.Item>
                      <Form.Item name={[field.name, 'taskTitle']} label="任务标题" rules={[{ required: true }]}><Input placeholder="开通 ChatGPT Team" /></Form.Item>
                      <Form.Item name={[field.name, 'instructions']} label="任务说明" style={{ gridColumn: '1 / -1' }}><Input.TextArea rows={2} /></Form.Item>
                    </div>
                    <Button danger type="text" onClick={() => remove(field.name)}>删除该项</Button>
                  </div>
                ))}
                <Button onClick={() => add({ tool: '', strategy: 'reuse_or_create', taskTitle: '' })}>添加账号项</Button>
              </>
            )}
          </Form.List>
          <Form.Item name="sortOrder" label="排序顺序" style={{ marginTop: 16 }}><InputNumber min={0} /></Form.Item>
        </Form>
      </Modal>

      <Modal title={`改派任务：${assigning?.title || ''}`} open={assigning !== null} onCancel={() => setAssigning(null)} onOk={() => assignForm.submit()} confirmLoading={assignTask.isPending}>
        <Form form={assignForm} layout="vertical" onFinish={(values) => assignTask.mutate(values)}>
          <Form.Item name="assigneeUserId" label="负责人"><Select allowClear options={(users.data || []).filter((item) => item.status === 'active').map((item) => ({ value: item.id, label: item.displayName }))} /></Form.Item>
        </Form>
      </Modal>
    </>
  )
}
