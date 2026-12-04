import { useState } from 'react'
import { Button, Form, Input, InputNumber, Modal, Popconfirm, Select, Space, Table, Tabs, Tag, message } from 'antd'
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
  const [templateForm] = Form.useForm<TemplateFormValues>()
  const [assignForm] = Form.useForm<{ assigneeUserId?: string }>()
  const tasks = useQuery<LifecycleTask[]>({ queryKey: ['lifecycle-tasks'], queryFn: async () => (await api.get('/admin/lifecycle-tasks')).data.items })
  const templates = useQuery<RoleTemplate[]>({ queryKey: ['role-templates'], queryFn: async () => (await api.get('/admin/role-templates')).data.items })
  const users = useQuery<AppUser[]>({ queryKey: ['users'], queryFn: async () => (await api.get('/admin/users')).data.items })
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
    mutationFn: async ({ task, status }: { task: LifecycleTask; status: string }) => api.post(`/admin/lifecycle-tasks/${task.id}/status`, { expectedVersion: task.version, status, completionNote: status === 'completed' ? '管理员标记完成' : '' }),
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
      <Tabs
        items={[
          {
            key: 'tasks',
            label: `入离职待办 (${tasks.data?.length || 0})`,
            children: (
              <Table
                rowKey="id"
                loading={tasks.isLoading}
                dataSource={tasks.data || []}
                columns={[
                  { title: '员工', dataIndex: 'employeeName' },
                  { title: '类型', dataIndex: 'cycle', render: (value: string) => <Tag color={value === 'onboarding' ? 'blue' : 'red'}>{cycleLabel(value)}</Tag> },
                  { title: '任务', dataIndex: 'title' },
                  { title: '任务类型', dataIndex: 'taskType', render: taskTypeLabel },
                  { title: '负责人', dataIndex: 'assigneeName', render: (value?: string) => value || '未指派' },
                  { title: '截止日', dataIndex: 'dueDate', render: formatDate },
                  { title: '状态', dataIndex: 'status', render: (value: string) => <StatusTag status={value} kind="task" /> },
                  { title: '操作', render: (_, item) => <Space wrap><Button size="small" onClick={() => { setAssigning(item); assignForm.setFieldsValue({ assigneeUserId: item.assigneeUserId }) }}>改派</Button>{item.status !== 'completed' && item.status !== 'cancelled' ? <Popconfirm title="标记任务完成？" onConfirm={() => updateTask.mutate({ task: item, status: 'completed' })}><Button size="small" type="primary">完成</Button></Popconfirm> : <Popconfirm title="重新打开任务？" onConfirm={() => updateTask.mutate({ task: item, status: 'open' })}><Button size="small">重开</Button></Popconfirm>}</Space> },
                ]}
              />
            ),
          },
          {
            key: 'templates',
            label: `角色模板 (${templates.data?.length || 0})`,
            children: (
              <>
                <Button type="primary" onClick={openCreateTemplate} style={{ marginBottom: 16 }}>新建角色模板</Button>
                <Table
                  rowKey="id"
                  loading={templates.isLoading}
                  dataSource={templates.data || []}
                  columns={[
                    { title: '模板名', dataIndex: 'name' },
                    { title: '说明', dataIndex: 'description' },
                    { title: '开通工具', render: (_, item) => item.items.length },
                    { title: '状态', dataIndex: 'isActive', render: (value: boolean) => <Tag color={value ? 'green' : 'default'}>{value ? '启用' : '停用'}</Tag> },
                    { title: '操作', render: (_, item) => <Button size="small" onClick={() => openEditTemplate(item)}>编辑</Button> },
                  ]}
                />
              </>
            ),
          },
        ]}
      />

      <Modal title={editingTemplate ? '编辑角色模板' : '新建角色模板'} open={templateOpen} onCancel={() => setTemplateOpen(false)} onOk={() => templateForm.submit()} confirmLoading={saveTemplate.isPending} width={820}>
        <Form form={templateForm} layout="vertical" initialValues={{ isActive: true }} onFinish={(values) => saveTemplate.mutate(values)}>
          <Form.Item name="name" label="模板名称" rules={[{ required: true }]}><Input placeholder="例如：研发工程师" /></Form.Item>
          <Form.Item name="description" label="说明"><Input.TextArea rows={2} /></Form.Item>
          <Form.Item name="isActive" label="启用" valuePropName="checked"><Input type="checkbox" /></Form.Item>
          <Form.List name="items">
            {(fields, { add, remove }) => (
              <>
                {fields.map((field) => (
                  <div key={field.key} style={{ border: '1px solid #f0f0f0', padding: 16, marginBottom: 12, borderRadius: 6 }}>
                    <Form.Item name={[field.name, 'tool']} label="工具" rules={[{ required: true }]}><Input placeholder="ChatGPT / Claude / Codex" /></Form.Item>
                    <Form.Item name={[field.name, 'planName']} label="套餐"><Input placeholder="Team / Pro" /></Form.Item>
                    <Form.Item name={[field.name, 'strategy']} label="开通策略"><Select options={[{ value: 'reuse_or_create', label: '优先复用，否则新建' }, { value: 'reuse_only', label: '只复用现有账号' }, { value: 'create_new', label: '新开账号' }]} /></Form.Item>
                    <Form.Item name={[field.name, 'taskTitle']} label="任务标题" rules={[{ required: true }]}><Input placeholder="开通 ChatGPT Team" /></Form.Item>
                    <Form.Item name={[field.name, 'instructions']} label="任务说明"><Input.TextArea rows={2} /></Form.Item>
                    <Button danger onClick={() => remove(field.name)}>删除该项</Button>
                  </div>
                ))}
                <Button onClick={() => add({ tool: '', strategy: 'reuse_or_create', taskTitle: '' })}>添加账号项</Button>
              </>
            )}
          </Form.List>
          <Form.Item name="sortOrder" label="排序顺序"><InputNumber min={0} /></Form.Item>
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
