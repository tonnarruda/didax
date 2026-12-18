import { StatusBadge } from '@/components'
import { formatCents, formatDate, formatDateTime, formatNumber } from '@/utils/format'
import type { Contract, ContractView } from '../types'
import { CONTRACT_STATUS, FINANCE_STATUS, MODE_LABEL, contractPeriodicity, planLabel, plural } from '../utils/labels'

/** Termos vigentes do contrato (§3.4: plano, valor, periodicidade, vigência, situação, condições). */
export function ContractTerms({ contract: c, view }: { contract: Contract; view: ContractView }) {
  const st = CONTRACT_STATUS[c.status] ?? { label: c.status, tone: 'neutral' as const }
  const fin = FINANCE_STATUS[view.finance] ?? { label: view.finance, tone: 'neutral' as const }
  const annual = c.annual_cents > 0
  return (
    <dl className="dl">
      <div>
        <dt>Situação</dt>
        <dd>
          <StatusBadge tone={st.tone}>{st.label}</StatusBadge>{' '}
          {view.expired && <StatusBadge tone="danger">Vencido</StatusBadge>}
          {view.expiring && !view.expired && <StatusBadge tone="warn">Vencendo</StatusBadge>}
        </dd>
      </div>
      <div>
        <dt>Situação financeira</dt>
        <dd>
          <StatusBadge tone={fin.tone}>{fin.label}</StatusBadge>
        </dd>
      </div>
      <div>
        <dt>Plano contratado</dt>
        <dd>
          {planLabel(c)}
          <span className="cell-sub">{MODE_LABEL[c.mode] ?? c.mode}</span>
        </dd>
      </div>
      <div>
        <dt>Valor contratado (receita contratada)</dt>
        <dd>
          {annual ? `${formatCents(c.annual_cents)} por ano` : `${formatCents(c.monthly_cents)} por mês`}
          {annual && <span className="cell-sub">equivale a {formatCents(c.monthly_cents)} por mês</span>}
        </dd>
      </div>
      <div>
        <dt>Periodicidade</dt>
        <dd>{contractPeriodicity(c)}</dd>
      </div>
      <div>
        <dt>Vigência</dt>
        <dd>
          {formatDate(c.starts_on)} a {formatDate(c.ends_on)}
          {c.ended_on && <span className="cell-sub">Encerrado em {formatDate(c.ended_on)}</span>}
        </dd>
      </div>
      <div>
        <dt>Data de início</dt>
        <dd>{formatDate(c.starts_on)}</dd>
      </div>
      <div>
        <dt>Data de encerramento</dt>
        <dd>{formatDate(c.ended_on || c.ends_on)}</dd>
      </div>
      <div>
        <dt>Vencimento das mensalidades</dt>
        <dd>todo dia {c.billing_day}</dd>
      </div>
      <div>
        <dt>Vagas de professor</dt>
        <dd>{plural(c.teachers, 'professor', 'professores')}</dd>
      </div>
      <div>
        <dt>Créditos de IA</dt>
        <dd>
          {formatNumber(c.credits_per_teacher)} por professor
          <span className="cell-sub">franquia de {formatNumber(c.franchise)} por mês</span>
        </dd>
      </div>
      <div>
        <dt>Versão</dt>
        <dd>
          v{c.version}
          <span className="cell-sub">
            por {c.created_by || '—'} em {formatDateTime(c.created_at)}
          </span>
        </dd>
      </div>
      <div style={{ gridColumn: '1 / -1' }}>
        <dt>Condições comerciais</dt>
        <dd>{c.notes ? <span style={{ whiteSpace: 'pre-wrap' }}>{c.notes}</span> : <span className="muted">Sem observações.</span>}</dd>
      </div>
    </dl>
  )
}
