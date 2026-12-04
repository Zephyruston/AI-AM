import { useMemo, useState } from 'react'
import { Button, Card, Empty, Segmented, message } from 'antd'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { api, errorMessage } from '../api'
import PageHeader from '../components/PageHeader'
import type { Notification } from '../types'
import { formatDateTime, notificationBody, notificationTypeLabel } from '../utils'

type Filter = 'all' | 'unread' | 'renewal_due' | 'account_flag'

export default function NotificationsPage() {
  const queryClient = useQueryClient()
  const [filter, setFilter] = useState<Filter>('all')
  const notifications = useQuery<Notification[]>({ queryKey: ['notifications'], queryFn: async () => (await api.get('/me/notifications')).data.items || [] })
  const items = notifications.data || []
  const unread = items.filter((item) => !item.readAt).length
  const filtered = useMemo(() => items.filter((item) => {
    if (filter === 'all') return true
    if (filter === 'unread') return !item.readAt
    return item.type === filter
  }), [items, filter])
  const markRead = useMutation({
    mutationFn: async (id: string) => api.post(`/me/notifications/${id}/read`),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['notifications'] }),
    onError: (error) => message.error(errorMessage(error)),
  })
  return (
    <>
      <PageHeader title="站内通知" subtitle="续费、闲置、重复购买、离职风险和任务提醒都会汇总在这里。" />
      <div className="page-body">
        <Card>
          <div className="section-toolbar">
            <Segmented
              value={filter}
              onChange={(value) => setFilter(value as Filter)}
              options={[
                { value: 'all', label: `全部 ${items.length}` },
                { value: 'unread', label: `未读 ${unread}` },
                { value: 'renewal_due', label: '续费提醒' },
                { value: 'account_flag', label: '账号异常' },
              ]}
            />
            <div className="summary-line"><span>共 <b>{filtered.length}</b> 条通知</span></div>
          </div>
          {filtered.length ? (
            <div className="notification-feed">
              {filtered.map((item) => (
                <article className={`notification-item${item.readAt ? '' : ' unread'}`} key={item.id}>
                  <span className="notification-dot" />
                  <div className="notification-main">
                    <div className="notification-title">
                      <span>{item.title}</span>
                      {!item.title.includes(notificationTypeLabel(item.type)) ? <span className="type-chip">{notificationTypeLabel(item.type)}</span> : null}
                    </div>
                    <p className="notification-body">{notificationBody(item.body, item.type)}</p>
                    <div className="notification-meta">
                      <span>{formatDateTime(item.createdAt)}</span>
                      {item.link ? <Link to={item.link}>查看详情</Link> : null}
                    </div>
                  </div>
                  {!item.readAt ? (
                    <div className="notification-actions">
                      <Button size="small" type="text" onClick={() => markRead.mutate(item.id)}>标记已读</Button>
                    </div>
                  ) : null}
                </article>
              ))}
            </div>
          ) : (
            <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={filter === 'unread' ? '没有未读通知' : '暂无通知'} style={{ padding: '32px 0' }} />
          )}
        </Card>
      </div>
    </>
  )
}
