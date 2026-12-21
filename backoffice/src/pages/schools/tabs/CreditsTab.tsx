import { useState } from 'react'
import { schoolOpsApi, type CreditGrant, type CreditsMode, type SchoolCredits } from '@/api/schoolOps'
import type { School } from '@/api/schools'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Link } from 'react-router-dom'
import { Async, Badge, Button, Card, ConfirmDialog, DataTable, Field, FormGrid, Kpi, KpiGrid, Meter, Modal, SelectFilter, useToast } from '@/ui'
import { aiBudget } from '@/utils/aiBudget'
import { formatCents, formatDate, formatDateTime, formatMicroUSD, formatMicroUSDUnit, formatNumber, microUSDToCents } from '@/utils/format'
import { roleLabel } from '../../users/labels'
import { CREDITS_MODE_LABELS, ENTRY_KINDS, featureLabel, GRANT_REASONS, monthLabel } from '../labels'

/**
 * Aba Créditos de IA (mantidos por decisão do dono do produto, T-3): franquia
 * mensal, modo sombra/ativo, pacotes concedidos e extrato do mês.
 */
export function CreditsTab({ school }: { school: School }) {
  const state = useAsync(() => schoolOpsApi.credits(school.id), [school.id])
  return (
    <Async state={state}>
      {(c) => (
        <div className="stack">
          <Balance data={c} />
          <AIBudgetCard school={school} data={c} />
          <div className="grid-2">
            <ConfigCard schoolId={school.id} data={c} onSaved={state.reload} />
            <GrantsCard schoolId={school.id} data={c} onSaved={state.reload} />
          </div>
          <Statement schoolId={school.id} />
        </div>
      )}
    </Async>
  )
}

function Balance({ data }: { data: SchoolCredits }) {
  const b = data.balance
  return (
    <KpiGrid>
      <Kpi label={`Franquia de ${monthLabel(b.period)}`} value={formatNumber(b.allowance)} hint="créditos" />
      <Kpi label="Usados" value={formatNumber(b.used)} />
      <Kpi label="Disponíveis" value={formatNumber(b.available)} tone={b.blocked ? 'danger' : b.available <= 0 ? 'warn' : undefined} hint={b.blocked ? 'IA bloqueada' : undefined} />
      <Kpi label="Modo" value={b.mode === 'ativo' ? 'Ativo' : b.mode === 'sombra' ? 'Sombra' : b.mode || '—'} hint={CREDITS_MODE_LABELS[b.mode]} />
      {data.margin && (
        <Kpi label="Margem da IA no mês" value={formatCents(data.margin.margin_cents)} tone={data.margin.margin_cents < 0 ? 'danger' : 'ok'} hint={`Custo ${formatCents(data.margin.cost_cents)}`} />
      )}
    </KpiGrid>
  )
}

/**
 * IA reservada × gasta no mês: o custo de IA de referência do contrato
 * contra o custo real das chamadas da escola no mês corrente.
 */
function AIBudgetCard({ school, data }: { school: School; data: SchoolCredits }) {
  const canSeeContract = useCan('contratos.ler')
  const contract = useAsync(() => (canSeeContract ? schoolOpsApi.contract(school.id).catch(() => null) : Promise.resolve(null)), [school.id, canSeeContract])
  if (!canSeeContract) return null
  return (
    <Card title="IA reservada × gasta no mês" subtitle={`Mês de ${monthLabel(data.balance.period)}. Custo interno da DIDAX, não é cobrança da escola.`}>
      <Async state={contract}>
        {(view) => {
          const c = view?.current
          const spentMicro = data.margin?.cost_micro_usd ?? 0
          if (!c) {
            return (
              <p className="muted">
                A escola não tem contrato vigente, então não há valor de IA reservado. Gasto real no mês: {formatMicroUSD(spentMicro)}.
              </p>
            )
          }
          const reserved = c.ai_reference_monthly_micro_usd
          const b = aiBudget(reserved, spentMicro)
          const fx = c.brl_per_usd_cents
          const brl = (micro: number) => (fx > 0 ? formatCents(microUSDToCents(micro, fx)) : undefined)
          const allowanceMicro = data.balance.allowance * c.ai_reference_per_credit_micro_usd
          return (
            <div className="stack">
              <KpiGrid>
                <Kpi label="Reservado no contrato" value={formatMicroUSD(reserved)} hint={brl(reserved) && `${brl(reserved)} pelo câmbio do contrato`} />
                <Kpi label="Gasto real no mês" value={formatMicroUSD(spentMicro)} tone={b.tone === 'ok' ? undefined : b.tone} hint={data.margin ? `${formatCents(data.margin.cost_cents)} pelo câmbio do dia` : undefined} />
                <Kpi
                  label={b.leftMicro >= 0 ? 'Sobra da reserva' : 'Acima da reserva'}
                  value={formatMicroUSD(Math.abs(b.leftMicro))}
                  tone={b.leftMicro < 0 ? 'danger' : undefined}
                />
              </KpiGrid>
              {b.percent !== null && (
                <div className="row">
                  <Meter value={b.percent} tone={b.tone} label="Uso da reserva de IA no mês" />
                  <span className={b.tone === 'danger' ? 'strong' : 'muted'}>{Math.round(b.percent)}% da reserva usada</span>
                </div>
              )}
              {reserved > 0 && allowanceMicro !== reserved && (
                <p className="notice notice--warn">
                  A franquia atual ({formatNumber(data.balance.allowance)} créditos) equivale a {formatMicroUSD(allowanceMicro)}, diferente do que o contrato reserva. Confira se a franquia foi alterada à mão.
                </p>
              )}
              <p className="muted small">
                Reserva = franquia do contrato ({formatNumber(c.franchise)} créditos) × {formatMicroUSDUnit(c.ai_reference_per_credit_micro_usd)} por crédito.{' '}
                <Link to={`/contratos/escola/${school.id}`}>Ver contrato</Link>
              </p>
            </div>
          )
        }}
      </Async>
    </Card>
  )
}

const MODES: CreditsMode[] = ['sombra', 'ativo']

function ConfigCard({ schoolId, data, onSaved }: { schoolId: string; data: SchoolCredits; onSaved: () => void }) {
  const canEdit = useCan('ia_consumo.editar')
  const toast = useToast()
  const current = data.balance
  const validMode = (MODES as string[]).includes(current.mode)
  const [monthly, setMonthly] = useState(String(current.allowance))
  const [mode, setMode] = useState<CreditsMode>(validMode ? (current.mode as CreditsMode) : 'sombra')
  const [error, setError] = useState<string>()
  const [confirm, setConfirm] = useState(false)
  const [busy, setBusy] = useState(false)
  const value = Number(monthly)
  const changes: string[] = []
  if (value !== current.allowance) changes.push(`Franquia mensal: ${formatNumber(current.allowance)} → ${formatNumber(value)} créditos`)
  if (mode !== current.mode) changes.push(`Modo: ${CREDITS_MODE_LABELS[current.mode] ?? (current.mode || 'vazio')} → ${CREDITS_MODE_LABELS[mode]}`)

  async function save() {
    setBusy(true)
    try {
      await schoolOpsApi.setCredits(schoolId, value, mode)
      toast.success('Créditos da escola atualizados.')
      setConfirm(false)
      onSaved()
    } catch (e) {
      toast.error(errorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card title="Franquia e modo" subtitle="O contrato grava estes números ao ser aplicado; aqui é o ajuste manual, auditado.">
      {!validMode && <p className="notice notice--warn">O modo gravado ({current.mode || 'vazio'}) não é válido. Escolha um modo e salve.</p>}
      {canEdit ? (
        <form
          className="stack stack--sm"
          noValidate
          aria-label="Franquia e modo de créditos"
          onSubmit={(e) => {
            e.preventDefault()
            if (!/^\d+$/.test(monthly.trim())) return setError('Informe um número inteiro de créditos, zero ou mais.')
            setError(undefined)
            if (changes.length) setConfirm(true)
          }}
        >
          <FormGrid>
            <Field label="Franquia mensal (créditos)" required error={error} hint="Total da escola por mês.">
              <input className="input" inputMode="numeric" value={monthly} onChange={(e) => setMonthly(e.target.value)} />
            </Field>
            <Field label="Modo" required hint="Sombra só registra; Ativo bloqueia a IA quando o saldo acaba.">
              <select className="input" value={mode} onChange={(e) => setMode(e.target.value as CreditsMode)}>
                {MODES.map((m) => (
                  <option key={m} value={m}>
                    {CREDITS_MODE_LABELS[m]}
                  </option>
                ))}
              </select>
            </Field>
          </FormGrid>
          <div>
            <Button type="submit" size="sm" variant="primary" disabled={!changes.length && validMode}>
              Salvar
            </Button>
          </div>
        </form>
      ) : (
        <dl className="dl">
          <dt>Franquia mensal</dt>
          <dd>{formatNumber(current.allowance)} créditos</dd>
          <dt>Modo</dt>
          <dd>{CREDITS_MODE_LABELS[current.mode] ?? current.mode}</dd>
        </dl>
      )}
      {confirm && (
        <ConfirmDialog
          title="Alterar os créditos da escola"
          confirmLabel="Salvar e aplicar"
          busy={busy}
          onClose={() => setConfirm(false)}
          onConfirm={() => void save()}
          message={
            <div className="stack stack--sm">
              <ul>
                {changes.map((c) => (
                  <li key={c}>{c}</li>
                ))}
              </ul>
              {mode === 'ativo' && value === 0 && <p className="notice notice--warn">Ativo com franquia zero: ninguém da escola usa a IA até receber créditos.</p>}
              {value !== current.allowance && <p className="muted">Mudar a franquia cancela uma redução agendada pelo contrato, se houver.</p>}
            </div>
          }
        />
      )}
    </Card>
  )
}

function GrantsCard({ schoolId, data, onSaved }: { schoolId: string; data: SchoolCredits; onSaved: () => void }) {
  const canEdit = useCan('ia_consumo.editar')
  const [granting, setGranting] = useState(false)
  const [adjusting, setAdjusting] = useState<CreditGrant>()
  return (
    <Card
      title="Pacotes e concessões"
      subtitle="Créditos além da franquia; valem até a data de expiração."
      actions={
        canEdit && (
          <Button size="sm" variant="primary" onClick={() => setGranting(true)}>
            Conceder créditos
          </Button>
        )
      }
    >
      <DataTable
        rows={data.grants}
        rowKey={(g) => g.id}
        emptyTitle="Nenhum pacote concedido"
        columns={[
          {
            key: 'reason', header: 'Motivo', primary: true,
            render: (g) => (
              <>
                <span className="cell-title">{GRANT_REASONS[g.reason] ?? g.reason}</span>
                {g.note && <span className="cell-sub">{g.note}</span>}
              </>
            ),
          },
          { key: 'credits', header: 'Saldo', align: 'right', render: (g) => `${formatNumber(g.remaining)} / ${formatNumber(g.credits)}` },
          { key: 'expires', header: 'Expira', render: (g) => (g.usable ? formatDate(g.expires_at) : <Badge tone="neutral">Expirado</Badge>) },
          ...(canEdit
            ? [{ key: 'act', header: 'Ações', render: (g: CreditGrant) => (g.remaining > 0 ? <Button size="sm" variant="ghost" onClick={() => setAdjusting(g)}>Retirar</Button> : null) }]
            : []),
        ]}
      />
      {granting && <GrantDialog schoolId={schoolId} packages={data.packages} onClose={() => setGranting(false)} onDone={onSaved} />}
      {adjusting && <AdjustDialog schoolId={schoolId} grant={adjusting} onClose={() => setAdjusting(undefined)} onDone={onSaved} />}
    </Card>
  )
}

function GrantDialog({ schoolId, packages, onClose, onDone }: { schoolId: string; packages: Record<string, number>; onClose: () => void; onDone: () => void }) {
  const toast = useToast()
  const pkgs = Object.entries(packages ?? {}).sort((a, b) => a[1] - b[1])
  const [pkg, setPkg] = useState(pkgs[0]?.[0] ?? '')
  const [amount, setAmount] = useState('')
  const [reason, setReason] = useState('pacote_vendido')
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)
  const custom = pkg === ''
  const credits = custom ? Number(amount) : packages[pkg]
  const valid = custom ? /^\d+$/.test(amount.trim()) && credits > 0 : !!pkg

  async function submit() {
    setBusy(true)
    try {
      await schoolOpsApi.grant(schoolId, custom ? { credits, reason, note: note.trim() } : { package: pkg, reason, note: note.trim() })
      toast.success(`${formatNumber(credits)} créditos concedidos.`)
      onClose()
      onDone()
    } catch (e) {
      toast.error(errorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Conceder créditos"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" busy={busy} disabled={!valid} onClick={() => void submit()}>
            Conceder
          </Button>
        </>
      }
    >
      <FormGrid>
        <Field label="Pacote">
          <select className="input" value={pkg} onChange={(e) => setPkg(e.target.value)}>
            {pkgs.map(([k, n]) => (
              <option key={k} value={k}>
                {k} · {formatNumber(n)} créditos
              </option>
            ))}
            <option value="">Outra quantidade</option>
          </select>
        </Field>
        {custom && (
          <Field label="Créditos" required>
            <input className="input" inputMode="numeric" value={amount} onChange={(e) => setAmount(e.target.value)} />
          </Field>
        )}
        <Field label="Motivo" required>
          <select className="input" value={reason} onChange={(e) => setReason(e.target.value)}>
            {Object.entries(GRANT_REASONS).map(([k, l]) => (
              <option key={k} value={k}>
                {l}
              </option>
            ))}
          </select>
        </Field>
        <Field label="Observação" hint="Vai para a auditoria. Até 300 caracteres." wide>
          <textarea className="input" rows={2} maxLength={300} value={note} onChange={(e) => setNote(e.target.value)} />
        </Field>
      </FormGrid>
    </Modal>
  )
}

function AdjustDialog({ schoolId, grant, onClose, onDone }: { schoolId: string; grant: CreditGrant; onClose: () => void; onDone: () => void }) {
  const toast = useToast()
  const [amount, setAmount] = useState('')
  const [busy, setBusy] = useState(false)
  const n = Number(amount)
  return (
    <ConfirmDialog
      danger
      title="Retirar créditos do pacote"
      confirmLabel="Retirar"
      busy={busy}
      reason={{ label: 'Motivo', required: true }}
      onClose={onClose}
      onConfirm={async (note) => {
        if (!/^\d+$/.test(amount.trim()) || n <= 0 || n > grant.remaining) return toast.error(`Informe de 1 a ${formatNumber(grant.remaining)} créditos.`)
        setBusy(true)
        try {
          await schoolOpsApi.adjust(schoolId, grant.id, n, note)
          toast.success(`${formatNumber(n)} créditos retirados.`)
          onClose()
          onDone()
        } catch (e) {
          toast.error(errorMessage(e))
        } finally {
          setBusy(false)
        }
      }}
      message={
        <Field label="Créditos a retirar" hint={`Saldo do pacote: ${formatNumber(grant.remaining)}.`}>
          <input className="input" inputMode="numeric" value={amount} onChange={(e) => setAmount(e.target.value)} />
        </Field>
      }
    />
  )
}

function Statement({ schoolId }: { schoolId: string }) {
  const toast = useToast()
  const [period, setPeriod] = useState('')
  const [downloading, setDownloading] = useState(false)
  const state = useAsync(() => schoolOpsApi.statement(schoolId, period || undefined), [schoolId, period])
  return (
    <Card
      title="Extrato"
      subtitle="Só créditos, sem valores em dinheiro: é o que a escola recebe."
      actions={
        state.data && (
          <Button
            size="sm"
            busy={downloading}
            onClick={async () => {
              setDownloading(true)
              try {
                await schoolOpsApi.statementPDF(schoolId, state.data!.period)
              } catch (e) {
                toast.error(errorMessage(e))
              } finally {
                setDownloading(false)
              }
            }}
          >
            Baixar PDF
          </Button>
        )
      }
    >
      <Async state={state}>
        {(st) => (
          <div className="stack">
            <SelectFilter
              label="Mês"
              value={st.period}
              onChange={setPeriod}
              allLabel={null}
              options={(st.periods.length ? st.periods : [st.period]).map((p) => ({ value: p, label: `${monthLabel(p)}${p === st.period && st.current ? ' (atual)' : ''}` }))}
            />
            <KpiGrid>
              <Kpi label="Franquia" value={formatNumber(st.summary.allowance)} />
              <Kpi label="Usados" value={formatNumber(st.summary.used)} hint={`${formatNumber(st.summary.uses)} usos`} />
              <Kpi label="Dos pacotes" value={formatNumber(st.summary.from_packages)} />
              <Kpi label="Além do saldo" value={formatNumber(st.summary.overage)} tone={st.summary.overage > 0 ? 'warn' : undefined} />
              <Kpi label="Concedidos" value={formatNumber(st.summary.granted)} hint={st.summary.adjusted ? `${formatNumber(st.summary.adjusted)} retirados` : undefined} />
            </KpiGrid>
            <div className="grid-2">
              <DataTable
                caption="Uso por pessoa"
                rows={st.by_user}
                rowKey={(u) => u.user_id}
                exportName={`extrato-pessoas-${schoolId}-${st.period}`}
                emptyTitle="Ninguém usou a IA no mês"
                columns={[
                  { key: 'name', header: 'Pessoa', primary: true, sort: (u) => u.name, csv: (u) => u.name, render: (u) => <span className="cell-title">{u.name || '—'}</span> },
                  { key: 'role', header: 'Perfil', csv: (u) => roleLabel(u.role), render: (u) => roleLabel(u.role) },
                  { key: 'credits', header: 'Créditos', align: 'right', sort: (u) => u.credits, csv: (u) => u.credits, render: (u) => formatNumber(u.credits) },
                  { key: 'uses', header: 'Usos', align: 'right', sort: (u) => u.uses, csv: (u) => u.uses, render: (u) => formatNumber(u.uses) },
                ]}
              />
              <DataTable
                caption="Uso por funcionalidade"
                rows={st.by_feature}
                rowKey={(f) => f.feature}
                exportName={`extrato-funcionalidades-${schoolId}-${st.period}`}
                emptyTitle="Sem uso no mês"
                columns={[
                  { key: 'feature', header: 'Funcionalidade', primary: true, sort: (f) => featureLabel(f.feature), csv: (f) => featureLabel(f.feature), render: (f) => featureLabel(f.feature) },
                  { key: 'credits', header: 'Créditos', align: 'right', sort: (f) => f.credits, csv: (f) => f.credits, render: (f) => formatNumber(f.credits) },
                  { key: 'uses', header: 'Usos', align: 'right', sort: (f) => f.uses, csv: (f) => f.uses, render: (f) => formatNumber(f.uses) },
                ]}
              />
            </div>
            <DataTable
              caption="Movimentações"
              rows={st.entries ?? []}
              rowKey={(e) => e.id}
              exportName={`extrato-movimentacoes-${schoolId}-${st.period}`}
              emptyTitle="Sem movimentações no mês"
              columns={[
                { key: 'at', header: 'Quando', sort: (e) => e.at, csv: (e) => e.at, render: (e) => formatDateTime(e.at) },
                { key: 'kind', header: 'Tipo', primary: true, csv: (e) => ENTRY_KINDS[e.kind] ?? e.kind, render: (e) => ENTRY_KINDS[e.kind] ?? e.kind },
                { key: 'who', header: 'Pessoa', csv: (e) => e.user_name, render: (e) => e.user_name || '—' },
                { key: 'feature', header: 'Funcionalidade', hideOnMobile: true, csv: (e) => (e.feature ? featureLabel(e.feature) : ''), render: (e) => (e.feature ? featureLabel(e.feature) : e.note || '—') },
                { key: 'credits', header: 'Créditos', align: 'right', sort: (e) => e.credits, csv: (e) => e.credits, render: (e) => formatNumber(e.credits) },
              ]}
            />
          </div>
        )}
      </Async>
    </Card>
  )
}
