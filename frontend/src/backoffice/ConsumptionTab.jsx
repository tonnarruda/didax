import { useEffect, useId, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'

import { IconDownload, IconSearch } from '../components/icons/Icons.jsx'
import { getConsumption } from './api.js'
import { CreditsMeter } from './SchoolCreditsTab.jsx'
import {
  CALIBRATION_FLAG,
  CREDITS_MODE_SHORT,
  aiFeatureLabel,
  consumptionCsv,
  costPerCredit,
  filterConsumption,
  formatCount,
  formatCredits,
  formatUSD,
  formatUSDPerCredit,
  periodLabel,
  vsReference,
} from './format.js'

/**
 * Consumo por escola: créditos cobrados no mês contra o custo real na
 * Anthropic, para acompanhar contrato, piloto e cortesia escola a escola. Do
 * maior gasto para o menor; o detalhe de cada escola fica na aba IA dela.
 */
export default function ConsumptionTab() {
  const uid = useId()
  const [period, setPeriod] = useState('')
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [text, setText] = useState('')
  const [mode, setMode] = useState('')

  useEffect(() => {
    let alive = true
    getConsumption(period)
      .then((d) => {
        if (!alive) return
        setData(d)
        setError('')
      })
      .catch((err) => alive && setError(err.message))
    return () => {
      alive = false
    }
  }, [period])

  const rows = useMemo(() => filterConsumption(data?.schools, { text, mode }), [data, text, mode])

  if (error && !data)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (!data) return <p className="bo__muted">Carregando…</p>

  const exportCsv = () => {
    const blob = new Blob([consumptionCsv(data.period, rows, { reference: data.reference_micro_usd_per_credit, current: data.current })], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `consumo-ia-${data.period}.csv`
    a.click()
    URL.revokeObjectURL(url)
  }

  const nearLimit = data.current ? data.schools.filter((s) => s.allowance > 0 && s.percent >= 80) : []

  const perCredit = costPerCredit(data.cost_micro_usd, data.credits)
  const ref = data.reference_micro_usd_per_credit
  const month = periodLabel(data.period)
  const sorted = [...rows].sort((x, y) => (y.cost_micro_usd ?? 0) - (x.cost_micro_usd ?? 0))

  return (
    <>
      <ul className="bo-stats bo-stats--3" aria-label={`Resumo de ${month}`}>
        <li>
          <div className="bo-stats__item">
            <span className="bo-stats__label">Gasto em {month}</span>
            <span className="bo-stats__value">{formatUSD(data.cost_micro_usd)}</span>
            <span className="bo-stats__sub">
              {formatCount(data.calls)} chamada(s) ao modelo{data.unpriced > 0 ? ` · ${data.unpriced} sem preço, fora da soma` : ''}
            </span>
          </div>
        </li>
        <li>
          <div className="bo-stats__item">
            <span className="bo-stats__label">Créditos cobrados</span>
            <span className="bo-stats__value">{formatCredits(data.credits)}</span>
            <span className="bo-stats__sub">
              {perCredit === null ? 'nenhum crédito cobrado' : `${formatUSDPerCredit(perCredit)} por crédito (${vsReference(perCredit, ref)} da referência)`}
            </span>
          </div>
        </li>
        <li>
          <div className="bo-stats__item">
            <span className="bo-stats__label">Perto do fim da franquia</span>
            <span className="bo-stats__value">{formatCount(nearLimit.length)}</span>
            <span className="bo-stats__sub">{nearLimit.length ? nearLimit.map((s) => s.school_name).join(', ') : 'nenhuma escola acima de 80%'}</span>
          </div>
        </li>
      </ul>

      <section className="bo-section" aria-labelledby={`${uid}-title`}>
        <div className="bo-section__head">
          <h2 id={`${uid}-title`} className="bo-section__title">
            Por escola
          </h2>
          <span className="bo-section__sub">
            {rows.length === data.schools.length ? `${data.schools.length} escola(s)` : `${rows.length} de ${data.schools.length} escola(s)`}, do maior gasto para o menor
          </span>
        </div>
        <div className="bo-toolbar" role="search">
          <div className="bo-search">
            <IconSearch className="bo-search__icon" aria-hidden="true" />
            <input className="input bo-search__input" type="search" placeholder="Buscar escola" aria-label="Buscar escola" value={text} onChange={(e) => setText(e.target.value)} />
          </div>
          <label className="sr-only" htmlFor={`${uid}-period`}>
            Mês
          </label>
          <select id={`${uid}-period`} className="select" value={data.period} onChange={(e) => setPeriod(e.target.value)}>
            {data.periods.map((p) => (
              <option key={p} value={p}>
                {periodLabel(p)}
                {p === data.periods[0] ? ' (atual)' : ''}
              </option>
            ))}
          </select>
          <label className="sr-only" htmlFor={`${uid}-mode`}>
            Modo
          </label>
          <select id={`${uid}-mode`} className="select" value={mode} onChange={(e) => setMode(e.target.value)}>
            <option value="">Todos os modos</option>
            <option value="ativo">Ativo (bloqueia)</option>
            <option value="sombra">Sombra (só registra)</option>
          </select>
          <button type="button" className="btn btn--ghost" onClick={exportCsv} disabled={rows.length === 0}>
            <IconDownload aria-hidden="true" /> Exportar CSV
          </button>
        </div>
        {error && (
          <p className="bo__alert" role="alert">
            {error}
          </p>
        )}
        {!data.current && <p className="bo-section__sub">Mês fechado: franquia e uso gravados em {month}. O modo é o de hoje.</p>}
        {rows.length === 0 ? (
          <p className="bo__empty bo__empty--inline">{data.schools.length ? 'Nenhuma escola com esse filtro.' : 'Nenhuma escola cadastrada.'}</p>
        ) : (
          <ConsumptionTable rows={sorted} />
        )}
      </section>
    </>
  )
}

// creditSources diz de onde saíram os créditos quando não foi só da franquia.
function creditSources(s) {
  const packages = Number(s.from_packages ?? 0)
  const overage = Number(s.overage ?? 0)
  if (packages <= 0 && overage <= 0) return ''
  const franchise = Math.max(Number(s.credits ?? 0) - packages - overage, 0)
  return [franchise > 0 && `${formatCredits(franchise)} da franquia`, packages > 0 && `${formatCredits(packages)} de pacote`, overage > 0 && `${formatCredits(overage)} excedente`]
    .filter(Boolean)
    .join(' · ')
}

function ConsumptionTable({ rows }) {
  return (
    <div className="bo__tablewrap">
      <table className="bo__table bo__table--cards" aria-label="Consumo por escola">
        <thead>
          <tr>
            <th>Escola</th>
            <th>Modo</th>
            <th>Uso da franquia</th>
            <th className="num">Créditos cobrados</th>
            <th className="num">Gasto real</th>
            <th>Maior custo</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((s) => {
            const flag = CALIBRATION_FLAG[s.flag]
            const extras = [
              s.extra_credits > 0 && `${formatCredits(s.extra_remaining ?? s.extra_credits)} de pacote`,
              s.overage > 0 && `${formatCredits(s.overage)} excedente`,
            ].filter(Boolean)
            return (
              <tr key={s.school_id}>
                <td data-primary>
                  <Link className="bo__strong bo__rowlink" to={`/backoffice/escolas/${encodeURIComponent(s.school_id)}/creditos`}>
                    {s.school_name}
                  </Link>
                </td>
                <td data-label="Modo">
                  <span className={`bo__pill ${s.mode === 'ativo' ? 'bo__pill--active' : 'bo__pill--pending'}`}>{CREDITS_MODE_SHORT[s.mode] ?? s.mode}</span>
                </td>
                <td data-label="Uso da franquia" className="bo__cell-meter">
                  <CreditsMeter used={s.used} allowance={s.allowance} label={`Uso da franquia de ${s.school_name}`} />
                  <span className="bo__muted">
                    {s.allowance ? `${formatCredits(s.used)} de ${formatCredits(s.allowance)} (${s.percent}%)` : `${formatCredits(s.used)} · sem franquia`}
                    {extras.length > 0 && ` · ${extras.join(' · ')}`}
                  </span>
                </td>
                <td data-label="Créditos cobrados" className="num">
                  {s.credits > 0 ? (
                    <div>
                      {formatCredits(s.credits)}
                      {creditSources(s) && <span className="bo__cell-sub">{creditSources(s)}</span>}
                      {s.cost_micro_usd > 0 && <span className="bo__cell-sub">{formatUSDPerCredit(s.micro_usd_per_credit)} por crédito</span>}
                    </div>
                  ) : (
                    <span className="bo__muted">—</span>
                  )}
                </td>
                <td data-label="Gasto real" className="num">
                  <div>
                    {s.cost_micro_usd > 0 ? formatUSD(s.cost_micro_usd) : <span className="bo__muted">—</span>}
                    {s.unpriced > 0 && <span className="bo__cell-sub bo__cell-sub--warn">{s.unpriced} sem preço</span>}
                    {flag && (
                      <span className="bo__cell-sub">
                        <span className={`bo__flag bo__flag--${flag.tone}`}>{flag.label}</span>
                      </span>
                    )}
                  </div>
                </td>
                <td data-label="Maior custo">
                  {s.top_feature ? (
                    <>
                      {aiFeatureLabel(s.top_feature)} <span className="bo__muted">({formatUSD(s.top_cost_micro_usd)})</span>
                    </>
                  ) : (
                    <span className="bo__muted">—</span>
                  )}
                </td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}
