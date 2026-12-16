import { useCallback, useEffect, useId, useState } from 'react'

import { IconHistory, IconPlus } from '../components/icons/Icons.jsx'
import { Modal } from '../components/ui.jsx'
import { QualityTab } from './AIQualityPage.jsx'
import AISpendTab from './AISpendTab.jsx'
import { addBalanceCheck, addTopup, getConsumption, getCredits } from './api.js'
import CalibrationTab from './CalibrationTab.jsx'
import FairUseTab from './FairUseTab.jsx'
import { formatCredits, formatDateTime, formatUSD, parseUSD, runwayDays } from './format.js'
import { PageHead, PageTabs, TabBody, useTabParam } from './Page.jsx'

const TABS = [
  // Gastos em reais: funcionalidade, escola, pessoa, modelo, falhas.
  { id: 'consumo', label: 'Gastos' },
  // Uso justo (SPEC-022 UJ-02): custo real por pessoa e alerta de limite.
  { id: 'uso-justo', label: 'Uso justo' },
  { id: 'qualidade', label: 'Qualidade' },
  { id: 'calibracao', label: 'Calibração' },
  { id: 'aportes', label: 'Saldo na Anthropic' },
]

/**
 * IA no backoffice (SPEC-018, SPEC-022, F2-10): quanto cada escola gasta,
 * quem passou do uso justo, a qualidade do que a IA gera, os pesos de crédito
 * e o saldo pré-pago na Anthropic. Uma aba por pergunta; a aba fica na URL.
 */
export default function AIPage() {
  const [tab, setTab] = useTabParam(TABS)
  return (
    <section className="bo-page">
      <PageHead title="IA" sub="Quanto a IA custa em reais e onde, quem passou do uso justo, a qualidade do que ela gera e o saldo na Anthropic." />
      <PageTabs tabs={TABS} active={tab} onChange={setTab} idPrefix="ia" label="Seções de IA" />
      <TabBody idPrefix="ia" id={tab}>
        {tab === 'consumo' && <AISpendTab />}
        {tab === 'uso-justo' && <FairUseTab />}
        {tab === 'qualidade' && <QualityTab />}
        {tab === 'calibracao' && <CalibrationTab />}
        {tab === 'aportes' && <BalanceTab />}
      </TabBody>
    </section>
  )
}

/**
 * Saldo pré-pago na Anthropic: quanto sobra, até quando dura no ritmo atual e
 * se cobre o que as escolas ainda podem gastar no mês. Aporte e conferência
 * abrem em modal.
 */
function BalanceTab() {
  const [data, setData] = useState(null)
  const [spent7d, setSpent7d] = useState(null)
  const [error, setError] = useState('')
  const [form, setForm] = useState(null) // 'check' | 'topup' | null
  const [notice, setNotice] = useState('')
  const load = useCallback(() => {
    getCredits()
      .then(setData)
      .catch((err) => setError(err.message))
    getConsumption()
      .then((d) => setSpent7d(d.spent_7d_micro_usd))
      .catch(() => setSpent7d(null))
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
  const hasBalance = Boolean(a.check) || a.topups.length > 0
  const days = hasBalance && spent7d !== null ? runwayDays(a.available_micro_usd, spent7d) : null
  const runway = days === 0 ? 'Esgotado' : days === null ? 'Sem previsão' : `≈ ${days} dia${days === 1 ? '' : 's'}`

  return (
    <>
      <div className="bo-toolbar bo-toolbar--end">
        <button type="button" className="btn btn--ghost" onClick={() => setForm('check')}>
          <IconHistory aria-hidden="true" /> Conferir saldo
        </button>
        <button type="button" className="btn btn--primary" onClick={() => setForm('topup')}>
          <IconPlus aria-hidden="true" /> Registrar aporte
        </button>
      </div>
      {notice && (
        <p className="bo__ok" role="status">
          {notice}
        </p>
      )}
      {hasBalance && a.below_committed && (
        <p className="bo__alert" role="alert">
          O disponível ({formatUSD(a.available_micro_usd)}) não cobre o que as escolas ainda podem gastar este mês ({formatUSD(a.committed_unspent_micro_usd)}:
          franquias restantes e pacotes válidos). Compre crédito antes que a IA pare para todas.
        </p>
      )}
      {!hasBalance && (
        <p className="bo__warn" role="status">
          O saldo nunca foi conferido. Copie o saldo do Console da Anthropic (Billing) em “Conferir saldo” para o Didax mostrar quanto sobra, até quando dura
          e avisar quando estiver acabando. Hoje as escolas ainda podem gastar {formatUSD(a.committed_unspent_micro_usd)} neste mês.
        </p>
      )}
      {hasBalance && (
        <ul className="bo-stats bo-stats--3" aria-label="Saldo na Anthropic">
          <li>
            <div className="bo-stats__item">
              <span className="bo-stats__label">Disponível</span>
              <span className="bo-stats__value">{formatUSD(a.available_micro_usd)}</span>
              <span className="bo-stats__sub">{a.check ? `conferido em ${formatDateTime(a.check.at)}` : 'comprado − gasto, sem conferência'}</span>
            </div>
          </li>
          <li>
            <div className="bo-stats__item">
              <span className="bo-stats__label">Dura até acabar</span>
              <span className="bo-stats__value">{runway}</span>
              <span className="bo-stats__sub">{spent7d !== null ? `no ritmo dos últimos 7 dias (${formatUSD(spent7d)})` : 'no ritmo dos últimos 7 dias'}</span>
            </div>
          </li>
          <li>
            <div className="bo-stats__item">
              <span className="bo-stats__label">Comprometido no mês</span>
              <span className="bo-stats__value">{formatUSD(a.committed_unspent_micro_usd)}</span>
              <span className="bo-stats__sub">o que as escolas ainda podem gastar ({formatCredits(Math.round((a.committed_unspent_micro_usd ?? 0) / (a.micro_usd_per_credit || 1)))} créditos)</span>
            </div>
          </li>
        </ul>
      )}
      <EntriesCard topups={a.topups} />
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
    </>
  )
}

function EntriesCard({ topups }) {
  return (
    <section className="bo-section" aria-labelledby="balance-entries">
      <div className="bo-section__head">
        <h2 id="balance-entries" className="bo-section__title">
          Aportes e conferências
        </h2>
        <span className="bo-section__sub">{topups.length} lançamento(s)</span>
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
    </section>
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
