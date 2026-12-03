import { useCallback, useEffect, useId, useState } from 'react'

import { IconHistory, IconPlus, IconReports, IconSliders, IconSparkles, IconTransfer } from '../components/icons/Icons.jsx'
import { Modal } from '../components/ui.jsx'
import { addBalanceCheck, addTopup, getCredits } from './api.js'
import CalibrationTab from './CalibrationTab.jsx'
import ConsumptionTab from './ConsumptionTab.jsx'
import { PageBar, TabPanel, Tabs } from './Tabs.jsx'
import { formatDateTime, formatUSD, parseUSD, periodLabel } from './format.js'

const CREDIT_TABS = [
  { id: 'escolas', label: 'Consumo por Escola', Icon: IconReports },
  { id: 'saldo', label: 'Saldo Anthropic', Icon: IconSparkles },
  { id: 'lancamentos', label: 'Aportes e Conferências', Icon: IconTransfer },
  { id: 'calibracao', label: 'Calibração de Pesos', Icon: IconSliders },
]

/**
 * Créditos de IA no backoffice (SPEC-018 CR-09, CR-14, CR-15): consumo e custo
 * real por escola, saldo pré-pago da Anthropic contra o comprometido e
 * calibração dos pesos.
 * Aportes e conferências do saldo abrem em modal a partir do topo.
 */
export default function CreditsPage() {
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [tab, setTab] = useState('escolas')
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

      <PageBar
        actions={
          <>
            <button type="button" className="btn btn--primary" onClick={() => setForm('topup')}>
              <IconPlus /> Registrar aporte
            </button>
            <button type="button" className="btn btn--ghost" onClick={() => setForm('check')}>
              <IconHistory /> Conferir saldo
            </button>
          </>
        }
      >
        <Tabs
          tabs={CREDIT_TABS.map((t) => (t.id === 'lancamentos' ? { ...t, count: a.topups.length } : t))}
          active={tab}
          onChange={setTab}
          idPrefix="credits"
          label="Seções de créditos de IA"
        />
      </PageBar>

      {notice && (
        <p className="bo__ok" role="status">
          {notice}
        </p>
      )}

      {tab === 'escolas' && (
        <TabPanel idPrefix="credits" id="escolas">
          <ConsumptionTab anthropic={a} />
        </TabPanel>
      )}
      {tab === 'saldo' && (
        <TabPanel idPrefix="credits" id="saldo">
          <BalanceCard anthropic={a} onCheck={() => setForm('check')} />
        </TabPanel>
      )}
      {tab === 'lancamentos' && (
        <TabPanel idPrefix="credits" id="lancamentos">
          <EntriesCard topups={a.topups} />
        </TabPanel>
      )}
      {tab === 'calibracao' && (
        <TabPanel idPrefix="credits" id="calibracao">
          <CalibrationTab />
        </TabPanel>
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
