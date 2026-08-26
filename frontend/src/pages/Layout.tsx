import { Avatar, Button, Dropdown, Grid, Layout as AntLayout, Menu, Space } from 'antd'
import { MenuOutlined, UserOutlined } from '@ant-design/icons'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useAuthStore } from '@/stores/authStore'

const allItems = [
  { key: '/dashboard', label: '调度概览' },
  { key: '/substations', label: '站点拓扑' },
  { key: '/plans', label: '计划编排' },
  { key: '/permits', label: '许可审核' },
  { key: '/execution', label: '执行回执' },
  { key: '/audit', label: '审计日志' },
  { key: '/profile', label: '个人中心' },
]

export default function Layout() {
  const location = useLocation()
  const navigate = useNavigate()
  const screens = Grid.useBreakpoint()
  const mobile = !screens.md
  const user = useAuthStore((state) => state.user)
  const logout = useAuthStore((state) => state.logout)
  const items = allItems.filter((item) => item.key !== '/audit' || ['admin', 'safety_manager'].includes(user?.role || ''))
  const selected = items.find((item) => location.pathname.startsWith(item.key))?.key || '/dashboard'

  return (
    <AntLayout style={{ minHeight: '100vh' }}>
      <AntLayout.Header style={{ display: 'flex', alignItems: 'center', gap: mobile ? 8 : 20, padding: mobile ? '0 12px' : '0 24px', background: '#102a43' }}>
        <div
          style={{ color: '#fff', fontSize: mobile ? 16 : 18, fontWeight: 700, cursor: 'pointer', whiteSpace: 'nowrap' }}
          onClick={() => navigate('/dashboard')}
        >
          {mobile ? '倒闸许可' : '变电站倒闸许可编排'}
        </div>
        {mobile ? <div style={{ flex: 1 }} /> : <Menu
          theme="dark"
          mode="horizontal"
          selectedKeys={[selected]}
          items={items}
          style={{ flex: 1, minWidth: 0, background: '#102a43' }}
          onClick={({ key }) => navigate(key)}
        />}
        {mobile && <Dropdown menu={{ items, selectedKeys: [selected], onClick: ({ key }) => navigate(key) }} trigger={['click']}>
          <Button type="text" aria-label="打开导航" icon={<MenuOutlined style={{ color: '#fff' }} />} />
        </Dropdown>}
        <Dropdown menu={{ items: [{ key: 'logout', label: '退出登录', onClick: () => { logout(); navigate('/login') } }] }}>
          <Space style={{ color: '#fff', cursor: 'pointer', minWidth: 0 }}>
            <Avatar size="small" icon={<UserOutlined />} src={user?.avatar} />
            {!mobile && <span>{user?.name || user?.phone}</span>}
          </Space>
        </Dropdown>
      </AntLayout.Header>
      <AntLayout.Content style={{ padding: mobile ? 12 : 24, minWidth: 0 }}>
        <Outlet />
      </AntLayout.Content>
    </AntLayout>
  )
}
