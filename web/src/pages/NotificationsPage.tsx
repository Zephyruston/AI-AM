import { Badge, Button, Card, Empty, List, Space, Tag, Typography, message } from 'antd'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { api, errorMessage } from '../api'
import PageHeader from '../components/PageHeader'
import type { Notification } from '../types'
import { formatDateTime, notificationBody, notificationTypeLabel } from '../utils'

export default function NotificationsPage() {
  const queryClient = useQueryClient()
  const notifications = useQuery<Notification[]>({ queryKey: ['notifications'], queryFn: async () => (await api.get('/me/notifications')).data.items })
  const markRead = useMutation({
    mutationFn: async (id: string) => api.post(`/me/notifications/${id}/read`),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['notifications'] }),
    onError: (error) => message.error(errorMessage(error)),
  })
  return (
    <>
      <PageHeader title="站内通知" subtitle="续费、闲置、重复购买、离职风险和任务提醒都会汇总在这里。" />
      <Card>
        <List
          loading={notifications.isLoading}
          dataSource={notifications.data || []}
          locale={{ emptyText: <Empty description="暂无通知" /> }}
          renderItem={(item) => (
            <List.Item
              actions={[!item.readAt ? <Button size="small" onClick={() => markRead.mutate(item.id)}>标记已读</Button> : null]}
            >
              <List.Item.Meta
                title={<Space><Badge dot={!item.readAt} status={item.readAt ? 'default' : 'processing'}>{item.title}</Badge><Tag>{notificationTypeLabel(item.type)}</Tag></Space>}
                description={<><Typography.Paragraph style={{ marginBottom: 4 }}>{notificationBody(item.body, item.type)}</Typography.Paragraph><Typography.Text type="secondary">{formatDateTime(item.createdAt)}</Typography.Text>{item.link ? <div><Link to={item.link}>查看详情</Link></div> : null}</>}
              />
            </List.Item>
          )}
        />
      </Card>
    </>
  )
}
