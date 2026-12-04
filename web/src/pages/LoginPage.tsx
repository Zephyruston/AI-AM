import { useEffect } from 'react'
import { Button, Form, Input, Typography, message } from 'antd'
import { useNavigate } from 'react-router-dom'
import { CloudServerOutlined, LockOutlined, SafetyCertificateOutlined, TeamOutlined } from '@ant-design/icons'
import { useAuth } from '../auth'
import { errorMessage } from '../api'
import logo from '../assets/logo.svg'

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
    <div className="login-page">
      <section className="login-brand">
        <div>
          <div className="login-wordmark">
            <img className="brand-logo" src={logo} alt="" />
            <span>AI 账号管理</span>
          </div>
          <div className="login-brand-copy" style={{ marginTop: 96 }}>
            <div className="login-eyebrow">公司 AI 账号台账</div>
            <h1>一本账管好<br />公司的 AI 账号</h1>
            <p>套餐、费用、续费、使用人和电脑登录都记在同一个地方。入职自动开通，离职自动交接，不用再靠表格和聊天记录。</p>
            <div className="login-points">
              <div className="login-point">
                <span className="login-point-ic"><CloudServerOutlined /></span>
                <div><b>每个账号都有归属</b><span>工具、套餐、付款人、使用人一目了然。</span></div>
              </div>
              <div className="login-point">
                <span className="login-point-ic"><TeamOutlined /></span>
                <div><b>跟着人走</b><span>入离职自动生成开通、回收和改密待办。</span></div>
              </div>
              <div className="login-point">
                <span className="login-point-ic"><SafetyCertificateOutlined /></span>
                <div><b>不保存 AI 密码</b><span>只记录密码管理器条目，凭据不进系统。</span></div>
              </div>
            </div>
          </div>
        </div>
        <div className="login-brand-foot">AI-AM · 面向约 20 人团队的单公司内部工具</div>
      </section>

      <section className="login-form-side">
        <div className="login-card">
          <div className="login-mobile-brand">
            <img className="brand-logo" src={logo} alt="" />
            <span>AI 账号管理</span>
          </div>
          <Typography.Title level={2} style={{ margin: 0, fontSize: 26, letterSpacing: '-.025em' }}>登录</Typography.Title>
          <p className="login-sub">使用公司本地账号登录，查看你有权使用的 AI 账号与待办。</p>
          <Form layout="vertical" onFinish={onFinish} requiredMark={false} size="large">
            <Form.Item name="username" label="用户名" rules={[{ required: true, message: '请输入用户名' }]}>
              <Input autoComplete="username" placeholder="用户名" />
            </Form.Item>
            <Form.Item name="password" label="密码" rules={[{ required: true, message: '请输入密码' }]}>
              <Input.Password autoComplete="current-password" placeholder="密码" />
            </Form.Item>
            <Button type="primary" htmlType="submit" block style={{ marginTop: 6 }}>登录</Button>
          </Form>
          <div className="login-security">
            <LockOutlined />
            <span>密码由公司本地账号体系验证；本系统不保存任何 AI 账号密码、API 密钥或验证码。</span>
          </div>
        </div>
      </section>
    </div>
  )
}
