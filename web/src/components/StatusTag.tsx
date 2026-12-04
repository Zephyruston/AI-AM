import { statusLabel, type StatusKind } from '../utils'

type Tone = 'ok' | 'warn' | 'info' | 'danger' | 'muted'

function statusTone(status: string): Tone {
  switch (status) {
    case 'active':
    case 'paid':
    case 'completed':
    case 'resolved':
      return 'ok'
    case 'open':
      return 'warn'
    case 'in_progress':
      return 'info'
    case 'offboarded':
    case 'voided':
      return 'danger'
    default:
      return 'muted'
  }
}

export default function StatusTag({ status, kind }: { status: string; kind?: StatusKind }) {
  return (
    <span className={`status-pill ${statusTone(status)}`}>
      <i />
      {statusLabel(status, kind)}
    </span>
  )
}
