import type { ChargeStatus, ContractVersionStatus, EntryKind, LedgerEntry } from '@/api/contractOps'
import { Badge, type Tone } from '@/ui'

/** Situação da cobrança no vocabulário do PRD (RF-006; D-13). Só apresentação. */
export const CHARGE_STATUS: Record<ChargeStatus, { label: string; tone: Tone }> = {
  a_vencer: { label: 'Pendente', tone: 'info' },
  vencida: { label: 'Em atraso', tone: 'danger' },
  paga: { label: 'Paga', tone: 'ok' },
  isenta: { label: 'Isenta', tone: 'neutral' },
  cancelada: { label: 'Cancelada', tone: 'neutral' },
}

export function ChargeStatusBadge({ status, partial }: { status: ChargeStatus; partial?: boolean }) {
  const s = CHARGE_STATUS[status] ?? { label: status, tone: 'neutral' as Tone }
  return (
    <span className="row">
      <Badge tone={s.tone}>{s.label}</Badge>
      {partial && status !== 'paga' && <Badge tone="warn">Pagamento parcial</Badge>}
    </span>
  )
}

export const ENTRY_KIND: Record<EntryKind, string> = {
  pagamento: 'Pagamento recebido',
  ajuste: 'Desconto ou isenção',
  estorno: 'Estorno',
  marco: 'Alteração de contrato',
}

/** Pagamento estornado aparece como Estornado no histórico (D-13: Refunded). */
export function EntryStatusBadge({ entry }: { entry: LedgerEntry }) {
  if (entry.reversed) return <Badge tone="warn">Estornado</Badge>
  if (entry.kind === 'pagamento') return <Badge tone="ok">Recebido</Badge>
  if (entry.kind === 'ajuste') return <Badge tone="info">Aplicado</Badge>
  return <Badge tone="neutral">Registro</Badge>
}

export const CONTRACT_VERSION_STATUS: Record<ContractVersionStatus, { label: string; tone: Tone }> = {
  vigente: { label: 'Vigente', tone: 'ok' },
  substituido: { label: 'Substituída por nova versão', tone: 'neutral' },
  encerrado: { label: 'Encerrado', tone: 'danger' },
  renovado: { label: 'Renovado', tone: 'info' },
}

/** Meios de pagamento para a identificação da origem (RF-006 regra 2). */
export const PAYMENT_METHODS = ['PIX', 'Boleto', 'Transferência (TED)', 'Cartão', 'Depósito', 'Outro'] as const
