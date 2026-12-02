import { useCallback, useEffect, useId, useState } from 'react'
import { Link } from 'react-router-dom'

import { IconHistory, IconPlus, IconSparkles, IconTransfer } from '../components/icons/Icons.jsx'
import { Modal } from '../components/ui.jsx'
import { addBalanceCheck, addTopup, getCalibration, getCredits } from './api.js'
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

const CREDIT_TABS = [
  { id: 'saldo', label: 'Saldo Anthropic', Icon: IconSparkles },
  { id: 'lancamentos', label: 'Aportes e Conferências', Icon: IconTransfer },
]

/**
 * Créditos de IA no backoffice (SPEC-018 CR-09, CR-14, CR-15): saldo pré-pago
 * da Anthropic contra o comprometido, uso por escola e calibração dos pesos.
 * Aportes e conferências do saldo abrem em modal a partir do topo.
 */
export default function CreditsPage() {
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [tab, setTab] = useState('saldo')
  const [form, setForm] = useState(null) // 'check' | 'topup' | null
  const [notice, setNotice] = useState('')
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

  const a = data.anthropic
  return (
    <section className="bo__credits">
      <div className="bo__titlebar">
        <div>
          <h1 className="bo__title">Créditos de IA</h1>
          <div className="bo__subtitle">
            <span>Mês de {periodLabel(data.period)} · 1 crédito = {formatUSD(a.micro_usd_per_credit)} de custo de referência</span>
          </div>
        </div>
      </div>

      <div className="bo__credits-bar">
        <CreditTabs active={tab} onChange={setTab} counts={{ lancamentos: a.topups.length }} />
        <div className="bo__credits-actions">
          <button type="button" className="btn btn--primary" onClick={() => setForm('topup')}>
            <IconPlus /> Registrar aporte
          </button>
          <button type="button" className="btn btn--ghost" onClick={() => setForm('check')}>
            <IconHistory /> Conferir saldo
          </button>
        </div>
      </div>

      {notice && (
        <p className="bo__ok" role="status">
          {notice}
        </p>
      )}

      {tab === 'saldo' && (
        <div className="bo__tabpanel" role="tabpanel" id="credits-panel-saldo" aria-labelledby="credits-tab-saldo">
          <BalanceCard anthropic={a} onCheck={() => setForm('check')} />
          <SchoolsCard schools={data.schools} above80={data.above_80} />
          <CalibrationCard />
        </div>
      )}
      {tab === 'lancamentos' && (
        <div className="bo__tabpanel" role="tabpanel" id="credits-panel-lancamentos" aria-labelledby="credits-tab-lancamentos">
          <EntriesCard topups={a.topups} />
        </div>
      )}

      {form && (
        <BalanceModal
          kind={form}
          onClose={() => setForm(null)}
          onSaved={(msg) => {
            setForm(null)
            setNotice(msg)
            load()
          }}
        />
      )}
    </section>
  )
}

function CreditTabs({ active, onChange, counts }) {
  const onKey = (e) => {
    const i = CREDIT_TABS.findIndex((t) => t.id === active)
    const next = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: CREDIT_TABS.length - 1 }[e.key]
    if (next === undefined) return
    e.preventDefault()
    const t = CREDIT_TABS[(next + CREDIT_TABS.length) % CREDIT_TABS.length]
    onChange(t.id)
    document.getElementById(`credits-tab-${t.id}`)?.focus()
  }
  return (
    <div className="bo__tabs bo__credits-tabs" role="tablist" aria-label="Seções de créditos de IA" onKeyDown={onKey}>
      {CREDIT_TABS.map(({ id, label, Icon }) => (
        <button
          key={id}
          id={`credits-tab-${id}`}
          type="button"
          role="tab"
          aria-selected={active === id}
          aria-controls={`credits-panel-${id}`}
          tabIndex={active === id ? 0 : -1}
          className="bo__tab"
          onClick={() => onChange(id)}
        >
          <Icon />
          {label}
          {counts[id] > 0 && <span className="bo__tab-count">{counts[id]}</span>}
        </button>
      ))}
    </div>
  )
}

function BalanceCard({ anthropic: a, onCheck }) {
  const hasCheck = Boolean(a.check)
  const showBalance = hasCheck || a.topups.length > 0
  return (
    <div className="bo__card bo__panel">
      <div className="bo__panel-head">
        <h2 className="bo__panel-title">Visão geral do saldo</h2>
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
        <div className="bo__empty bo__empty--inline">
          <p>Nenhum saldo registrado. A Anthropic não tem API de saldo: confira o saldo do Console e registre cada compra de crédito.</p>
          <button type="button" className="btn btn--primary" onClick={onCheck}>
            <IconHistory /> Conferir saldo
          </button>
        </div>
      )}
      {showBalance && !hasCheck && (
        <p className="bo__alert" role="alert">
          Saldo ainda não conferido com o Console da Anthropic. Sem conferência, o disponível conta o gasto por dia e não inclui uso fora do Didax: use “Conferir saldo” para
          os valores baterem.
        </p>
      )}
      {hasCheck && (
        <div className="bo__kpi-tiles">
          <Kpi label="Saldo conferido" value={formatUSD(a.check.amount_micro_usd)} sub={`Console em ${formatDateTime(a.check.at)}`} />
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
        <div className="bo__kpi-tiles">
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
    </div>
  )
}

function EntriesCard({ topups }) {
  return (
    <div className="bo__card bo__panel">
      <div className="bo__panel-head">
        <h2 className="bo__panel-title">Aportes e conferências</h2>
        <span className="bo__muted">{topups.length} lançamento(s)</span>
      </div>
      {topups.length === 0 ? (
        <p className="bo__empty bo__empty--inline">Nenhum aporte ou conferência registrado.</p>
      ) : (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-label="Aportes e conferências na Anthropic">
            <thead>
              <tr>
                <th>Data</th>
                <th>Tipo</th>
                <th>Observação</th>
                <th className="num">Valor</th>
              </tr>
            </thead>
            <tbody>
              {[...topups].reverse().map((t) => (
                <tr key={t.id}>
                  <td data-primary>{formatDateTime(t.at)}</td>
                  <td data-label="Tipo">
                    {t.kind === 'conferencia' ? (
                      <span className="bo__flag bo__flag--info">Conferência do saldo</span>
                    ) : (
                      <span className="bo__flag bo__flag--ok">Aporte</span>
                    )}
                  </td>
                  <td data-label="Observação">{t.note || <span className="bo__muted">—</span>}</td>
                  <td data-label="Valor" className="num">
                    {formatUSD(t.amount_micro_usd)}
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

const BALANCE_FORMS = {
  check: {
    title: 'Conferir saldo com o Console',
    intro:
      'Copie o saldo que aparece agora no Console da Anthropic (Billing). O disponível passa a partir dele, menos o gasto de cada chamada feita depois deste momento.',
    label: 'Saldo no Console agora (US$)',
    button: 'Conferir saldo',
    busy: 'Conferindo…',
    min: 0,
    invalid: 'Informe o saldo em dólar, de 0 a 100.000 (ex.: 10,09).',
    done: 'Saldo conferido.',
    send: (usd, note) => addBalanceCheck({ balance_usd: usd, note }),
  },
  topup: {
    title: 'Registrar aporte na Anthropic',
    intro: 'Registre cada compra de crédito feita no Console. O Didax não tem como verificar o valor: confira antes de salvar.',
    label: 'Valor do aporte (US$)',
    button: 'Registrar aporte',
    busy: 'Registrando…',
    min: 1,
    invalid: 'Informe o valor em dólar, de 1 a 100.000 (ex.: 50 ou 50,00).',
    done: 'Aporte registrado.',
    send: (usd, note) => addTopup({ amount_usd: usd, note }),
  },
}

function BalanceModal({ kind, onClose, onSaved }) {
  const f = BALANCE_FORMS[kind]
  const uid = useId()
  const [amount, setAmount] = useState('')
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const submit = async (e) => {
    e.preventDefault()
    const usd = parseUSD(amount)
    if (!(usd >= f.min && usd <= 100000)) {
      setError(f.invalid)
      return
    }
    setBusy(true)
    try {
      await f.send(usd, note.trim())
      onSaved(f.done)
    } catch (err) {
      setError(err.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      title={f.title}
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose} disabled={busy}>
            Cancelar
          </button>
          <button type="submit" form={`${uid}-form`} className="btn btn--primary" disabled={busy}>
            {busy ? f.busy : f.button}
          </button>
        </>
      }
    >
      <form id={`${uid}-form`} className="bo__modal-form" onSubmit={submit} noValidate>
        <p className="bo__muted">{f.intro}</p>
        <div className="field">
          <label className="field__label" htmlFor={`${uid}-usd`}>
            {f.label}
          </label>
          <input
            id={`${uid}-usd`}
            className="input"
            inputMode="decimal"
            autoFocus
            value={amount}
            onChange={(e) => setAmount(e.target.value)}
            placeholder="0,00"
            aria-invalid={Boolean(error)}
            aria-describedby={error ? `${uid}-err` : undefined}
          />
        </div>
        <div className="field">
          <label className="field__label" htmlFor={`${uid}-note`}>
            Observação (opcional)
          </label>
          <input id={`${uid}-note`} className="input" maxLength={300} value={note} onChange={(e) => setNote(e.target.value)} />
        </div>
        {error && (
          <p className="bo__alert" role="alert" id={`${uid}-err`}>
            {error}
          </p>
        )}
      </form>
    </Modal>
  )
}

function Kpi({ label, value, sub }) {
  return (
    <div className="bo__kpi bo__kpi--tile">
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
        <span className={`bo__pill ${above80.length ? 'bo__pill--pending' : 'bo__pill--neutral'}`}>
          {above80.length ? `${above80.length} escola(s) acima de 80%` : 'Nenhuma escola acima de 80%'}
        </span>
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
                    <span className={`bo__pill ${s.balance.mode === 'ativo' ? 'bo__pill--active' : 'bo__pill--pending'}`}>
                      {CREDITS_MODE_SHORT[s.balance.mode] ?? s.balance.mode}
                    </span>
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
            <option value={3}>Últimos 3 meses</option>
            <option value={6}>Últimos 6 meses</option>
            <option value={12}>Últimos 12 meses</option>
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
                    <td data-label="Leitura">
                      {flag ? <span className={`bo__flag bo__flag--${flag.tone}`}>{flag.label}</span> : <span className="bo__flag bo__flag--info">Dentro da faixa</span>}
                    </td>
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
