import type { OrgStatus } from '@/api/organizations'
import { ORG_STATUS_LABELS } from '@/api/organizations'
import { FINANCE_LABELS } from '@/api/schools'
import { Badge, type Tone } from '@/ui'

const ORG_TONES: Record<OrgStatus, Tone> = { prospect: 'neutral', onboarding: 'info', active: 'ok', suspended: 'warn', canceled: 'danger' }

export function OrgStatusBadge({ status }: { status: OrgStatus }) {
  return <Badge tone={ORG_TONES[status]}>{ORG_STATUS_LABELS[status] ?? status}</Badge>
}

export function FinanceBadge({ value }: { value: string }) {
  const tone: Tone = value === 'em_atraso' ? 'danger' : value === 'em_dia' ? 'ok' : 'neutral'
  return <Badge tone={tone}>{FINANCE_LABELS[value] ?? value}</Badge>
}

export function SchoolStatusBadge({ status }: { status: string }) {
  return status === 'suspended' ? <Badge tone="warn">Suspensa</Badge> : <Badge tone="ok">Ativa</Badge>
}
