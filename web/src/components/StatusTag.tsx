import { Tag } from 'antd'
import { statusColor, statusLabel, type StatusKind } from '../utils'

export default function StatusTag({ status, kind }: { status: string; kind?: StatusKind }) {
  return <Tag color={statusColor(status)}>{statusLabel(status, kind)}</Tag>
}
