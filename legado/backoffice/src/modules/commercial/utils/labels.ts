import type { Tone } from '@/components'
import type { ChargeStatus, Contract, ContractStatus, EntryKind, ProposalStatus } from '../types'

/** Rótulos e tons de exibição. Só apresentação: nenhuma regra de negócio. */

export const CHARGE_STATUS: Record<ChargeStatus, { label: string; tone: Tone }> = {
  a_vencer: { label: 'A vencer', tone: 'info' },
  vencida: { label: 'Vencida', tone: 'danger' },
  paga: { label: 'Paga', tone: 'ok' },
  isenta: { label: 'Isenta', tone: 'neutral' },
  cancelada: { label: 'Cancelada', tone: 'neutral' },
}

export const CONTRACT_STATUS: Record<ContractStatus, { label: string; tone: Tone }> = {
  vigente: { label: 'Vigente', tone: 'ok' },
  substituido: { label: 'Substituído por nova versão', tone: 'neutral' },
  encerrado: { label: 'Encerrado', tone: 'danger' },
  renovado: { label: 'Renovado', tone: 'info' },
}

export const FINANCE_STATUS: Record<string, { label: string; tone: Tone }> = {
  em_dia: { label: 'Em dia', tone: 'ok' },
  em_atraso: { label: 'Em atraso', tone: 'danger' },
  sem_contrato: { label: 'Sem contrato', tone: 'neutral' },
}

export const ENTRY_KIND: Record<EntryKind, string> = {
  pagamento: 'Pagamento recebido',
  ajuste: 'Desconto/isenção',
  estorno: 'Estorno',
  marco: 'Alteração de contrato',
}

export const PROPOSAL_STATUS: Record<ProposalStatus | 'vencida', { label: string; tone: Tone }> = {
  rascunho: { label: 'Rascunho', tone: 'neutral' },
  enviada: { label: 'Enviada', tone: 'info' },
  vencida: { label: 'Vencida', tone: 'warn' },
  aceita: { label: 'Aceita', tone: 'ok' },
  recusada: { label: 'Recusada', tone: 'danger' },
}

/** Proposta enviada com a validade passada aparece como vencida (o backend manda `expired`). */
export function shownProposalStatus(p: { status: ProposalStatus; expired: boolean }): ProposalStatus | 'vencida' {
  return p.status === 'enviada' && p.expired ? 'vencida' : p.status
}

/** Níveis comerciais (os ids vêm do backend: domain/school). */
export const PACKAGES: { id: string; label: string; description: string }[] = [
  { id: 'core', label: 'Core', description: 'Planejamento, avaliações e banco de questões com IA.' },
  { id: 'gestao', label: 'Gestão', description: 'Tudo do Core, mais o módulo de gestão escolar.' },
]

export const LETRAMENTO_LABEL = 'Letramento'

export function packageLabel(pkg: string): string {
  return PACKAGES.find((p) => p.id === pkg)?.label ?? pkg
}

export function planLabel(t: { package: string; fluency: boolean }): string {
  return t.fluency ? `${packageLabel(t.package)} + ${LETRAMENTO_LABEL}` : packageLabel(t.package)
}

export const MODE_LABEL: Record<string, string> = {
  por_professor: 'Por professor',
  valor_fechado: 'Valor fechado',
}

/** Periodicidade do contrato: anual quando o backend guarda valor anual. */
export function contractPeriodicity(c: Pick<Contract, 'annual_cents'>): 'Anual' | 'Mensal' {
  return c.annual_cents > 0 ? 'Anual' : 'Mensal'
}

/** "2026-03" → "mar/2026". */
export function monthShort(period: string): string {
  const [y, m] = period.split('-')
  const names = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez']
  const n = names[Number(m) - 1]
  return n ? `${n}/${y}` : period
}

export const proposalNumber = (n: number) => String(n).padStart(4, '0')

export const plural = (n: number, one: string, many: string) => `${n.toLocaleString('pt-BR')} ${n === 1 ? one : many}`
