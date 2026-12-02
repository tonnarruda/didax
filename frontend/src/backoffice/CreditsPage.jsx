import { useCallback, useEffect, useId, useState } from 'react'
import { Link } from 'react-router-dom'

import { addBalanceCheck, addTopup, getCalibration, getCredits } from './api.js'
import { useConfirm } from './Confirm.jsx'
import { CreditsMeter } from './SchoolCreditsTab.jsx'
import {
  CALIBRATION_FLAG,
  CREDITS_MODE_SHORT,
  aiFeatureLabel,
  formatCredits,
  formatDateTime,
  formatUSD,
  parseUSD,
  periodLabel,
} from './format.js'

/**
 * Créditos de IA no backoffice (SPEC-018 CR-09, CR-14, CR-15): saldo pré-pago
 * da Anthropic contra o comprometido, uso por escola e calibração dos pesos.
 */
export default function CreditsPage() {
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const load = useCallback(() => {
    getCredits()
      .then(setData)
      .catch((err) => setError(err.message))
  }, [])
  useEffect(load, [load])

  if (error && !data)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (!data) return <p className="bo__muted">Carregando…</p>

  return (
    <section className="bo__credits">
      <div className="bo__titlebar">
        <div>
          <h1 className="bo__title">Créditos de IA</h1>
          <div className="bo__subtitle">
            <span>Mês de {periodLabel(data.period)} · 1 crédito = {formatUSD(data.anthropic.micro_usd_per_credit)} de custo de referência</span>
          </div>
        </div>
      </div>
      <AnthropicCard anthropic={data.anthropic} onSaved={load} />
      <SchoolsCard schools={data.schools} above80={data.above_80} />
      <CalibrationCard />
    </section>
  )
}

function AnthropicCard({ anthropic: a, onSaved }) {
  const hasCheck = Boolean(a.check)
  const showBalance = hasCheck || a.topups.length > 0
  return (
    <div className="bo__card bo__panel">
      <div className="bo__panel-head">
        <h2 className="bo__panel-title">Saldo na Anthropic</h2>
        {showBalance && (
          <span className={`bo__pill ${a.below_committed ? 'bo__pill--suspended' : 'bo__pill--active'}`}>
            {a.below_committed ? 'Abaixo do comprometido' : 'Cobre o comprometido'}
          </span>
        )}
      </div>
      {a.below_committed && showBalance && (
        <p className="bo__alert" role="alert">
          O disponível na Anthropic não cobre o que as escolas ainda podem gastar este mês. Compre crédito antes que a IA pare para todas.
        </p>
      )}
      {!showBalance && (
        <p className="bo__muted">
          Nenhum saldo registrado. A Anthropic não tem API de saldo: confira o saldo do Console aqui e registre cada compra de crédito.
        </p>
      )}
      {showBalance && !hasCheck && (
        <p className="bo__alert" role="alert">
          Saldo ainda não conferido com o Console da Anthropic. Sem conferência, o disponível conta o gasto por dia e não inclui uso fora do Didax: confira abaixo para os
          valores baterem.
        </p>
      )}
      {hasCheck && (
        <div className="bo__kpis">
          <Kpi label="Saldo conferido" value={formatUSD(a.check.amount_micro_usd)} sub={`no Console em ${formatDateTime(a.check.at)}`} />
          <Kpi
            label="Gasto desde a conferência"
            value={formatUSD(a.spent_micro_usd)}
            sub={`${a.spent_calls} chamada(s)${a.spent_partial ? ` · ${a.spent_partial} interrompida(s), estimada(s)` : ''}`}
          />
          <Kpi
            label="Disponível agora"
            value={formatUSD(a.available_micro_usd)}
            sub={a.purchased_after_check ? `conferido + ${formatUSD(a.purchased_after_check)} de aporte − gasto` : 'conferido − gasto'}
          />
          <Kpi label="Comprometido não gasto" value={formatUSD(a.committed_unspent_micro_usd)} sub="franquias restantes + pacotes válidos" />
        </div>
      )}
      {showBalance && !hasCheck && (
        <div className="bo__kpis">
          <Kpi label="Comprado" value={formatUSD(a.purchased_micro_usd)} sub={`${a.topups.length} aporte(s)`} />
          <Kpi label="Gasto medido" value={formatUSD(a.spent_micro_usd)} sub={`desde ${a.spent_since.split('-').reverse().join('/')}`} />
          <Kpi label="Disponível" value={formatUSD(a.available_micro_usd)} sub="comprado − gasto" />
          <Kpi label="Comprometido não gasto" value={formatUSD(a.committed_unspent_micro_usd)} sub="franquias restantes + pacotes válidos" />
        </div>
      )}
      {hasCheck && a.spent_unpriced > 0 && (
        <p className="bo__alert" role="alert">
          {a.spent_unpriced} chamada(s) usaram modelo sem preço na tabela: o custo delas não está no gasto. Atualize a tabela de preços.
        </p>
      )}
      <BalanceForm kind="check" onSaved={onSaved} />
      <BalanceForm kind="topup" onSaved={onSaved} />
      {a.topups.length > 0 && (
        <details className="bo__details">
          <summary>Aportes e conferências</summary>
          <table className="bo__table" aria-label="Aportes e conferências na Anthropic">
            <tbody>
              {[...a.topups].reverse().map((t) => (
                <tr key={t.id}>
                  <td>{formatDateTime(t.at)}</td>
                  <td>{t.kind === 'conferencia' ? 'Conferência do saldo' : 'Aporte'}</td>
                  <td>{t.note || '—'}</td>
                  <td className="num">{formatUSD(t.amount_micro_usd)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </details>
      )}
    </div>
  )
}

const BALANCE_FORMS = {
  check: {
    label: 'Saldo no Console agora (US$)',
    button: 'Conferir saldo',
    busy: 'Conferindo…',
    aria: 'Conferir saldo com o Console da Anthropic',
    min: 0,
    invalid: 'Informe o saldo em dólar, de 0 a 100.000 (ex.: 10,09).',
    title: 'Conferir saldo com o Console?',
    message: (usd) =>
      `O disponível passa a partir de US$ ${usd} agora, menos o gasto de cada chamada feita depois deste momento. Copie o valor do Console da Anthropic (Billing) neste instante.`,
    done: 'Saldo conferido.',
    send: (usd, note) => addBalanceCheck({ balance_usd: usd, note }),
  },
  topup: {
    label: 'Valor do aporte (US$)',
    button: 'Registrar aporte',
    busy: 'Registrando…',
    aria: 'Registrar aporte na Anthropic',
    min: 1,
    invalid: 'Informe o valor em dólar, de 1 a 100.000 (ex.: 50 ou 50,00).',
    title: 'Registrar aporte na Anthropic?',
    message: (usd) => `Registra US$ ${usd} como crédito comprado. Confira o valor no Console da Anthropic: o Didax não tem como verificar.`,
    done: 'Aporte registrado.',
    send: (usd, note) => addTopup({ amount_usd: usd, note }),
  },
}

function BalanceForm({ kind, onSaved }) {
  const f = BALANCE_FORMS[kind]
  const uid = useId()
  const confirm = useConfirm()
  const [amount, setAmount] = useState('')
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  const submit = async (e) => {
    e.preventDefault()
    const usd = parseUSD(amount)
    if (!(usd >= f.min && usd <= 100000)) {
      setError(f.invalid)
      return
    }
    const ok = await confirm({
      title: f.title,
      message: f.message(usd.toLocaleString('pt-BR', { minimumFractionDigits: 2 })),
      confirmLabel: f.button,
    })
    if (!ok) return
    setBusy(true)
    try {
      await f.send(usd, note.trim())
      setAmount('')
      setNote('')
      setError('')
      setNotice(f.done)
      onSaved()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <form className="bo__topup" onSubmit={submit} aria-label={f.aria}>
        <div className="field">
          <label className="field__label" htmlFor={`${uid}-usd`}>
            {f.label}
          </label>
          <input id={`${uid}-usd`} className="input" inputMode="decimal" value={amount} onChange={(e) => setAmount(e.target.value)} placeholder="0,00" />
        </div>
        <div className="field bo__topup-note">
          <label className="field__label" htmlFor={`${uid}-note`}>
            Observação (opcional)
          </label>
          <input id={`${uid}-note`} className="input" maxLength={300} value={note} onChange={(e) => setNote(e.target.value)} />
        </div>
        <button className={`btn ${kind === 'check' ? 'btn--primary' : 'btn--ghost'}`} type="submit" disabled={busy}>
          {busy ? f.busy : f.button}
        </button>
      </form>
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      {notice && (
        <p className="bo__ok" role="status">
          {notice}
        </p>
      )}
    </>
  )
}

function Kpi({ label, value, sub }) {
  return (
    <div className="bo__kpi">
      <span className="bo__kpi-label">{label}</span>
      <span className="bo__kpi-value">{value}</span>
      {sub && <span className="bo__kpi-sub">{sub}</span>}
    </div>
  )
}

function SchoolsCard({ schools, above80 }) {
  return (
    <div className="bo__card bo__panel">
      <div className="bo__panel-head">
        <h2 className="bo__panel-title">Uso da franquia por escola</h2>
        <span className="bo__muted">{above80.length ? `${above80.length} escola(s) acima de 80%` : 'Nenhuma escola acima de 80%'}</span>
      </div>
      {schools.length === 0 ? (
        <p className="bo__empty bo__empty--inline">Nenhuma escola cadastrada.</p>
      ) : (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-label="Uso da franquia por escola">
            <thead>
              <tr>
                <th>Escola</th>
                <th>Modo</th>
                <th>Uso</th>
                <th className="num">Usado</th>
                <th className="num">Disponível</th>
              </tr>
            </thead>
            <tbody>
              {schools.map((s) => (
                <tr key={s.school_id}>
                  <td data-primary className="bo__strong">
                    <Link to={`/backoffice/escolas/${encodeURIComponent(s.school_id)}/creditos`}>{s.school_name}</Link>
                  </td>
                  <td data-label="Modo">
                    {CREDITS_MODE_SHORT[s.balance.mode] ?? s.balance.mode}
                    {s.balance.blocked && <span className="bo__pill bo__pill--suspended bo__pill--inline">Bloqueada</span>}
                  </td>
                  <td data-label="Uso" className="bo__cell-meter">
                    <CreditsMeter used={s.balance.used} allowance={s.balance.allowance} label={`Uso da franquia de ${s.school_name}`} />
                    <span className="bo__muted">{s.balance.allowance ? `${s.percent}%` : 'sem franquia'}</span>
                  </td>
                  <td data-label="Usado" className="num">
                    {formatCredits(s.balance.used)} / {formatCredits(s.balance.allowance)}
                  </td>
                  <td data-label="Disponível" className="num">
                    {formatCredits(s.balance.available)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}

/** CR-15: custo real por crédito, por funcionalidade e mês. */
function CalibrationCard() {
  const [months, setMonths] = useState(3)
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  useEffect(() => {
    getCalibration(months)
      .then((d) => {
        setData(d)
        setError('')
      })
      .catch((err) => setError(err.message))
  }, [months])

  return (
    <div className="bo__card bo__panel">
      <div className="bo__panel-head">
        <h2 className="bo__panel-title">Calibração dos pesos</h2>
        <label className="bo__inline-field">
          <span className="bo__muted">Período</span>
          <select className="select" value={months} onChange={(e) => setMonths(Number(e.target.value))}>
            <option value={1}>Mês atual</option>
            <option value={3}>3 meses</option>
            <option value={6}>6 meses</option>
            <option value={12}>12 meses</option>
          </select>
        </label>
      </div>
      <p className="bo__muted">
        Quanto 1 crédito custou de fato em cada funcionalidade. Acima de {formatUSD(data?.reference_micro_usd_per_credit ?? 20000)} o peso está
        baixo (prejuízo); abaixo da metade disso, alto (encarece o assento).
      </p>
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      {data && data.items.length === 0 && <p className="bo__empty bo__empty--inline">Sem uso de IA no período.</p>}
      {data && data.items.length > 0 && (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-label="Calibração dos pesos">
            <thead>
              <tr>
                <th>Mês</th>
                <th>Funcionalidade</th>
                <th className="num">Peso</th>
                <th className="num">Créditos</th>
                <th className="num">Chamadas</th>
                <th className="num">Custo real</th>
                <th className="num">Por crédito</th>
                <th>Leitura</th>
              </tr>
            </thead>
            <tbody>
              {data.items.map((r) => {
                const flag = CALIBRATION_FLAG[r.flag]
                return (
                  <tr key={`${r.period}-${r.feature}`}>
                    <td data-label="Mês">{periodLabel(r.period)}</td>
                    <td data-primary>{aiFeatureLabel(r.feature)}</td>
                    <td data-label="Peso" className="num">
                      {r.weight || '—'}
                    </td>
                    <td data-label="Créditos" className="num">
                      {formatCredits(r.credits)}
                    </td>
                    <td data-label="Chamadas" className="num">
                      {formatCredits(r.calls)}
                    </td>
                    <td data-label="Custo real" className="num">
                      {formatUSD(r.cost_micro_usd)}
                    </td>
                    <td data-label="Por crédito" className="num">
                      {r.credits > 0 ? formatUSD(r.micro_usd_per_credit) : '—'}
                    </td>
                    <td data-label="Leitura">{flag ? <span className={`bo__flag bo__flag--${flag.tone}`}>{flag.label}</span> : <span className="bo__muted">Dentro da faixa</span>}</td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}
