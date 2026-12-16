import { cloneElement, useCallback, useEffect, useId, useState } from 'react'
import { Link } from 'react-router-dom'

import { IconDocRecent } from '../components/icons/Icons.jsx'
import { clearChargePaid, getSchoolContract, registerSchoolContract, setChargePaid, updateContract } from './api.js'
import { useConfirm } from './Confirm.jsx'
import {
  CHARGE_STATUS,
  DIVERGENCE_LABEL,
  FINANCE,
  chargesSummary,
  contractEdit,
  contractEditEffects,
  contractFacts,
  dateLabel,
  divergenceValue,
  emptyRegisterForm,
  monthLabel,
  paidError,
  registerContract,
  registerSummary,
  todayISO,
} from './contracts.js'
import { FLUENCY_ADDON, MODULE_PACKAGES } from './format.js'
import { formatBRL } from './proposals.js'
import './contracts.css'

/** Selo de situação com o tom do estado (tokens --status-*). */
export function StatePill({ tone, children }) {
  return <span className={`bo-state bo-state--${tone}`}>{children}</span>
}

/**
 * Contrato e cobranças da escola (SPEC-024 CT, BL): o que foi vendido manda
 * nos números da escola; as cobranças de cada mês são marcadas como pagas à
 * mão (a cobrança é emitida fora do sistema).
 */
export default function ContractPanel({ school, teachersInUse, onChanged }) {
  const [view, setView] = useState(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [editing, setEditing] = useState(false)
  const [registering, setRegistering] = useState(false)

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
          setNotice('Contrato cadastrado. A escola já segue os números dele e a primeira cobrança está abaixo.')
          onChanged?.()
        }}
      />
    )
  if (!c)
    return (
      <div className="bo-empty bo-ct__empty">
        <IconDocRecent className="bo-empty__icon" aria-hidden="true" />
        <p className="bo-empty__title">Esta escola ainda não tem contrato</p>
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
    )

  const changed = (v, msg) => {
    setView(v)
    setNotice(msg)
    setError('')
    onChanged?.()
  }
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
            <button type="button" className="btn btn--ghost" onClick={() => setEditing(true)}>
              Editar contrato
            </button>
          )}
        </div>
        {editing ? (
          <ContractForm
            contract={c}
            teachersInUse={teachersInUse}
            onCancel={() => setEditing(false)}
            onSaved={(v) => {
              setEditing(false)
              changed(v, 'Contrato salvo. A escola já segue a versão nova.')
            }}
            onConflict={() => {
              setEditing(false)
              setError('Outra pessoa salvou o contrato antes. A tela foi atualizada: confira e edite de novo.')
              load()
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

      <Charges school={school} view={view} onChanged={changed} onError={(m) => setError(m)} />

      {view.versions.length > 1 && (
        <details className="bo-fold">
          <summary className="bo-fold__summary">Versões anteriores ({view.versions.length - 1})</summary>
          <ul className="bo-fold__body bo-ct__versions">
            {view.versions
              .filter((v) => v.version !== c.version)
              .map((v) => (
                <li key={v.version}>
                  <strong>Versão {v.version}</strong> · {v.teachers} professores · {v.credits_per_teacher} créditos por professor · {formatBRL(v.monthly_cents)}{' '}
                  por mês · até {dateLabel(v.ends_on)}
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

function ContractForm({ contract: c, teachersInUse, onCancel, onSaved, onConflict }) {
  const confirm = useConfirm()
  const uid = useId()
  const [form, setForm] = useState({
    teachers: String(c.teachers),
    credits_per_teacher: String(c.credits_per_teacher),
    billing_day: String(c.billing_day),
    ends_on: c.ends_on,
    notes: c.notes ?? '',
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
    const effects = contractEditEffects(c, body, teachersInUse)
    if (effects.length && !(await confirm({ title: 'Salvar a versão nova do contrato?', message: effects.join(' '), confirmLabel: 'Salvar contrato' }))) return
    setBusy(true)
    setError('')
    try {
      onSaved(await updateContract(c.school_id, body))
    } catch (err) {
      if (err.status === 409) onConflict()
      else setError(err.message)
    } finally {
      setBusy(false)
    }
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
        {field(
          'ends_on',
          'Fim da vigência',
          <input className="input" type="date" value={form.ends_on} min={c.starts_on} onChange={(e) => set({ ends_on: e.target.value })} />,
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

/** Cobranças do contrato, mês a mês (BL-01..BL-04). */
function Charges({ school, view, onChanged, onError }) {
  const confirm = useConfirm()
  const [paying, setPaying] = useState('')
  const [busy, setBusy] = useState('')
  const sum = chargesSummary(view.charges)
  const charges = [...view.charges].reverse() // mais recente primeiro

  const undo = async (ch) => {
    if (
      !(await confirm({
        title: `Desfazer o pagamento de ${monthLabel(ch.period)}?`,
        message: 'A cobrança volta a ficar em aberto (ou vencida, se já passou do vencimento).',
        confirmLabel: 'Desfazer pagamento',
        tone: 'danger',
      }))
    )
      return
    setBusy(ch.id)
    try {
      onChanged(await clearChargePaid(school.id, ch.id), `Pagamento de ${monthLabel(ch.period)} desfeito.`)
    } catch (err) {
      onError(err.message)
    } finally {
      setBusy('')
    }
  }

  return (
    <section className="bo-section" aria-labelledby="ct-charges">
      <div className="bo-section__head">
        <h2 id="ct-charges" className="bo-section__title">
          Cobranças
        </h2>
        <p className="bo-section__sub">
          {sum.count.vencida > 0 && (
            <>
              <strong className="bo-ct__overdue bo-ct__nowrap">{formatBRL(sum.vencida)} vencido</strong> ·{' '}
            </>
          )}
          <span className="bo-ct__nowrap">{formatBRL(sum.em_aberto)} em aberto</span> · <span className="bo-ct__nowrap">{formatBRL(sum.paga)} pago</span>
        </p>
      </div>
      {charges.length === 0 ? (
        <p className="bo__muted">A primeira cobrança aparece no mês de início do contrato.</p>
      ) : (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-label="Cobranças do contrato">
            <thead>
              <tr>
                <th>Mês</th>
                <th>Vencimento</th>
                <th className="num">Valor</th>
                <th>Situação</th>
                <th>Pagamento</th>
                <th>
                  <span className="bo__sr-only">Ação</span>
                </th>
              </tr>
            </thead>
            <tbody>
              {charges.map((ch) => {
                const st = CHARGE_STATUS[ch.status] ?? CHARGE_STATUS.em_aberto
                return (
                  <tr key={ch.id}>
                    <td data-primary>
                      <span className="bo__strong">{monthLabel(ch.period)}</span>
                    </td>
                    <td data-label="Vencimento">{dateLabel(ch.due_on)}</td>
                    <td className="num bo-ct__nowrap" data-label="Valor">
                      {formatBRL(ch.amount_cents)}
                    </td>
                    <td data-label="Situação">
                      <StatePill tone={st.tone}>{st.label}</StatePill>
                    </td>
                    <td data-label="Pagamento">
                      {ch.paid_on ? (
                        <>
                          {dateLabel(ch.paid_on)}
                          {ch.paid_note && <span className="bo__cell-sub">{ch.paid_note}</span>}
                        </>
                      ) : (
                        <span className="bo__muted">—</span>
                      )}
                    </td>
                    <td className="bo-ct__rowaction">
                      {paying === ch.id ? (
                        <PayForm
                          charge={ch}
                          onCancel={() => setPaying('')}
                          onDone={(v) => {
                            setPaying('')
                            onChanged(v, `${monthLabel(ch.period)} marcado como pago.`)
                          }}
                          schoolId={school.id}
                        />
                      ) : ch.paid_on ? (
                        <button type="button" className="btn btn--ghost" disabled={busy === ch.id} onClick={() => undo(ch)}>
                          Desfazer
                        </button>
                      ) : (
                        <button type="button" className="btn btn--ghost" onClick={() => setPaying(ch.id)}>
                          Marcar como paga
                        </button>
                      )}
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}

/** Marcação de pagamento na própria linha: data (hoje por padrão) e observação. */
export function PayForm({ schoolId, charge, onCancel, onDone }) {
  const uid = useId()
  const [paidOn, setPaidOn] = useState(todayISO())
  const [note, setNote] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const submit = async (e) => {
    e.preventDefault()
    const msg = paidError({ paid_on: paidOn, note })
    setError(msg)
    if (msg) return
    setBusy(true)
    try {
      onDone(await setChargePaid(schoolId, charge.id, { paid_on: paidOn, note: note.trim() }))
    } catch (err) {
      setError(err.message)
      setBusy(false)
    }
  }
  return (
    <form className="bo-ct__pay" onSubmit={submit} noValidate aria-label={`Pagamento de ${monthLabel(charge.period)}`}>
      <label className="bo__sr-only" htmlFor={`${uid}-on`}>
        Data do pagamento
      </label>
      <input id={`${uid}-on`} className="input" type="date" value={paidOn} max={todayISO()} onChange={(e) => setPaidOn(e.target.value)} />
      <label className="bo__sr-only" htmlFor={`${uid}-note`}>
        Observação
      </label>
      <input
        id={`${uid}-note`}
        className="input"
        placeholder="Observação (ex.: boleto 123)"
        maxLength={200}
        value={note}
        onChange={(e) => setNote(e.target.value)}
      />
      <div className="bo-ct__pay-actions">
        <button type="button" className="btn btn--ghost" onClick={onCancel} disabled={busy}>
          Cancelar
        </button>
        <button type="submit" className="btn btn--primary" disabled={busy}>
          {busy ? 'Salvando…' : 'Confirmar'}
        </button>
      </div>
      {error && (
        <span className="field__error bo-ct__pay-error" role="alert">
          {error}
        </span>
      )}
    </form>
  )
}
