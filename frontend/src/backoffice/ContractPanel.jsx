import { cloneElement, useCallback, useEffect, useId, useState } from 'react'
import { Link } from 'react-router-dom'

import { IconDocRecent } from '../components/icons/Icons.jsx'
import { Menu, Modal } from '../components/ui.jsx'
import {
  addAdjustment,
  endContract,
  getSchoolContract,
  previewContractEdit,
  previewPayment,
  registerPayment,
  registerSchoolContract,
  renewContract,
  reverseAdjustment,
  reversePayment,
  updateContract,
} from './api.js'
import { useConfirm } from './Confirm.jsx'
import {
  CHARGE_STATUS,
  DIVERGENCE_LABEL,
  FINANCE,
  adjustmentForm,
  balanceOf,
  chargeHistory,
  contractEdit,
  contractEditEffects,
  contractFacts,
  currentPeriod,
  dateLabel,
  dayAfter,
  divergenceValue,
  editPlanLines,
  emptyRegisterForm,
  fixedMonthly,
  endPlan,
  monthLabel,
  monthsBetween,
  nextPeriod,
  payableCharges,
  paymentForm,
  registerContract,
  registerSummary,
  renewForm,
  todayISO,
} from './contracts.js'
import { FLUENCY_ADDON, MODULE_PACKAGES } from './format.js'
import { centsInput, formatBRL, parseBRL } from './proposals.js'
import './contracts.css'

/** Selo de situação com o tom do estado (tokens --status-*). */
export function StatePill({ tone, children }) {
  return <span className={`bo-state bo-state--${tone}`}>{children}</span>
}

/**
 * Contrato e mensalidades da escola (SPEC-024 CT, SPEC-026): o que foi
 * vendido manda nos números da escola; as mensalidades da vigência inteira
 * nascem com o contrato, e a operação registra o que a escola pagou (a
 * cobrança é emitida fora do sistema).
 */
export default function ContractPanel({ school, teachersInUse, onChanged }) {
  const [view, setView] = useState(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [editing, setEditing] = useState(false)
  const [registering, setRegistering] = useState(false)
  const [ending, setEnding] = useState(false)
  const [renewing, setRenewing] = useState(false)

  const load = useCallback(() => {
    getSchoolContract(school.id)
      .then((v) => {
        setView(v)
        setError('')
      })
      .catch((err) => setError(err.message))
  }, [school.id])
  useEffect(load, [load])

  if (error && !view)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (!view) return <p className="bo__muted">Carregando…</p>

  const c = view.current
  if (!c && registering)
    return (
      <RegisterContract
        school={school}
        onCancel={() => setRegistering(false)}
        onSaved={(v) => {
          setRegistering(false)
          setView(v)
          setError('')
          setNotice('Contrato cadastrado. A escola já segue os números dele e as mensalidades da vigência estão abaixo.')
          onChanged?.()
        }}
      />
    )
  const conflict = () => {
    setError('Outra pessoa mexeu neste contrato antes. A tela foi atualizada: confira e faça de novo.')
    load()
  }
  const changed = (v, msg) => {
    setView(v)
    setNotice(msg)
    setError('')
    onChanged?.()
  }

  // Contrato que terminou (encerrado ou renovado sem sucessor): a escola
  // fica sem contrato vigente, mas teve um, e as mensalidades seguem.
  const last = view.versions[0]
  if (!c)
    return (
      <div className="bo-ct">
        {notice && (
          <p className="bo__ok" role="status">
            {notice}
          </p>
        )}
      <div className="bo-empty bo-ct__empty">
        <IconDocRecent className="bo-empty__icon" aria-hidden="true" />
        <p className="bo-empty__title">{last ? 'Esta escola não tem contrato vigente' : 'Esta escola ainda não tem contrato'}</p>
        {last?.status === 'encerrado' && (
          <p className="bo-empty__desc">
            O contrato foi encerrado em {dateLabel(last.ended_on)} ({last.end_reason}). As mensalidades até o encerramento continuam abaixo; vagas,
            créditos e módulos da escola ficaram como estavam.
          </p>
        )}
        <p className="bo-empty__desc">
          Cliente que fechou fora do sistema: cadastre o contrato aqui. Venda que passou por proposta: aplique a proposta aceita. Nos dois casos, as vagas de
          professor, os créditos de IA e os módulos da escola passam a vir do contrato.
        </p>
        <div className="bo-ct__empty-actions">
          <button type="button" className="btn btn--primary" onClick={() => setRegistering(true)}>
            Cadastrar contrato
          </button>
          <Link to="/propostas" className="btn btn--ghost">
            Ver propostas
          </Link>
        </div>
      </div>
        {view.charges.length > 0 && <Charges school={school} view={view} onChanged={changed} onConflict={conflict} />}
      </div>
    )

  const finance = FINANCE[view.finance] ?? FINANCE.sem_contrato

  return (
    <div className="bo-ct">
      {notice && (
        <p className="bo__ok" role="status">
          {notice}
        </p>
      )}
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}

      <section className="bo__card bo-ct__card" aria-labelledby="ct-title">
        <div className="bo-section__head">
          <div className="bo-ct__title">
            <h2 id="ct-title" className="bo-section__title">
              Contrato
            </h2>
            <StatePill tone={finance.tone}>{finance.label}</StatePill>
            {view.expired && <StatePill tone="danger">Vencido</StatePill>}
            {view.expiring && <StatePill tone="warn">Vence em breve</StatePill>}
          </div>
          {!editing && (
            <div className="bo-ct__headactions">
              {view.can_renew && (
                <button type="button" className="btn btn--primary" onClick={() => setRenewing(true)}>
                  Renovar contrato
                </button>
              )}
              <button type="button" className="btn btn--ghost" onClick={() => setEditing(true)}>
                Editar contrato
              </button>
              <Menu label="Mais ações do contrato" items={[{ label: 'Encerrar contrato', danger: true, onSelect: () => setEnding(true) }]} />
            </div>
          )}
        </div>
        {editing ? (
          <ContractForm
            contract={c}
            lastPeriod={lastPeriodOf(view.charges, c)}
            teachersInUse={teachersInUse}
            onCancel={() => setEditing(false)}
            onSaved={(v) => {
              setEditing(false)
              changed(v, 'Contrato salvo. A escola já segue a versão nova.')
            }}
            onConflict={() => {
              setEditing(false)
              conflict()
            }}
          />
        ) : (
          <>
            <dl className="bo-ct__facts">
              {contractFacts(c).map((f) => (
                <div key={f.label} className="bo-ct__fact">
                  <dt>{f.label}</dt>
                  <dd>{f.value}</dd>
                </div>
              ))}
            </dl>
            <p className="bo-ct__meta">
              Versão {c.version} · {c.version > 1 ? 'editada' : 'criada'} por {c.created_by || 'equipe Didax'} em{' '}
              {new Date(c.created_at).toLocaleDateString('pt-BR')}
              {c.proposal_id && (
                <>
                  {' · '}
                  <Link to={`/propostas/${c.proposal_id}`}>proposta de origem</Link>
                </>
              )}
            </p>
            {c.notes && <p className="bo-ct__notes">{c.notes}</p>}
          </>
        )}
        {view.credits_next_period && (
          <p className="bo-ct__info" role="status">
            A franquia de IA passa de {view.credits_monthly.toLocaleString('pt-BR')} para {view.credits_monthly_next.toLocaleString('pt-BR')} créditos em{' '}
            {monthLabel(view.credits_next_period)}.
          </p>
        )}
        {view.divergences.length > 0 && (
          <div className="bo-ct__diverge" role="status">
            <p className="bo-ct__diverge-title">A escola está diferente do contrato</p>
            <ul>
              {view.divergences.map((d) => (
                <li key={d.field}>
                  {DIVERGENCE_LABEL[d.field] ?? d.field}: contrato {divergenceValue(d.contract)}, escola {divergenceValue(d.school)}
                </li>
              ))}
            </ul>
            <p className="bo-ct__diverge-hint">
              Foi ajuste manual (fica no histórico). Para voltar ao contrato, salve o contrato de novo ou desfaça o ajuste abaixo.
            </p>
          </div>
        )}
      </section>

      <Charges school={school} view={view} onChanged={changed} onConflict={conflict} />

      {ending && (
        <EndModal
          contract={c}
          charges={view.charges}
          onClose={() => setEnding(false)}
          onDone={(v, msg) => {
            setEnding(false)
            changed(v, msg)
          }}
          onConflict={() => {
            setEnding(false)
            conflict()
          }}
        />
      )}
      {renewing && (
        <RenewModal
          contract={c}
          onClose={() => setRenewing(false)}
          onDone={(v, msg) => {
            setRenewing(false)
            changed(v, msg)
          }}
          onConflict={() => {
            setRenewing(false)
            conflict()
          }}
        />
      )}

      {view.versions.length > 1 && (
        <details className="bo-fold">
          <summary className="bo-fold__summary">Versões anteriores ({view.versions.length - 1})</summary>
          <ul className="bo-fold__body bo-ct__versions">
            {view.versions
              .filter((v) => !(v.id === c.id && v.version === c.version))
              .map((v) => (
                <li key={`${v.id}-${v.version}`}>
                  <strong>Versão {v.version}</strong> · {v.teachers} professores · {v.credits_per_teacher} créditos por professor · {formatBRL(v.monthly_cents)}{' '}
                  por mês · até {dateLabel(v.ends_on)}
                  {v.status === 'encerrado' && ` · encerrado em ${dateLabel(v.ended_on)} (${v.end_reason})`}
                  {v.status === 'renovado' && ' · renovado'}
                  <span className="bo__muted">
                    {' '}
                    — {v.created_by || 'equipe Didax'}, {new Date(v.created_at).toLocaleDateString('pt-BR')}
                  </span>
                </li>
              ))}
          </ul>
        </details>
      )}
    </div>
  )
}

/** Última mensalidade não cancelada do contrato (o fim pode cair no meio do mês seguinte). */
function lastPeriodOf(charges, c) {
  const periods = charges.filter((ch) => ch.contract_id === c.id && ch.status !== 'cancelada').map((ch) => ch.period)
  return periods.sort().at(-1) ?? c.ends_on.slice(0, 7)
}

function ContractForm({ contract: c, lastPeriod, teachersInUse, onCancel, onSaved, onConflict }) {
  const confirm = useConfirm()
  const uid = useId()
  const [form, setForm] = useState({
    teachers: String(c.teachers),
    credits_per_teacher: String(c.credits_per_teacher),
    billing_day: String(c.billing_day),
    ends_on: c.ends_on,
    notes: c.notes ?? '',
    // Padrão: mês seguinte; se o contrato acaba antes, a última mensalidade.
    effective_from: monthsBetween(currentPeriod(), lastPeriod).includes(nextPeriod(currentPeriod())) ? nextPeriod(currentPeriod()) : lastPeriod,
    ...(fixedMonthly(c) ? { value: centsInput(c.monthly_cents) } : {}),
  })
  const [errors, setErrors] = useState({})
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const set = (patch) => setForm((f) => ({ ...f, ...patch }))
  const field = (key, label, input, hint) => {
    const id = `${uid}-${key}`
    const note = errors[key] || hint
    return (
      <div className={`field${errors[key] ? ' field--error' : ''}`}>
        <label className="field__label" htmlFor={id}>
          {label}
        </label>
        {cloneElement(input, { id, 'aria-invalid': errors[key] ? 'true' : undefined, 'aria-describedby': note ? `${id}-note` : undefined })}
        {note && (
          <span id={`${id}-note`} className={errors[key] ? 'field__error' : 'field__hint'}>
            {note}
          </span>
        )}
      </div>
    )
  }

  const submit = async (e) => {
    e.preventDefault()
    const { body, errors: errs } = contractEdit(c, form)
    setErrors(errs ?? {})
    if (errs) return
    if (!body) {
      onCancel()
      return
    }
    const sent = { ...body, effective_from: form.effective_from }
    setBusy(true)
    setError('')
    try {
      // Prévia do efeito nas mensalidades (ED-03) antes de confirmar.
      const plan = await previewContractEdit(c.school_id, sent)
      const lines = [...contractEditEffects(c, body, teachersInUse), ...editPlanLines(plan, form.effective_from)]
      if (plan.blocked?.length) {
        setError(editPlanLines(plan, form.effective_from).at(-1))
        setBusy(false)
        return
      }
      if (lines.length && !(await confirm({ title: 'Salvar a versão nova do contrato?', message: lines.join(' '), confirmLabel: 'Salvar contrato' }))) {
        setBusy(false)
        return
      }
      onSaved(await updateContract(c.school_id, sent))
    } catch (err) {
      if (err.status === 409 && err.code === 'version_conflict') onConflict()
      else setError(err.message)
    }
    setBusy(false)
  }

  const digits = (v) => v.replace(/\D/g, '')
  return (
    <form className="bo-ct__form" onSubmit={submit} noValidate aria-label="Editar contrato">
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      <div className="bo__grid">
        {field(
          'teachers',
          'Vagas de professor',
          <input className="input" inputMode="numeric" value={form.teachers} onChange={(e) => set({ teachers: digits(e.target.value) })} />,
          teachersInUse === 1 ? 'Hoje 1 professor ocupa vaga.' : `Hoje ${teachersInUse} professores ocupam vaga.`,
        )}
        {field(
          'credits_per_teacher',
          'Créditos de IA por professor (mês)',
          <input
            className="input"
            inputMode="numeric"
            value={form.credits_per_teacher}
            onChange={(e) => set({ credits_per_teacher: digits(e.target.value) })}
          />,
          `Franquia: ${((Number(form.teachers) || 0) * (Number(form.credits_per_teacher) || 0)).toLocaleString('pt-BR')} por mês.`,
        )}
        {field(
          'billing_day',
          'Dia do vencimento',
          <input className="input" inputMode="numeric" value={form.billing_day} onChange={(e) => set({ billing_day: digits(e.target.value) })} />,
          'De 1 a 28.',
        )}
        {fixedMonthly(c) &&
          field(
            'value',
            'Valor por mês (R$)',
            <input className="input" inputMode="decimal" placeholder="0,00" value={form.value} onChange={(e) => set({ value: e.target.value })} />,
          )}
        {field(
          'ends_on',
          'Fim da vigência',
          <input className="input" type="date" value={form.ends_on} min={c.starts_on} onChange={(e) => set({ ends_on: e.target.value })} />,
          'Estender cria mensalidades; encurtar cancela as que sobram.',
        )}
        {field(
          'effective_from',
          'Valor novo vale a partir de',
          <select className="select" value={form.effective_from} onChange={(e) => set({ effective_from: e.target.value })}>
            {monthsBetween(currentPeriod(), lastPeriod).map((m) => (
              <option key={m} value={m}>
                {monthLabel(m)}
              </option>
            ))}
          </select>,
          'Mensalidades com pagamento ou ajuste ficam com o valor que têm.',
        )}
      </div>
      {field(
        'notes',
        'Observações (opcional)',
        <textarea className="input bo-ct__textarea" rows={2} maxLength={2000} value={form.notes} onChange={(e) => set({ notes: e.target.value })} />,
      )}
      <div className="bo-ct__actions">
        <button type="button" className="btn btn--ghost" onClick={onCancel} disabled={busy}>
          Cancelar
        </button>
        <button type="submit" className="btn btn--primary" disabled={busy}>
          {busy ? 'Salvando…' : 'Salvar contrato'}
        </button>
      </div>
    </form>
  )
}

/**
 * Atalho "Cadastrar contrato": cliente que fechou fora do sistema. O servidor
 * registra por trás uma proposta já aceita, para o contrato não perder a
 * origem (D1), e aplica à escola.
 */
function RegisterContract({ school, onCancel, onSaved }) {
  const confirm = useConfirm()
  const uid = useId()
  const [form, setForm] = useState(() => emptyRegisterForm(todayISO()))
  const [errors, setErrors] = useState({})
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const set = (patch) => setForm((f) => ({ ...f, ...patch }))
  const digits = (v) => v.replace(/\D/g, '')
  const fixed = form.mode === 'valor_fechado'
  const field = (key, label, input, hint) => {
    const id = `${uid}-${key}`
    const note = errors[key] || hint
    return (
      <div className={`field${errors[key] ? ' field--error' : ''}`}>
        <label className="field__label" htmlFor={id}>
          {label}
        </label>
        {cloneElement(input, { id, 'aria-invalid': errors[key] ? 'true' : undefined, 'aria-describedby': note ? `${id}-note` : undefined })}
        {note && (
          <span id={`${id}-note`} className={errors[key] ? 'field__error' : 'field__hint'}>
            {note}
          </span>
        )}
      </div>
    )
  }

  const submit = async (e) => {
    e.preventDefault()
    const { body, errors: errs } = registerContract(form)
    setErrors(errs ?? {})
    if (errs) return
    if (!(await confirm({ title: 'Cadastrar o contrato desta escola?', message: registerSummary(school.name, body), confirmLabel: 'Cadastrar contrato' })))
      return
    setBusy(true)
    setError('')
    try {
      onSaved(await registerSchoolContract(school.id, body))
    } catch (err) {
      setError(err.message)
      setBusy(false)
    }
  }

  const franchise = (Number(form.teachers) || 0) * (Number(form.credits_per_teacher) || 0)
  return (
    <section className="bo__card bo-ct__card" aria-labelledby={`${uid}-title`}>
      <div>
        <h2 id={`${uid}-title`} className="bo-section__title">
          Cadastrar contrato
        </h2>
        <p className="bo-section__sub">Para cliente que fechou fora do sistema. Use os números que a escola assinou.</p>
      </div>
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      <form className="bo-ct__form" onSubmit={submit} noValidate aria-label="Cadastrar contrato">
        <fieldset className="bo-ct__group">
          <legend className="bo-ct__legend">O que foi vendido</legend>
          <div className="bo__grid">
            {field(
              'package',
              'Nível',
              <select className="select" value={form.package} onChange={(e) => set({ package: e.target.value })}>
                {MODULE_PACKAGES.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.label}
                  </option>
                ))}
              </select>,
            )}
            {field(
              'teachers',
              'Vagas de professor',
              <input className="input" inputMode="numeric" value={form.teachers} onChange={(e) => set({ teachers: digits(e.target.value) })} />,
            )}
            {field(
              'credits_per_teacher',
              'Créditos de IA por professor (mês)',
              <input
                className="input"
                inputMode="numeric"
                value={form.credits_per_teacher}
                onChange={(e) => set({ credits_per_teacher: digits(e.target.value) })}
              />,
              `Franquia: ${franchise.toLocaleString('pt-BR')} por mês.`,
            )}
            <label className="bo-ct__check">
              <input type="checkbox" checked={form.fluency} onChange={(e) => set({ fluency: e.target.checked })} />
              Inclui {FLUENCY_ADDON.label}
            </label>
            {form.fluency &&
              field(
                'letramento_teachers',
                `Professores com ${FLUENCY_ADDON.label}`,
                <input
                  className="input"
                  inputMode="numeric"
                  placeholder={form.teachers || ''}
                  value={form.letramento_teachers}
                  onChange={(e) => set({ letramento_teachers: digits(e.target.value) })}
                />,
                'Vazio = todos os professores.',
              )}
          </div>
        </fieldset>

        <fieldset className="bo-ct__group">
          <legend className="bo-ct__legend">Cobrança e vigência</legend>
          <div className="bo__grid">
            {field(
              'mode',
              'Como cobra',
              <select className="select" value={form.mode} onChange={(e) => set({ mode: e.target.value })}>
                <option value="valor_fechado">Valor combinado</option>
                <option value="por_professor">Por professor, pela tabela de preços</option>
              </select>,
              fixed ? undefined : 'O valor sai da tabela de preços e acompanha as vagas.',
            )}
            {fixed &&
              field(
                'value',
                'Valor combinado (R$)',
                <input className="input" inputMode="decimal" placeholder="0,00" value={form.value} onChange={(e) => set({ value: e.target.value })} />,
              )}
            {fixed &&
              field(
                'fixed_period',
                'Valor por',
                <select className="select" value={form.fixed_period} onChange={(e) => set({ fixed_period: e.target.value })}>
                  <option value="mes">Mês</option>
                  <option value="ano">Ano</option>
                </select>,
              )}
            {field('starts_on', 'Início', <input className="input" type="date" value={form.starts_on} onChange={(e) => set({ starts_on: e.target.value })} />)}
            {field(
              'months',
              'Duração (meses)',
              <input className="input" inputMode="numeric" value={form.months} onChange={(e) => set({ months: digits(e.target.value) })} />,
            )}
            {field(
              'billing_day',
              'Dia do vencimento',
              <input className="input" inputMode="numeric" value={form.billing_day} onChange={(e) => set({ billing_day: digits(e.target.value) })} />,
              'De 1 a 28.',
            )}
          </div>
        </fieldset>
        {field(
          'notes',
          'Observações (opcional)',
          <textarea className="input bo-ct__textarea" rows={2} maxLength={2000} value={form.notes} onChange={(e) => set({ notes: e.target.value })} />,
        )}
        <div className="bo-ct__actions">
          <button type="button" className="btn btn--ghost" onClick={onCancel} disabled={busy}>
            Cancelar
          </button>
          <button type="submit" className="btn btn--primary" disabled={busy}>
            {busy ? 'Cadastrando…' : 'Cadastrar contrato'}
          </button>
        </div>
      </form>
    </section>
  )
}

/**
 * Mensalidades do contrato (SPEC-026 TL-02..TL-04): o cronograma inteiro da
 * vigência, com o resumo, registrar pagamento, ajustar valor e o histórico
 * de cada mês.
 */
function Charges({ school, view, onChanged, onConflict }) {
  const [paying, setPaying] = useState(null) // { ids } da mensalidade da linha, ou [] para o botão do topo
  const [adjusting, setAdjusting] = useState(null)
  const [history, setHistory] = useState(null)
  const [showCancelled, setShowCancelled] = useState(false)
  const now = currentPeriod()
  const cancelled = view.charges.filter((ch) => ch.status === 'cancelada')
  const rows = view.charges.filter((ch) => showCancelled || ch.status !== 'cancelada')
  const payable = payableCharges(view.charges)
  const sum = view.summary
  const currentId = view.current?.id

  return (
    <section className="bo-section bo-ct__charges" aria-labelledby="ct-charges">
      <div className="bo-section__head">
        <div>
          <h2 id="ct-charges" className="bo-section__title">
            Mensalidades
          </h2>
          <p className="bo-section__sub">As mensalidades do contrato já estão todas aqui. Quando a escola pagar, registre o pagamento.</p>
        </div>
        {payable.length > 0 && (
          <button type="button" className="btn btn--primary" onClick={() => setPaying({ ids: [payable[0].id] })}>
            Registrar pagamento
          </button>
        )}
      </div>

      <ul className="bo-stats" aria-label="Resumo das mensalidades">
        <li>
          <span className="bo-stats__item">
            <span className="bo-stats__label">Contratado</span>
            <span className="bo-stats__value bo-ct__nowrap">{formatBRL(sum.contracted_cents)}</span>
            <span className="bo-stats__sub">no período do contrato</span>
          </span>
        </li>
        <li>
          <span className="bo-stats__item">
            <span className="bo-stats__label">Recebido</span>
            <span className="bo-stats__value bo-ct__nowrap">{formatBRL(sum.received_cents)}</span>
            <span className="bo-stats__sub">pagamentos registrados</span>
          </span>
        </li>
        <li>
          <span className="bo-stats__item">
            <span className="bo-stats__label">A receber</span>
            <span className="bo-stats__value bo-ct__nowrap">{formatBRL(sum.to_receive_cents)}</span>
            <span className="bo-stats__sub">ainda não venceu</span>
          </span>
        </li>
        <li>
          <span className="bo-stats__item">
            <span className="bo-stats__label">Vencido</span>
            <span className={`bo-stats__value bo-ct__nowrap${sum.overdue_cents > 0 ? ' bo-stats__value--bad' : ''}`}>{formatBRL(sum.overdue_cents)}</span>
            <span className="bo-stats__sub">em aberto</span>
          </span>
        </li>
      </ul>

      {view.charges.length === 0 ? (
        <p className="bo__muted">Este contrato não tem mensalidades.</p>
      ) : (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards bo-ct__cards-md" aria-label="Mensalidades do contrato">
            <thead>
              <tr>
                <th>Mês</th>
                <th>Vencimento</th>
                <th className="num">Valor</th>
                <th className="num">Recebido</th>
                <th className="num">Falta</th>
                <th>Situação</th>
                <th>
                  <span className="bo__sr-only">Ações</span>
                </th>
              </tr>
            </thead>
            <tbody>
              {rows.map((ch) => {
                const st = CHARGE_STATUS[ch.status] ?? CHARGE_STATUS.a_vencer
                const isNow = ch.period === now
                return (
                  <tr key={ch.id} className={isNow ? 'bo-ct__row--now' : undefined} aria-current={isNow ? 'date' : undefined}>
                    <td data-primary>
                      <span className="bo__strong">{monthLabel(ch.period)}</span>
                      {isNow && <span className="bo__cell-sub">mês atual</span>}
                      {ch.contract_id !== currentId && <span className="bo__cell-sub">contrato anterior</span>}
                      {ch.previous_price && <span className="bo__cell-sub">valor do contrato anterior</span>}
                    </td>
                    <td data-label="Vencimento">{dateLabel(ch.due_on)}</td>
                    <td className="num bo-ct__nowrap" data-label="Valor">
                      {formatBRL(ch.amount_cents)}
                      {ch.adjusted_cents > 0 && <span className="bo__cell-sub">{formatBRL(ch.adjusted_cents)} de desconto</span>}
                    </td>
                    <td className="num bo-ct__nowrap" data-label="Recebido">
                      {ch.paid_cents > 0 ? formatBRL(ch.paid_cents) : <span className="bo__muted">—</span>}
                    </td>
                    <td className="num bo-ct__nowrap" data-label="Falta">
                      {ch.balance_cents > 0 ? formatBRL(ch.balance_cents) : <span className="bo__muted">—</span>}
                    </td>
                    <td data-label="Situação">
                      <span className="bo-ct__pills">
                        <StatePill tone={st.tone}>{st.label}</StatePill>
                        {ch.partial && <StatePill tone="warn">Parcial</StatePill>}
                      </span>
                      {ch.cancel_reason && <span className="bo__cell-sub">{ch.cancel_reason}</span>}
                    </td>
                    <td className="bo-ct__rowaction">
                      <span className="bo-ct__rowbtns">
                        {ch.balance_cents > 0 && ch.status !== 'cancelada' && (
                          <button
                            type="button"
                            className="btn btn--ghost"
                            aria-label={`Registrar pagamento de ${monthLabel(ch.period)}`}
                            onClick={() => setPaying({ ids: [ch.id] })}
                          >
                            Registrar pagamento
                          </button>
                        )}
                        {(ch.moved || (ch.balance_cents > 0 && ch.status !== 'cancelada')) && (
                          <Menu
                            label={`Mais ações de ${monthLabel(ch.period)}`}
                            items={[
                              { label: 'Ajustar valor', hidden: !(ch.balance_cents > 0) || ch.status === 'cancelada', onSelect: () => setAdjusting(ch) },
                              { label: 'Ver histórico', hidden: !ch.moved, onSelect: () => setHistory(ch) },
                            ]}
                          />
                        )}
                      </span>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
      {cancelled.length > 0 && (
        <button type="button" className="btn btn--ghost bo-ct__toggle" aria-expanded={showCancelled} onClick={() => setShowCancelled((v) => !v)}>
          {showCancelled ? 'Esconder canceladas' : `Mostrar canceladas (${cancelled.length})`}
        </button>
      )}

      {paying && (
        <PaymentModal
          schoolId={school.id}
          charges={view.charges.filter((ch) => ch.status !== 'cancelada')}
          ledgerVersion={view.ledger_version}
          initial={paying.ids}
          onClose={() => setPaying(null)}
          onDone={(v, msg) => {
            setPaying(null)
            onChanged(v, msg)
          }}
          onConflict={() => {
            setPaying(null)
            onConflict()
          }}
        />
      )}
      {adjusting && (
        <AdjustModal
          schoolId={school.id}
          charge={adjusting}
          ledgerVersion={view.ledger_version}
          onClose={() => setAdjusting(null)}
          onDone={(v, msg) => {
            setAdjusting(null)
            onChanged(v, msg)
          }}
          onConflict={() => {
            setAdjusting(null)
            onConflict()
          }}
        />
      )}
      {history && (
        <HistoryModal
          schoolId={school.id}
          charge={history}
          entries={view.entries}
          ledgerVersion={view.ledger_version}
          onClose={() => setHistory(null)}
          onDone={(v, msg) => {
            setHistory(null)
            onChanged(v, msg)
          }}
          onConflict={() => {
            setHistory(null)
            onConflict()
          }}
        />
      )}
    </section>
  )
}

/** Mensagem de erro do servidor: 409 vira recarregar; o resto aparece no formulário. */
function handleError(err, setError, onConflict) {
  if (err.status === 409 && err.code === 'version_conflict') onConflict()
  else setError(err.message)
}

/**
 * Registrar pagamento (PG-01..PG-05): data, valor, observação e as
 * mensalidades que ele quita. Antes de gravar, mostra como o valor se
 * distribui (da mais antiga para a mais nova). Usado na aba e no Financeiro.
 */
export function PaymentModal({ schoolId, charges, ledgerVersion, initial = [], onClose, onDone, onConflict }) {
  const uid = useId()
  const payable = payableCharges(charges)
  const [ids, setIds] = useState(() => initial.filter((id) => payable.some((ch) => ch.id === id)))
  const [paidOn, setPaidOn] = useState(todayISO())
  const [value, setValue] = useState(() => centsInput(balanceOf(payable, initial)))
  const [note, setNote] = useState('')
  const [errors, setErrors] = useState({})
  const [preview, setPreview] = useState(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const toggle = (id) => {
    setPreview(null)
    setIds((cur) => {
      const next = cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id]
      setValue(centsInput(balanceOf(payable, next)))
      return next
    })
  }

  const submit = async (e) => {
    e.preventDefault()
    const { body, errors: errs } = paymentForm({ paid_on: paidOn, value, note, charge_ids: ids }, payable)
    setErrors(errs ?? {})
    if (errs) return
    setBusy(true)
    setError('')
    try {
      if (!preview) {
        const p = await previewPayment(schoolId, body)
        setPreview(p.items)
      } else {
        const v = await registerPayment(schoolId, { ...body, ledger_version: ledgerVersion })
        const months = preview.map((a) => monthLabel(a.period)).join(', ')
        onDone(v, `Pagamento de ${formatBRL(body.amount_cents)} registrado: ${months}.`)
        return
      }
    } catch (err) {
      handleError(err, setError, onConflict)
    }
    setBusy(false)
  }

  const fieldError = (key) =>
    errors[key] && (
      <span id={`${uid}-${key}-err`} className="field__error">
        {errors[key]}
      </span>
    )
  return (
    <Modal
      title="Registrar pagamento"
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={preview ? () => setPreview(null) : onClose} disabled={busy}>
            {preview ? 'Voltar' : 'Cancelar'}
          </button>
          <button type="submit" form={`${uid}-form`} className="btn btn--primary" disabled={busy}>
            {busy ? 'Aguarde…' : preview ? 'Confirmar pagamento' : 'Revisar'}
          </button>
        </>
      }
    >
      <form id={`${uid}-form`} className="bo__modal-form" onSubmit={submit} noValidate>
        {error && (
          <p className="bo__alert" role="alert">
            {error}
          </p>
        )}
        {preview ? (
          <div className="bo-ct__preview" role="status">
            <p className="bo-ct__preview-title">
              {formatBRL(parseBRL(value))} em {dateLabel(paidOn)} quita assim:
            </p>
            <ul className="bo-ct__preview-list">
              {preview.map((a) => (
                <li key={a.charge_id}>
                  <span className="bo__strong">{monthLabel(a.period)}</span>
                  <span className="bo-ct__nowrap">{formatBRL(a.cents)}</span>
                  <span className="bo__muted">{a.balance_after_cents > 0 ? `ainda falta ${formatBRL(a.balance_after_cents)}` : 'quitada'}</span>
                </li>
              ))}
            </ul>
            {note.trim() && <p className="bo__muted">Observação: {note.trim()}</p>}
          </div>
        ) : (
          <>
            <fieldset className="bo-ct__group" aria-describedby={errors.charge_ids ? `${uid}-charge_ids-err` : undefined}>
              <legend className="bo-ct__legend">Mensalidades que este pagamento quita</legend>
              <ul className="bo-ct__picklist">
                {payable.map((ch) => (
                  <li key={ch.id}>
                    <label className="bo-ct__check">
                      <input type="checkbox" checked={ids.includes(ch.id)} onChange={() => toggle(ch.id)} />
                      <span className="bo__strong">{monthLabel(ch.period)}</span>
                      <span className="bo__muted bo-ct__nowrap">falta {formatBRL(ch.balance_cents)}</span>
                      {ch.status === 'vencida' && <StatePill tone="danger">Vencida</StatePill>}
                    </label>
                  </li>
                ))}
              </ul>
              {fieldError('charge_ids')}
            </fieldset>
            <div className="bo__grid">
              <div className={`field${errors.value ? ' field--error' : ''}`}>
                <label className="field__label" htmlFor={`${uid}-value`}>
                  Valor recebido (R$)
                </label>
                <input
                  id={`${uid}-value`}
                  className="input"
                  inputMode="decimal"
                  placeholder="0,00"
                  value={value}
                  onChange={(e) => setValue(e.target.value)}
                  aria-invalid={errors.value ? 'true' : undefined}
                  aria-describedby={errors.value ? `${uid}-value-err` : `${uid}-value-hint`}
                />
                {errors.value ? (
                  fieldError('value')
                ) : (
                  <span id={`${uid}-value-hint`} className="field__hint">
                    Escolhidas somam {formatBRL(balanceOf(payable, ids))}. Valor menor deixa a última com saldo.
                  </span>
                )}
              </div>
              <div className={`field${errors.paid_on ? ' field--error' : ''}`}>
                <label className="field__label" htmlFor={`${uid}-on`}>
                  Data do pagamento
                </label>
                <input
                  id={`${uid}-on`}
                  className="input"
                  type="date"
                  value={paidOn}
                  max={todayISO()}
                  onChange={(e) => setPaidOn(e.target.value)}
                  aria-invalid={errors.paid_on ? 'true' : undefined}
                  aria-describedby={errors.paid_on ? `${uid}-paid_on-err` : undefined}
                />
                {fieldError('paid_on')}
              </div>
            </div>
            <div className={`field${errors.note ? ' field--error' : ''}`}>
              <label className="field__label" htmlFor={`${uid}-note`}>
                Observação (opcional)
              </label>
              <input id={`${uid}-note`} className="input" placeholder="Ex.: Pix, boleto 123" maxLength={200} value={note} onChange={(e) => setNote(e.target.value)} />
              {fieldError('note')}
            </div>
          </>
        )}
      </form>
    </Modal>
  )
}

/** Ajustar valor (AJ-01, AJ-02): desconto ou isenção com motivo. */
function AdjustModal({ schoolId, charge, ledgerVersion, onClose, onDone, onConflict }) {
  const uid = useId()
  const [value, setValue] = useState('')
  const [reason, setReason] = useState('')
  const [errors, setErrors] = useState({})
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const submit = async (e) => {
    e.preventDefault()
    const { body, errors: errs } = adjustmentForm({ value, reason }, charge)
    setErrors(errs ?? {})
    if (errs) return
    setBusy(true)
    setError('')
    try {
      const v = await addAdjustment(schoolId, charge.id, { ...body, ledger_version: ledgerVersion })
      const waived = body.amount_cents === charge.balance_cents && charge.paid_cents === 0
      onDone(v, waived ? `${monthLabel(charge.period)} isenta.` : `Desconto de ${formatBRL(body.amount_cents)} em ${monthLabel(charge.period)}.`)
    } catch (err) {
      handleError(err, setError, onConflict)
      setBusy(false)
    }
  }

  return (
    <Modal
      title={`Ajustar valor de ${monthLabel(charge.period)}`}
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose} disabled={busy}>
            Cancelar
          </button>
          <button type="submit" form={`${uid}-form`} className="btn btn--primary" disabled={busy}>
            {busy ? 'Salvando…' : 'Salvar ajuste'}
          </button>
        </>
      }
    >
      <form id={`${uid}-form`} className="bo__modal-form" onSubmit={submit} noValidate>
        <p className="bo__muted">
          Desconto ou isenção combinados com a escola. Falta {formatBRL(charge.balance_cents)} nesta mensalidade.
        </p>
        {error && (
          <p className="bo__alert" role="alert">
            {error}
          </p>
        )}
        <div className={`field${errors.value ? ' field--error' : ''}`}>
          <label className="field__label" htmlFor={`${uid}-value`}>
            Valor do desconto (R$)
          </label>
          <div className="bo-ct__inline">
            <input
              id={`${uid}-value`}
              className="input"
              inputMode="decimal"
              placeholder="0,00"
              value={value}
              onChange={(e) => setValue(e.target.value)}
              aria-invalid={errors.value ? 'true' : undefined}
              aria-describedby={errors.value ? `${uid}-value-err` : undefined}
            />
            <button type="button" className="btn btn--ghost" onClick={() => setValue(centsInput(charge.balance_cents))}>
              Isentar o que falta
            </button>
          </div>
          {errors.value && (
            <span id={`${uid}-value-err`} className="field__error">
              {errors.value}
            </span>
          )}
        </div>
        <div className={`field${errors.reason ? ' field--error' : ''}`}>
          <label className="field__label" htmlFor={`${uid}-reason`}>
            Motivo
          </label>
          <input
            id={`${uid}-reason`}
            className="input"
            placeholder="Ex.: piloto, 1º mês grátis"
            maxLength={200}
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            aria-invalid={errors.reason ? 'true' : undefined}
            aria-describedby={errors.reason ? `${uid}-reason-err` : undefined}
          />
          {errors.reason && (
            <span id={`${uid}-reason-err`} className="field__error">
              {errors.reason}
            </span>
          )}
        </div>
      </form>
    </Modal>
  )
}

/** Histórico da mensalidade (TL-04): pagamentos e ajustes, com estorno. */
function HistoryModal({ schoolId, charge, entries, ledgerVersion, onClose, onDone, onConflict }) {
  const confirm = useConfirm()
  const [busy, setBusy] = useState('')
  const [error, setError] = useState('')
  const list = chargeHistory(entries, charge.id)

  const reverse = async (e) => {
    const isPay = e.kind === 'pagamento'
    const message = isPay
      ? e.split
        ? `O pagamento inteiro de ${formatBRL(e.amount_cents)} é estornado, inclusive a parte que foi para outros meses. Para corrigir o valor, estorne e registre de novo.`
        : `O pagamento de ${formatBRL(e.amount_cents)} deixa de contar e o saldo volta.`
      : `O desconto de ${formatBRL(e.amount_cents)} deixa de valer e o saldo volta.`
    if (!(await confirm({ title: isPay ? 'Estornar este pagamento?' : 'Estornar este ajuste?', message, confirmLabel: 'Estornar', tone: 'danger' })))
      return
    setBusy(e.id)
    setError('')
    try {
      const v = isPay ? await reversePayment(schoolId, e.id, ledgerVersion) : await reverseAdjustment(schoolId, e.id, ledgerVersion)
      onDone(v, isPay ? `Pagamento de ${formatBRL(e.amount_cents)} estornado.` : `Ajuste de ${formatBRL(e.amount_cents)} estornado.`)
    } catch (err) {
      handleError(err, setError, onConflict)
      setBusy('')
    }
  }

  return (
    <Modal
      title={`Histórico de ${monthLabel(charge.period)}`}
      onClose={onClose}
      footer={
        <button type="button" className="btn btn--ghost" onClick={onClose}>
          Fechar
        </button>
      }
    >
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      {list.length === 0 ? (
        <p className="bo__muted">Nenhum pagamento ou ajuste nesta mensalidade.</p>
      ) : (
        <ul className="bo-ct__history">
          {list.map((e) => (
            <li key={e.id} className={e.reversed ? 'bo-ct__history-item bo-ct__history-item--reversed' : 'bo-ct__history-item'}>
              <div>
                <p className="bo__strong">
                  {e.kind === 'pagamento' ? `Pagamento de ${formatBRL(e.cents)}` : `Desconto de ${formatBRL(e.cents)}`}
                  {e.split && <span className="bo__muted"> (parte de {formatBRL(e.amount_cents)})</span>}
                </p>
                <p className="bo__muted">
                  {e.kind === 'pagamento' ? `pago em ${dateLabel(e.paid_on)}` : 'ajuste'}
                  {e.note ? ` · ${e.note}` : ''} · {e.created_by || 'equipe Didax'}, {new Date(e.created_at).toLocaleDateString('pt-BR')}
                </p>
              </div>
              {e.reversed ? (
                <StatePill tone="muted">Estornado</StatePill>
              ) : (
                <button type="button" className="btn btn--ghost" disabled={busy === e.id} onClick={() => reverse(e)}>
                  Estornar
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
    </Modal>
  )
}

/** Encerrar o contrato antes do fim (EN-01..EN-03). */
function EndModal({ contract: c, charges, onClose, onDone, onConflict }) {
  const uid = useId()
  const [endedOn, setEndedOn] = useState(todayISO())
  const [reason, setReason] = useState('')
  const [errors, setErrors] = useState({})
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const plan = endPlan({ ended_on: endedOn, reason }, c, charges)

  const submit = async (e) => {
    e.preventDefault()
    setErrors(plan.errors ?? {})
    if (plan.errors || plan.blocked.length) return
    setBusy(true)
    setError('')
    try {
      const v = await endContract(c.school_id, { version: c.version, ended_on: endedOn, reason: reason.trim() })
      onDone(v, `Contrato encerrado em ${dateLabel(endedOn)}.`)
    } catch (err) {
      if (err.status === 409 && err.code === 'version_conflict') onConflict()
      else setError(err.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Encerrar o contrato"
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose} disabled={busy}>
            Cancelar
          </button>
          <button type="submit" form={`${uid}-form`} className="btn btn--danger" disabled={busy || plan.blocked.length > 0}>
            {busy ? 'Encerrando…' : 'Encerrar contrato'}
          </button>
        </>
      }
    >
      <form id={`${uid}-form`} className="bo__modal-form" onSubmit={submit} noValidate>
        {error && (
          <p className="bo__alert" role="alert">
            {error}
          </p>
        )}
        <div className={`field${errors.ended_on ? ' field--error' : ''}`}>
          <label className="field__label" htmlFor={`${uid}-on`}>
            Data do encerramento
          </label>
          <input
            id={`${uid}-on`}
            className="input"
            type="date"
            min={c.starts_on}
            max={todayISO() < c.ends_on ? todayISO() : c.ends_on}
            value={endedOn}
            onChange={(e) => setEndedOn(e.target.value)}
            aria-invalid={errors.ended_on ? 'true' : undefined}
            aria-describedby={errors.ended_on ? `${uid}-on-err` : undefined}
          />
          {errors.ended_on && (
            <span id={`${uid}-on-err`} className="field__error">
              {errors.ended_on}
            </span>
          )}
        </div>
        <div className={`field${errors.reason ? ' field--error' : ''}`}>
          <label className="field__label" htmlFor={`${uid}-reason`}>
            Motivo
          </label>
          <input
            id={`${uid}-reason`}
            className="input"
            maxLength={200}
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            aria-invalid={errors.reason ? 'true' : undefined}
            aria-describedby={errors.reason ? `${uid}-reason-err` : undefined}
          />
          {errors.reason && (
            <span id={`${uid}-reason-err`} className="field__error">
              {errors.reason}
            </span>
          )}
        </div>
        <div className={plan.blocked.length ? 'bo-ct__diverge' : 'bo-ct__info'} role="status">
          {plan.blocked.length > 0 ? (
            <>
              Não dá para encerrar nessa data: {plan.blocked.map(monthLabel).join(', ')} já {plan.blocked.length === 1 ? 'tem' : 'têm'} pagamento ou ajuste.
              Estorne no histórico da mensalidade antes.
            </>
          ) : plan.cancel.length > 0 ? (
            <>
              {plan.cancel.map(monthLabel).join(', ')} {plan.cancel.length === 1 ? 'é cancelada' : 'são canceladas'}. As mensalidades até{' '}
              {monthLabel(endedOn.slice(0, 7))} continuam devidas. Vagas, créditos e módulos da escola ficam como estão.
            </>
          ) : (
            <>Nenhuma mensalidade é cancelada. Vagas, créditos e módulos da escola ficam como estão.</>
          )}
        </div>
      </form>
    </Modal>
  )
}

/** Renovar (RV-01..RV-04): termos atuais para editar; começa no dia seguinte ao fim. */
function RenewModal({ contract: c, onClose, onDone, onConflict }) {
  const uid = useId()
  const fixedMonthly = c.mode === 'valor_fechado' && !(c.annual_cents > 0)
  const [form, setForm] = useState({
    teachers: String(c.teachers),
    credits_per_teacher: String(c.credits_per_teacher),
    billing_day: String(c.billing_day),
    months: '12',
    value: fixedMonthly ? centsInput(c.monthly_cents) : '',
  })
  const [errors, setErrors] = useState({})
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const set = (patch) => setForm((f) => ({ ...f, ...patch }))
  const digits = (v) => v.replace(/\D/g, '')
  const start = dayAfter(c.ends_on)

  const submit = async (e) => {
    e.preventDefault()
    const { body, errors: errs } = renewForm(c, form)
    setErrors(errs ?? {})
    if (errs) return
    setBusy(true)
    setError('')
    try {
      const v = await renewContract(c.school_id, body)
      onDone(v, `Contrato renovado a partir de ${dateLabel(start)}. As mensalidades novas estão abaixo.`)
    } catch (err) {
      if (err.status === 409 && err.code === 'version_conflict') onConflict()
      else setError(err.message)
      setBusy(false)
    }
  }
  const input = (key, label, hint) => (
    <div className={`field${errors[key] ? ' field--error' : ''}`}>
      <label className="field__label" htmlFor={`${uid}-${key}`}>
        {label}
      </label>
      <input
        id={`${uid}-${key}`}
        className="input"
        inputMode={key === 'value' ? 'decimal' : 'numeric'}
        value={form[key]}
        onChange={(e) => set({ [key]: key === 'value' ? e.target.value : digits(e.target.value) })}
        aria-invalid={errors[key] ? 'true' : undefined}
        aria-describedby={errors[key] || hint ? `${uid}-${key}-note` : undefined}
      />
      {(errors[key] || hint) && (
        <span id={`${uid}-${key}-note`} className={errors[key] ? 'field__error' : 'field__hint'}>
          {errors[key] || hint}
        </span>
      )}
    </div>
  )

  return (
    <Modal
      title="Renovar o contrato"
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose} disabled={busy}>
            Cancelar
          </button>
          <button type="submit" form={`${uid}-form`} className="btn btn--primary" disabled={busy}>
            {busy ? 'Renovando…' : 'Renovar contrato'}
          </button>
        </>
      }
    >
      <form id={`${uid}-form`} className="bo__modal-form" onSubmit={submit} noValidate>
        <p className="bo__muted">
          O contrato novo começa em {dateLabel(start)}, dia seguinte ao fim do atual, com as mensalidades da vigência inteira. As mensalidades do contrato
          atual continuam como estão.
        </p>
        {error && (
          <p className="bo__alert" role="alert">
            {error}
          </p>
        )}
        <div className="bo__grid">
          {input('teachers', 'Vagas de professor')}
          {input('credits_per_teacher', 'Créditos de IA por professor (mês)')}
          {fixedMonthly && input('value', 'Valor por mês (R$)')}
          {input('months', 'Duração (meses)')}
          {input('billing_day', 'Dia do vencimento', 'De 1 a 28.')}
        </div>
        {c.mode === 'por_professor' && <p className="bo__muted">O valor mensal acompanha as vagas pelo preço por professor do contrato atual.</p>}
      </form>
    </Modal>
  )
}
