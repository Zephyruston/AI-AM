import { useState } from 'react'
import { Card, Col, DatePicker, Row, Statistic, Table } from 'antd'
import { useQuery } from '@tanstack/react-query'
import dayjs from 'dayjs'
import { api } from '../api'
import PageHeader from '../components/PageHeader'
import type { MonthlyReport } from '../types'
import { formatMoney } from '../utils'

export default function ReportsPage() {
  const [month, setMonth] = useState(dayjs().format('YYYY-MM'))
  const report = useQuery<MonthlyReport>({
    queryKey: ['monthly-report', month],
    queryFn: async () => (await api.get(`/admin/reports/monthly?month=${month}`)).data.report,
  })
  const data = report.data
  return (
    <>
      <PageHeader title="费用报表" subtitle="预算按月汇总，实际支出按付款月统计；共享费用默认均摊给当期有效使用人。" extra={<DatePicker picker="month" value={dayjs(month)} onChange={(value) => value && setMonth(value.format('YYYY-MM'))} />} />
      <Row gutter={[16, 16]}>
        <Col xs={24} md={8}><Card><Statistic title="月度预算" value={formatMoney(data?.totalBudgetFen || 0)} /></Card></Col>
        <Col xs={24} md={8}><Card><Statistic title="实际支出" value={formatMoney(data?.totalActualFen || 0)} /></Card></Col>
        <Col xs={24} md={8}><Card><Statistic title="未分摊成本" value={formatMoney(data?.unallocatedActualFen || 0)} /></Card></Col>
      </Row>
      <Card title="按人统计" style={{ marginTop: 16 }}>
        <Table rowKey="key" loading={report.isLoading} dataSource={data?.byPerson || []} pagination={false} columns={[{ title: '员工', dataIndex: 'label' }, { title: '预算', dataIndex: 'budgetFen', render: formatMoney }, { title: '实际支出', dataIndex: 'actualFen', render: formatMoney }]} />
      </Card>
      <Card title="按工具统计" style={{ marginTop: 16 }}>
        <Table rowKey="key" loading={report.isLoading} dataSource={data?.byTool || []} pagination={false} columns={[{ title: '工具', dataIndex: 'label' }, { title: '预算', dataIndex: 'budgetFen', render: formatMoney }, { title: '实际支出', dataIndex: 'actualFen', render: formatMoney }]} />
      </Card>
    </>
  )
}
