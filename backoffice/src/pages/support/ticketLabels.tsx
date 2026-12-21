import { TICKET_CATEGORY_LABELS, TICKET_PRIORITY_LABELS, TICKET_STATUS_LABELS, type TicketEvent, type TicketPriority, type TicketStatus } from '@/api/support'
import { Badge, type Tone } from '@/ui'

const STATUS_TONES: Record<TicketStatus, Tone> = {
  open: 'info',
  in_progress: 'warn',
  waiting_customer: 'neutral',
  resolved: 'ok',
  closed: 'neutral',
}

const PRIORITY_TONES: Record<TicketPriority, Tone> = {
  low: 'neutral',
  medium: 'info',
  high: 'warn',
  critical: 'danger',
}

export const STATUS_ORDER: TicketStatus[] = ['open', 'in_progress', 'waiting_customer', 'resolved', 'closed']
export const PRIORITY_ORDER: TicketPriority[] = ['low', 'medium', 'high', 'critical']

export function TicketStatusBadge({ status }: { status: TicketStatus }) {
  return <Badge tone={STATUS_TONES[status] ?? 'neutral'}>{TICKET_STATUS_LABELS[status] ?? status}</Badge>
}

export function TicketPriorityBadge({ priority }: { priority: TicketPriority }) {
  return <Badge tone={PRIORITY_TONES[priority] ?? 'neutral'}>{TICKET_PRIORITY_LABELS[priority] ?? priority}</Badge>
}

export const categoryLabel = (c: string) => TICKET_CATEGORY_LABELS[c] ?? c

export const EVENT_LABELS: Record<string, string> = {
  criado: 'Chamado aberto',
  edicao: 'Dados alterados',
  status: 'Status alterado',
  prioridade: 'Prioridade alterada',
  responsavel: 'Responsável alterado',
  observacao: 'Observação interna',
}

/** Detalhe do evento com os códigos traduzidos ("open → closed" vira "Aberto → Fechado"). */
export function eventDetail(e: TicketEvent): string {
  const map: Record<string, string> | undefined =
    e.kind === 'status' ? TICKET_STATUS_LABELS : e.kind === 'prioridade' ? TICKET_PRIORITY_LABELS : undefined
  if (!map) return e.detail
  return e.detail
    .split(' → ')
    .map((p) => map[p.trim()] ?? p)
    .join(' → ')
}
