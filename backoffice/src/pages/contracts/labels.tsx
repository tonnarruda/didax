import { CONTRACT_STATUS_LABELS, type ContractStatus2, type Periodicity, type Plan, type PlanTerms } from '@/api/commercial'
import type { ProposalStatus } from '@/api/contractOps'
import { Badge, Meter, type Tone } from '@/ui'
import { formatCents, formatNumber } from '@/utils/format'

/** Rótulos e tons do módulo de planos e contratos. Só apresentação. */

const STATUS_TONES: Record<ContractStatus2, Tone> = {
  draft: 'neutral',
  pending: 'info',
  active: 'ok',
  expired: 'warn',
  suspended: 'warn',
  canceled: 'danger',
  none: 'neutral',
}

export function ContractStatusBadge({ status }: { status: ContractStatus2 }) {
  return <Badge tone={STATUS_TONES[status] ?? 'neutral'}>{CONTRACT_STATUS_LABELS[status] ?? status}</Badge>
}

export const PACKAGES: { id: 'core' | 'gestao'; label: string; description: string }[] = [
  { id: 'core', label: 'Core', description: 'Planejamento, avaliações e banco de questões com IA.' },
  { id: 'gestao', label: 'Gestão', description: 'Tudo do Core, mais o módulo de gestão escolar.' },
]
export const packageLabel = (id: string) => PACKAGES.find((p) => p.id === id)?.label ?? id

/** Módulo adicional vendido à parte: no backend é "fluencia" (Letramento). */
export const ADDON_LETRAMENTO = 'fluencia'
export const LETRAMENTO_LABEL = 'Letramento'

export function planLevelLabel(pkg: string, letramento: boolean): string {
  return letramento ? `${packageLabel(pkg)} + ${LETRAMENTO_LABEL}` : packageLabel(pkg)
}

export const PERIODICITY_LABELS: Record<Periodicity, string> = {
  mensal: 'Mensal',
  trimestral: 'Trimestral',
  semestral: 'Semestral',
  anual: 'Anual',
}

export const MODE_LABEL: Record<string, string> = {
  por_aluno: 'Por aluno',
  valor_fechado: 'Valor fechado',
}

/** "R$ 12,00 por aluno/mês · mínimo R$ 1.500,00" ou "R$ 3.000,00 fixo/mês". */
export function priceLabel(t: PlanTerms): string {
  if (t.pricing === 'fixo') return `${formatCents(t.fixed_cents)} fixo/mês`
  if (t.pricing === 'por_correcao') return `${formatCents(t.price_per_correction_cents ?? 0)} por correção · mínimo ${formatNumber(t.min_corrections ?? 0)}/mês`
  const min = t.minimum_cents ? ` · mínimo ${formatCents(t.minimum_cents)}` : ''
  return `${formatCents(t.price_per_student_cents)} por aluno/mês${min}`
}

/** Valor mensal de referência do plano para a licença (espelha commercialplan.Terms.MonthlyCents). */
export function referenceCents(t: PlanTerms, students: number, discountCents: number): number {
  const base =
    t.pricing === 'fixo'
      ? t.fixed_cents
      : t.pricing === 'por_correcao'
        ? (t.min_corrections ?? 0) * (t.price_per_correction_cents ?? 0)
        : Math.max(students * t.price_per_student_cents, t.minimum_cents)
  return Math.max(0, base - discountCents)
}

/** Termos do plano na versão gravada no contrato (regra 8: preço novo não muda contrato). */
export function planTermsAt(plan: Plan, version: number): PlanTerms {
  return plan.versions.find((v) => v.version === version) ?? plan
}

export const PROPOSAL_STATUS: Record<ProposalStatus | 'vencida', { label: string; tone: Tone }> = {
  rascunho: { label: 'Rascunho', tone: 'neutral' },
  enviada: { label: 'Enviada', tone: 'info' },
  vencida: { label: 'Vencida', tone: 'warn' },
  aceita: { label: 'Aceita', tone: 'ok' },
  recusada: { label: 'Recusada', tone: 'danger' },
}

/** Situação mostrada nas listas: a aceita se divide em "falta contrato" e "contrato gerado" (próximo passo). */
export type ShownProposalStatus = ProposalStatus | 'vencida' | 'contratada'

export const SHOWN_PROPOSAL_STATUS: Record<ShownProposalStatus, { label: string; tone: Tone }> = {
  ...PROPOSAL_STATUS,
  aceita: { label: 'Aceita · falta contrato', tone: 'warn' },
  contratada: { label: 'Contrato gerado', tone: 'ok' },
}

export function shownProposalStatus(p: { status: ProposalStatus; expired: boolean; contract_id?: string }): ShownProposalStatus {
  if (p.status === 'aceita' && p.contract_id) return 'contratada'
  return p.status === 'enviada' && p.expired ? 'vencida' : p.status
}

export function ProposalStatusBadge({ p }: { p: { status: ProposalStatus; expired: boolean; contract_id?: string } }) {
  const s = SHOWN_PROPOSAL_STATUS[shownProposalStatus(p)]
  return <Badge tone={s.tone}>{s.label}</Badge>
}

export const proposalNumber = (n: number) => String(n).padStart(4, '0')

/** Licença: cadastrados × licenciados, com medidor e alerta de excesso (D-12, sem bloqueio). */
export function LicenseMeter({ l }: { l: { licensed: number; registered: number; active: number; percent: number; over: boolean } }) {
  if (!l.licensed) {
    return (
      <span className="license">
        <span className="small">{formatNumber(l.registered)} cadastrados</span>
        <span className="cell-sub">Licença não definida</span>
      </span>
    )
  }
  const tone = l.over ? 'danger' : l.percent >= 90 ? 'warn' : 'ok'
  return (
    <span className="license">
      <span className="small">
        {formatNumber(l.registered)} de {formatNumber(l.licensed)} · {formatNumber(l.active)} ativos
      </span>
      <Meter value={l.percent} tone={tone} label={`Uso da licença: ${l.percent}%`} />
      {l.over && <Badge tone="danger">Acima da licença ({l.percent}%)</Badge>}
    </span>
  )
}
