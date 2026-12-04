import type { ReactNode } from 'react'
import { Statistic } from 'antd'

interface Props {
  title: string
  value: string | number
  suffix?: ReactNode
  note?: ReactNode
  tone?: 'default' | 'warn' | 'danger'
  extra?: ReactNode
}

export default function MetricCard({ title, value, suffix, note, tone = 'default', extra }: Props) {
  return (
    <div className={`metric-card${tone === 'default' ? '' : ` tone-${tone}`}`}>
      {extra ? <div className="metric-extra">{extra}</div> : null}
      <Statistic title={title} value={value} suffix={suffix} />
      {note ? <div className="metric-note">{note}</div> : null}
    </div>
  )
}
