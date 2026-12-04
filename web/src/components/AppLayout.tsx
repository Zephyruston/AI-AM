import { useMemo, useState } from 'react'
import { Badge, Button, Dropdown, Layout, Menu, Space, Typography, type MenuProps } from 'antd'
import {
  BarChartOutlined,
  BellOutlined,
  CloudServerOutlined,
  DashboardOutlined,
  LaptopOutlined,
  LoginOutlined,
  LogoutOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  SettingOutlined,
  SwapOutlined,
  TeamOutlined,
  UserOutlined,
} from '@ant-design/icons'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { api } from '../api'
import { useAuth } from '../auth'
import type { Notification } from '../types'

const menuItems: MenuProps['items'] = [
  { key: '/', icon: <DashboardOutlined />, label: '仪表盘' },
  { key: '/accounts', icon: <CloudServerOutlined />, label: 'AI 账号' },
  { key: '/employees', icon: <TeamOutlined />, label: '人员', admin: true },
  { key: '/devices', icon: <LaptopOutlined />, label: '电脑设备', admin: true },
  { key: '/lifecycle', icon: <SwapOutlined />, label: '入离职流程', admin: true },
  { key: '/reports', icon: <BarChartOutlined />, label: '费用报表', admin: true },
  { key: '/notifications', icon: <BellOutlined />, label: '站内通知' },
  { key: '/admin', icon: <SettingOutlined />, label: '系统管理', admin: true },
] as MenuProps['items']

export default function AppLayout() {
  const [collapsed, setCollapsed] = useState(false)
  const { principal, logout } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const { data: notifications = [] } = useQuery<Notification[]>({
    queryKey: ['notifications'],
    queryFn: async () => (await api.get('/me/notifications')).data.items || [],
    refetchInterval: 60_000,
  })
  const unread = (notifications || []).filter((item) => !item.readAt).length
  const selectedKey = useMemo(() => {
    if (location.pathname.startsWith('/accounts/')) return '/accounts'
    return location.pathname
  }, [location.pathname])
  const visibleItems = (menuItems || []).filter((item) => {
    if (!item) return false
    const adminOnly = 'admin' in item && Boolean(item.admin)
    return !adminOnly || principal?.role === 'admin'
  })

  const handleLogout = async () => {
    await logout()
    navigate('/login')
  }

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Layout.Sider trigger={null} collapsible collapsed={collapsed}>
        <div style={{ height: 56, display: 'flex', alignItems: 'center', justifyContent: 'center', color: '#fff', fontWeight: 700, whiteSpace: 'nowrap' }}>
          {collapsed ? 'AI' : 'AI 账号管理'}
        </div>
        <Menu theme="dark" mode="inline" selectedKeys={[selectedKey]} items={visibleItems} onClick={({ key }) => navigate(key)} />
      </Layout.Sider>
      <Layout>
        <Layout.Header style={{ background: '#fff', display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0 20px' }}>
          <Button type="text" icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />} onClick={() => setCollapsed(!collapsed)} />
          <Space size="large">
            <Button type="text" icon={<Badge count={unread} size="small"><BellOutlined /></Badge>} onClick={() => navigate('/notifications')}>通知</Button>
            <Dropdown menu={{ items: [{ key: 'logout', icon: <LogoutOutlined />, label: '退出登录' }], onClick: handleLogout }}>
              <Button type="text" icon={<UserOutlined />}>{principal?.displayName || principal?.username}</Button>
            </Dropdown>
          </Space>
        </Layout.Header>
        <Layout.Content style={{ margin: 20, padding: 24, background: '#fff', borderRadius: 8, minHeight: 280 }}>
          <Outlet />
        </Layout.Content>
        <Layout.Footer style={{ textAlign: 'center' }}>
          <Typography.Text type="secondary">AI-AM · 公司 AI 账号一台账</Typography.Text>
        </Layout.Footer>
      </Layout>
    </Layout>
  )
}
