import { useState } from 'react'
import { Card, DatePicker, Empty, Table, type TableColumnsType } from 'antd'
import { useQuery } from '@tanstack/react-query'
import dayjs from 'dayjs'
import { api } from '../api'
import MetricCard from '../components/MetricCard'
import PageHeader from '../components/PageHeader'
import type { MonthlyReport, ReportRow } from '../types'
import { formatMoney } from '../utils'

function usageOf(row: ReportRow) {
  if (row.budgetFen <= 0) return null
  return Math.round((row.actualFen / row.budgetFen) * 100)
}

function ReportTable({ rows, loading }: { rows: ReportRow[]; loading: boolean }) {
  const maxActual = Math.max(...rows.map((item) => item.actualFen), 1)
  const totalBudget = rows.reduce((sum, item) => sum + item.budgetFen, 0)
  const totalActual = rows.reduce((sum, item) => sum + item.actualFen, 0)
  const columns: TableColumnsType<ReportRow> = [
    { title: '名称', dataIndex: 'label', render: (value: string) => <b style={{ color: 'var(--ink)', fontWeight: 600 }}>{value || '-'}</b> },
    { title: '预算', dataIndex: 'budgetFen', width: 110, align: 'right', render: (value: number) => <span className="money">{formatMoney(value)}</span> },
    {
      title: '实际支出',
      dataIndex: 'actualFen',
      width: 190,
      render: (value: number, row) => (
        <div className="report-cell">
          <span className="money" style={{ fontWeight: 600, color: value > row.budgetFen && row.budgetFen > 0 ? 'var(--danger)' : 'var(--ink-2)' }}>{formatMoney(value)}</span>
          <span className="report-bar"><i className={value > row.budgetFen && row.budgetFen > 0 ? 'over' : ''} style={{ width: `${Math.max((value / maxActual) * 100, value > 0 ? 3 : 0)}%` }} /></span>
        </div>
      ),
    },
    {
      title: '使用率',
      width: 80,
      align: 'right',
      render: (_, row) => {
        const usage = usageOf(row)
        if (usage === null) return <span className="muted">-</span>
        return <span className={`usage ${usage > 100 ? 'over' : ''}`}>{usage}%</span>
      },
    },
  ]
  return (
    <>
      <Table
        rowKey="key"
        loading={loading}
        dataSource={rows}
        pagination={false}
        scroll={{ x: 480 }}
        locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="本月暂无数据" /> }}
        columns={columns}
      />
      <div className="table-foot">
        <span>合计 {rows.length} 项</span>
        <span className="money">预算 {formatMoney(totalBudget)} · 实际 {formatMoney(totalActual)}</span>
      </div>
    </>
  )
}

export default function ReportsPage() {
  const [month, setMonth] = useState(dayjs().format('YYYY-MM'))
  const report = useQuery<MonthlyReport>({
    queryKey: ['monthly-report', month],
    queryFn: async () => (await api.get(`/admin/reports/monthly?month=${month}`)).data.report,
  })
  const data = report.data
  const budget = data?.totalBudgetFen || 0
  const actual = data?.totalActualFen || 0
  const usage = budget > 0 ? Math.round((actual / budget) * 100) : 0
  return (
    <>
      <PageHeader
        title="费用报表"
        subtitle="预算按月汇总，实际支出按付款月统计；共享费用默认均摊给当期有效使用人。"
        extra={<DatePicker picker="month" format="YYYY 年 M 月" value={dayjs(month)} onChange={(value) => value && setMonth(value.format('YYYY-MM'))} />}
      />
      <div className="page-body">
        <div className="metric-grid metric-grid-3">
          <MetricCard title="月度预算" value={formatMoney(budget)} note={`统计月份 ${dayjs(data?.month || month).format('YYYY 年 M 月')}`} />
          <MetricCard
            title="实际支出"
            value={formatMoney(actual)}
            note={<>预算使用 <span className={`delta ${usage > 100 ? 'warn' : 'neutral'}`}>{usage}%</span></>}
          />
          <MetricCard
            title="未分摊成本"
            value={formatMoney(data?.unallocatedActualFen || 0)}
            note="未归属到具体员工的付款"
          />
        </div>
        <div className="reports-grid">
          <Card title={<div>按人统计<p className="card-title-note">共享账号费用已按使用人均摊。</p></div>}>
            <ReportTable rows={data?.byPerson || []} loading={report.isLoading} />
          </Card>
          <Card title={<div>按工具统计<p className="card-title-note">用于判断工具集中度和续费优先级。</p></div>}>
            <ReportTable rows={data?.byTool || []} loading={report.isLoading} />
          </Card>
        </div>
      </div>
    </>
  )
}
