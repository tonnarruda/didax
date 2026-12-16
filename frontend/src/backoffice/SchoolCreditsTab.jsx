import { useCallback, useEffect, useId, useState } from 'react'
import { Link } from 'react-router-dom'

import './statement.css'

import { adjustGrant, getSchoolCredits, grantCredits, setSchoolCredits } from './api.js'
import { useConfirm } from './Confirm.jsx'
import { marginFacts } from './contracts.js'
import {
  CREDITS_MODE_LABEL,
  GRANT_REASON_LABEL,
  PACKAGES,
  aiFeatureLabel,
  creditsPercent,
  formatCredits,
  formatDate,
  formatDateTime,
  grantConfirm,
  grantPayload,
  modeConfirm,
  periodLabel,
} from './format.js'

/** Aba "Créditos de IA" da escola (SPEC-018 CR-13). */
export default function SchoolCreditsTab({ school }) {
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  const load = useCallback(() => {
    getSchoolCredits(school.id)
      .then(setData)
      .catch((err) => setError(err.message))
  }, [school.id])
  useEffect(load, [load])

  if (error && !data)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (!data) return <p className="bo__muted">Carregando…</p>

  const done = (msg) => {
    setError('')
    setNotice(msg)
    load()
  }
  const failed = (err) => {
    setNotice('')
    setError(err.message)
  }

  return (
    <div className="bo__credits">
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
      <BalanceCard balance={data.balance} grants={data.grants} />
      <MarginCard margin={data.margin} period={data.balance.period} />
      <div className="bo__credits-grid">
        <ConfigCard school={school} balance={data.balance} onDone={done} onError={failed} />
        <GrantCard school={school} onDone={done} onError={failed} />
      </div>
      <UsageCard byUser={data.by_user} byFeature={data.by_feature} period={data.balance.period} />
      <GrantsCard school={school} grants={data.grants} onDone={done} onError={failed} />
      <StatementCard school={school} />
    </div>
  )
}

/** Barra de uso da franquia (0–100%), com faixa de alerta em 80%. */
export function CreditsMeter({ used, allowance, label }) {
  const percent = creditsPercent(used, allowance)
  const tone = percent === null ? 'ok' : percent >= 100 ? 'out' : percent >= 80 ? 'warn' : 'ok'
  return (
    <div
      className={`bo__meter bo__meter--${tone}`}
      role="meter"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent ?? 0}
    >
      <span className="bo__meter-fill" style={{ width: `${percent ?? 0}%` }} />
    </div>
  )
}

function BalanceCard({ balance, grants }) {
  const usable = grants.filter((g) => g.usable)
  const extra = usable.reduce((sum, g) => sum + g.remaining, 0)
  const percent = creditsPercent(balance.used, balance.allowance)
  return (
    <ul className="bo-stats bo-stats--3" aria-label={`Créditos de ${periodLabel(balance.period)}`}>
      <li>
        <div className="bo-stats__item">
          <span className="bo-stats__label">Franquia de {periodLabel(balance.period)}</span>
          <span className="bo-stats__value">
            {formatCredits(balance.used)} <small className="bo__kpi-of">de {formatCredits(balance.allowance)}</small>
          </span>
          <CreditsMeter used={balance.used} allowance={balance.allowance} label="Uso da franquia do mês" />
          <span className="bo-stats__sub">{percent === null ? 'Sem franquia: informe abaixo, em Configuração' : `${percent}% da franquia usada`}</span>
        </div>
      </li>
      <li>
        <div className="bo-stats__item">
          <span className="bo-stats__label">Créditos extras</span>
          <span className="bo-stats__value">{formatCredits(extra)}</span>
          <span className="bo-stats__sub">{usable.length ? `em ${usable.length} pacote(s) válido(s)` : 'nenhum pacote válido'}</span>
        </div>
      </li>
      <li>
        <div className="bo-stats__item">
          <span className="bo-stats__label">Disponível agora</span>
          <span className="bo-stats__value">{formatCredits(balance.available)}</span>
          <span className="bo-stats__sub">
            {balance.blocked ? 'IA bloqueada para os professores' : balance.mode === 'sombra' ? 'Modo sombra: registra, nunca bloqueia' : 'Bloqueio ligado: IA liberada'}
          </span>
        </div>
      </li>
    </ul>
  )
}

/**
 * Margem da IA no mês (SPEC-024 EX-03): valor do contrato menos o custo de IA,
 * no câmbio do contrato. Só aparece com contrato vigente; é indicador, não
 * cobrança.
 */
function MarginCard({ margin, period }) {
  const f = marginFacts(margin)
  if (!f) return null
  return (
    <ul className="bo-stats bo-stats--3" aria-label={`Margem da IA em ${periodLabel(period)}`}>
      <li>
        <div className="bo-stats__item">
          <span className="bo-stats__label">Valor do contrato no mês</span>
          <span className="bo-stats__value">{f.revenue}</span>
          <span className="bo-stats__sub">receita mensal do contrato vigente</span>
        </div>
      </li>
      <li>
        <div className="bo-stats__item">
          <span className="bo-stats__label">Custo de IA em {periodLabel(period)}</span>
          <span className="bo-stats__value">{f.cost}</span>
          <span className="bo-stats__sub">{f.costSub}</span>
        </div>
      </li>
      <li>
        <div className="bo-stats__item">
          <span className="bo-stats__label">Margem da IA</span>
          <span className={`bo-stats__value${f.bad ? ' bo-stats__value--bad' : ''}`}>{f.margin}</span>
          <span className="bo-stats__sub">{f.marginSub}</span>
        </div>
      </li>
    </ul>
  )
}

/** Configuração da escola (CR-03): franquia mensal contratada e modo. */
function ConfigCard({ school, balance, onDone, onError }) {
  const uid = useId()
  const confirm = useConfirm()
  const [monthly, setMonthly] = useState(String(balance.allowance))
  const [mode, setMode] = useState(balance.mode)
  const [busy, setBusy] = useState(false)

  const submit = async (e) => {
    e.preventDefault()
    const n = Number(monthly)
    if (monthly === '' || !Number.isInteger(n) || n < 0 || n > 1000000) {
      onError(new Error('Franquia mensal: de 0 a 1.000.000 créditos.'))
      return
    }
    if (mode !== balance.mode && !(await confirm(modeConfirm(school.name, mode)))) return
    setBusy(true)
    try {
      await setSchoolCredits(school.id, { credits_monthly: n, credits_mode: mode })
      onDone('Configuração salva. A franquia vale já para este mês.')
    } catch (err) {
      onError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="bo__card bo__panel" onSubmit={submit}>
      <h2 className="bo__panel-title">Configuração</h2>
      <div className="field">
        <label className="field__label" htmlFor={`${uid}-monthly`}>
          Franquia mensal contratada (créditos)
        </label>
        <input
          id={`${uid}-monthly`}
          className="input"
          inputMode="numeric"
          value={monthly}
          onChange={(e) => setMonthly(e.target.value.replace(/\D/g, ''))}
          aria-describedby={`${uid}-monthly-hint`}
        />
        <span id={`${uid}-monthly-hint`} className="field__hint">
          Total da escola por mês. Com contrato, o valor vem da aba Contrato: mudar aqui é exceção, vale já no mês corrente e cancela a redução agendada. O que já foi gasto continua contando.
        </span>
      </div>
      <fieldset className="bo__radios">
        <legend className="field__label">Modo</legend>
        {['sombra', 'ativo'].map((m) => (
          <label key={m} className="bo__check">
            <input type="radio" name={`${uid}-mode`} value={m} checked={mode === m} onChange={() => setMode(m)} />
            {CREDITS_MODE_LABEL[m]}
          </label>
        ))}
      </fieldset>
      <div className="bo__formactions">
        <button className="btn btn--primary" type="submit" disabled={busy}>
          {busy ? 'Salvando…' : 'Salvar configuração'}
        </button>
      </div>
    </form>
  )
}

/** Liberação de créditos (CR-10): pacote do catálogo ou quantidade livre. */
function GrantCard({ school, onDone, onError }) {
  const uid = useId()
  const confirm = useConfirm()
  const [pkg, setPkg] = useState('M')
  const [credits, setCredits] = useState('')
  const [reason, setReason] = useState('pacote_vendido')
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (e) => {
    e.preventDefault()
    const { body, error } = grantPayload({ pkg: pkg === 'livre' ? '' : pkg, credits, reason, note })
    if (error) {
      onError(new Error(error))
      return
    }
    if (!(await confirm(grantConfirm(school.name, body)))) return
    setBusy(true)
    try {
      const g = await grantCredits(school.id, body)
      setNote('')
      setCredits('')
      onDone(`${formatCredits(g.credits)} créditos liberados, válidos até ${formatDate(g.expires_at)}.`)
    } catch (err) {
      onError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="bo__card bo__panel" onSubmit={submit}>
      <h2 className="bo__panel-title">Liberar créditos</h2>
      <fieldset className="bo__radios bo__radios--inline">
        <legend className="field__label">Pacote</legend>
        {PACKAGES.map((p) => (
          <label key={p.key} className="bo__check">
            <input type="radio" name={`${uid}-pkg`} value={p.key} checked={pkg === p.key} onChange={() => setPkg(p.key)} />
            {p.key} · {formatCredits(p.credits)}
          </label>
        ))}
        <label className="bo__check">
          <input type="radio" name={`${uid}-pkg`} value="livre" checked={pkg === 'livre'} onChange={() => setPkg('livre')} />
          Outra quantidade
        </label>
      </fieldset>
      {pkg === 'livre' && (
        <div className="field">
          <label className="field__label" htmlFor={`${uid}-n`}>
            Créditos
          </label>
          <input id={`${uid}-n`} className="input" inputMode="numeric" value={credits} onChange={(e) => setCredits(e.target.value.replace(/[^\d.]/g, ''))} />
        </div>
      )}
      <div className="field">
        <label className="field__label" htmlFor={`${uid}-reason`}>
          Motivo
        </label>
        <select id={`${uid}-reason`} className="select" value={reason} onChange={(e) => setReason(e.target.value)}>
          {Object.entries(GRANT_REASON_LABEL).map(([k, v]) => (
            <option key={k} value={k}>
              {v}
            </option>
          ))}
        </select>
      </div>
      <div className="field">
        <label className="field__label" htmlFor={`${uid}-note`}>
          Observação (opcional)
        </label>
        <input id={`${uid}-note`} className="input" maxLength={300} value={note} onChange={(e) => setNote(e.target.value)} placeholder="Ex.: NF 1234, pedido da coordenação" />
      </div>
      <div className="bo__formactions">
        <button className="btn btn--primary" type="submit" disabled={busy}>
          {busy ? 'Liberando…' : 'Liberar créditos'}
        </button>
      </div>
    </form>
  )
}

function UsageCard({ byUser, byFeature, period }) {
  // Sem uso no mês, a seção some: o resumo de cima já mostra 0 usado.
  if (!byUser.length && !byFeature.length) return null
  return (
    <div className="bo__credits-grid">
      <div className="bo__card bo__panel">
        <h2 className="bo__panel-title">Por pessoa em {periodLabel(period)}</h2>
        <table className="bo__table" aria-label="Consumo por pessoa">
          <tbody>
            {byUser.map((u) => (
              <tr key={u.user_id || '-'}>
                <td>{u.name || u.user_id || 'Sem usuário'}</td>
                <td className="num">{formatCredits(u.credits)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="bo__card bo__panel">
        <h2 className="bo__panel-title">Por funcionalidade</h2>
        <table className="bo__table" aria-label="Consumo por funcionalidade">
          <tbody>
            {byFeature.map((f) => (
              <tr key={f.feature}>
                <td>{aiFeatureLabel(f.feature)}</td>
                <td className="num">{formatCredits(f.credits)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}

/** Pacotes liberados, com ajuste (CR-10). */
function GrantsCard({ school, grants, onDone, onError }) {
  const [adjusting, setAdjusting] = useState(null)
  if (!grants.length) return null
  return (
    <div className="bo__card bo__panel">
      <h2 className="bo__panel-title">Pacotes liberados</h2>
      <div className="bo__tablewrap">
        <table className="bo__table bo__table--cards" aria-label="Pacotes liberados">
          <thead>
            <tr>
              <th>Liberado em</th>
              <th>Motivo</th>
              <th className="num">Créditos</th>
              <th className="num">Saldo</th>
              <th>Vale até</th>
              <th aria-label="Ações" />
            </tr>
          </thead>
          <tbody>
            {grants.map((g) => (
              <tr key={g.id} className={g.usable ? '' : 'bo__row--muted'}>
                <td data-primary>{formatDateTime(g.created_at)}</td>
                <td data-label="Motivo">
                  {GRANT_REASON_LABEL[g.reason] ?? g.reason}
                  {g.note && <span className="bo__muted"> · {g.note}</span>}
                </td>
                <td data-label="Créditos" className="num">
                  {formatCredits(g.credits)}
                </td>
                <td data-label="Saldo" className="num">
                  {formatCredits(g.remaining)}
                </td>
                <td data-label="Vale até">{g.usable ? formatDate(g.expires_at) : g.remaining ? 'Vencido' : 'Esgotado'}</td>
                <td className="bo__actions">
                  {g.remaining > 0 && (
                    <button type="button" className="btn btn--ghost bo__btn-sm" onClick={() => setAdjusting(g)}>
                      Ajustar
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {adjusting && (
        <AdjustForm
          school={school}
          grant={adjusting}
          onCancel={() => setAdjusting(null)}
          onDone={(msg) => {
            setAdjusting(null)
            onDone(msg)
          }}
          onError={onError}
        />
      )}
    </div>
  )
}

function AdjustForm({ school, grant, onCancel, onDone, onError }) {
  const uid = useId()
  const confirm = useConfirm()
  const [credits, setCredits] = useState('')
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (e) => {
    e.preventDefault()
    const n = Number(credits)
    if (!Number.isInteger(n) || n < 1 || n > grant.remaining) {
      onError(new Error(`Informe de 1 a ${formatCredits(grant.remaining)} créditos.`))
      return
    }
    if (!note.trim()) {
      onError(new Error('Informe o motivo do ajuste.'))
      return
    }
    const ok = await confirm({
      title: 'Tirar créditos do pacote?',
      message: `Saem ${formatCredits(n)} créditos do pacote de ${school.name} (saldo atual ${formatCredits(grant.remaining)}). O ajuste fica no extrato e na auditoria.`,
      confirmLabel: 'Ajustar',
      tone: 'danger',
    })
    if (!ok) return
    setBusy(true)
    try {
      await adjustGrant(school.id, grant.id, { credits: n, note: note.trim() })
      onDone(`${formatCredits(n)} créditos retirados do pacote.`)
    } catch (err) {
      onError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="bo__adjust" onSubmit={submit} aria-label="Ajustar pacote">
      <div className="field">
        <label className="field__label" htmlFor={`${uid}-n`}>
          Créditos a retirar
        </label>
        <input id={`${uid}-n`} className="input" inputMode="numeric" value={credits} onChange={(e) => setCredits(e.target.value.replace(/\D/g, ''))} />
      </div>
      <div className="field bo__adjust-note">
        <label className="field__label" htmlFor={`${uid}-note`}>
          Motivo
        </label>
        <input id={`${uid}-note`} className="input" maxLength={300} value={note} onChange={(e) => setNote(e.target.value)} />
      </div>
      <div className="bo__formactions">
        <button className="btn btn--danger" type="submit" disabled={busy}>
          {busy ? 'Ajustando…' : 'Ajustar'}
        </button>
        <button className="btn btn--ghost" type="button" onClick={onCancel} disabled={busy}>
          Cancelar
        </button>
      </div>
    </form>
  )
}

/**
 * Extrato da escola (CR-13): o documento mensal, separado por mês, que o
 * Didax envia à escola. A lista crua de movimentações saiu daqui: o extrato
 * mostra as mesmas linhas, agrupadas e com os nomes do cadastro.
 */
function StatementCard({ school }) {
  const base = `/escolas/${encodeURIComponent(school.id)}/extrato`
  return (
    <div className="bo__card bo__panel bo__statementcard">
      <div>
        <h2 className="bo__panel-title">Extrato de uso</h2>
        <p className="bo__muted">Resumo do mês, uso por pessoa e por funcionalidade e as movimentações. Abra para conferir e baixar o PDF para enviar à escola.</p>
      </div>
      <Link className="btn btn--primary" to={base}>
        Abrir extrato
      </Link>
    </div>
  )
}
