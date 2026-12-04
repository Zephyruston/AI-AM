import { useEffect } from 'react'
import { Alert, Button, Card, Form, Input, Typography, message } from 'antd'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../auth'
import { errorMessage } from '../api'

export default function LoginPage() {
  const { principal, login } = useAuth()
  const navigate = useNavigate()
  useEffect(() => {
    if (principal) navigate('/', { replace: true })
  }, [principal, navigate])

  const onFinish = async (values: { username: string; password: string }) => {
    try {
      await login(values.username, values.password)
      navigate('/', { replace: true })
    } catch (error) {
      message.error(errorMessage(error))
    }
  }

  return (
    <div style={{ minHeight: '100vh', display: 'grid', placeItems: 'center', background: '#f0f2f5', padding: 20 }}>
      <Card style={{ width: 420, maxWidth: '100%' }}>
        <Typography.Title level={3}>AI 账号管理</Typography.Title>
        <Typography.Paragraph type="secondary">登录后查看你有权使用的 AI 账号与待办。</Typography.Paragraph>
        <Alert type="info" showIcon message="密码由公司本地账号体系验证；本系统不保存任何 AI 账号密码。" style={{ marginBottom: 20 }} />
        <Form layout="vertical" onFinish={onFinish} requiredMark={false}>
          <Form.Item name="username" label="用户名" rules={[{ required: true, message: '请输入用户名' }]}>
            <Input autoComplete="username" placeholder="用户名" />
          </Form.Item>
          <Form.Item name="password" label="密码" rules={[{ required: true, message: '请输入密码' }]}>
            <Input.Password autoComplete="current-password" placeholder="密码" />
          </Form.Item>
          <Button type="primary" htmlType="submit" block>登录</Button>
        </Form>
      </Card>
    </div>
  )
}
