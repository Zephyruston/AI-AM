import { useMemo, useState, type ReactNode } from 'react'
import { Badge, Button, Dropdown, Layout, Menu, Tooltip, type MenuProps } from 'antd'
import {
  BarChartOutlined,
  BellOutlined,
  CloudServerOutlined,
  DashboardOutlined,
  DownOutlined,
  LaptopOutlined,
  LockOutlined,
  LogoutOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  SettingOutlined,
  SwapOutlined,
  TeamOutlined,
} from '@ant-design/icons'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { api } from '../api'
import logo from '../assets/logo.svg'
import { useAuth } from '../auth'
import type { Notification } from '../types'

interface NavItem {
  key: string
  icon: ReactNode
  label: string
  admin?: boolean
}

const navGroups: Array<{ label: string; items: NavItem[] }> = [
  {
    label: '总览',
    items: [
      { key: '/', icon: <DashboardOutlined />, label: '仪表盘' },
      { key: '/accounts', icon: <CloudServerOutlined />, label: 'AI 账号' },
    ],
  },
  {
    label: '运营',
    items: [
      { key: '/employees', icon: <TeamOutlined />, label: '人员', admin: true },
      { key: '/devices', icon: <LaptopOutlined />, label: '电脑设备', admin: true },
      { key: '/lifecycle', icon: <SwapOutlined />, label: '入离职流程', admin: true },
    ],
  },
  {
    label: '财务',
    items: [{ key: '/reports', icon: <BarChartOutlined />, label: '费用报表', admin: true }],
  },
  {
    label: '系统',
    items: [
      { key: '/notifications', icon: <BellOutlined />, label: '站内通知' },
      { key: '/admin', icon: <SettingOutlined />, label: '系统管理', admin: true },
    ],
  },
]

const pageTitles: Record<string, string> = {
  '/': '仪表盘',
  '/accounts': 'AI 账号',
  '/employees': '人员',
  '/devices': '电脑设备',
  '/lifecycle': '入离职流程',
  '/reports': '费用报表',
  '/notifications': '站内通知',
  '/admin': '系统管理',
}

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
  const currentTitle = location.pathname.startsWith('/accounts/') ? '账号详情' : pageTitles[location.pathname] || '工作台'
  const menuItems = useMemo(
    () => navGroups
      .map((group) => {
        const children = group.items
          .filter((item) => !item.admin || principal?.role === 'admin')
          .map((item) => ({ key: item.key, icon: item.icon, label: item.label }))
        return children.length ? { type: 'group' as const, label: group.label, children } : null
      })
      .filter((item): item is NonNullable<typeof item> => item !== null),
    [principal?.role],
  )
  const initial = (principal?.displayName || principal?.username || 'A').slice(0, 1).toUpperCase()

  const handleNavigate = (key: string) => {
    navigate(key)
    if (window.matchMedia('(max-width: 992px)').matches) setCollapsed(true)
  }

  const handleLogout = async () => {
    await logout()
    navigate('/login')
  }

  return (
    <Layout className="app-shell">
      <Layout.Sider
        className="app-sider"
        theme="light"
        width={236}
        collapsedWidth={0}
        trigger={null}
        collapsible
        collapsed={collapsed}
        breakpoint="lg"
        onBreakpoint={(broken) => setCollapsed(broken)}
      >
        <div className="brand" onClick={() => handleNavigate('/')} role="button" tabIndex={0}>
          <img className="brand-logo" src={logo} alt="" />
          {!collapsed ? (
            <div className="brand-text">
              <div className="brand-name">AI 账号管理</div>
              <div className="brand-sub">公司账本 · AI-AM</div>
            </div>
          ) : null}
        </div>
        <Menu
          mode="inline"
          theme="light"
          selectedKeys={[selectedKey]}
          items={menuItems as MenuProps['items']}
          onClick={({ key }) => handleNavigate(key)}
        />
        {!collapsed ? (
          <div className="sider-foot">
            <div className="sider-note">
              <LockOutlined />
              <div><b>不保存 AI 密码</b><span>只记录密码管理器条目与保险库路径。</span></div>
            </div>
          </div>
        ) : null}
      </Layout.Sider>
      <Layout>
        <Layout.Header className="app-header">
          <div className="header-left">
            <Button
              type="text"
              className="sider-toggle"
              icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
              onClick={() => setCollapsed(!collapsed)}
              aria-label={collapsed ? '展开导航' : '收起导航'}
            />
            <div className="header-crumb">
              <span className="crumb-prefix">公司账本</span>
              <span className="sep">/</span>
              <b>{currentTitle}</b>
            </div>
          </div>
          <div className="header-actions">
            <Tooltip title="站内通知">
              <button className="header-icon-btn" onClick={() => navigate('/notifications')} aria-label="站内通知">
                <Badge count={unread} size="small" offset={[2, -2]}><BellOutlined /></Badge>
              </button>
            </Tooltip>
            <Dropdown
              menu={{
                items: [
                  { key: 'identity', label: <span className="muted">{principal?.username}</span>, disabled: true },
                  { type: 'divider' },
                  { key: 'logout', icon: <LogoutOutlined />, label: '退出登录', onClick: handleLogout },
                ],
              }}
              placement="bottomRight"
            >
              <button className="header-user">
                <span className="avatar-sm">{initial}</span>
                <span className="name">{principal?.displayName || principal?.username}</span>
                <DownOutlined />
              </button>
            </Dropdown>
          </div>
        </Layout.Header>
        <Layout.Content className="app-content">
          <div className="content-wrap"><Outlet /></div>
        </Layout.Content>
        <Layout.Footer className="app-footer">AI-AM · 公司 AI 账号一台账</Layout.Footer>
      </Layout>
    </Layout>
  )
}
