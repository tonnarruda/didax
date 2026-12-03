import { useEffect, useId, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'

import { IconDownload } from '../components/icons/Icons.jsx'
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
  formatDateTime,
  formatUSD,
  formatUSDPerCredit,
  periodLabel,
  pieSlices,
  runwayDays,
  vsReference,
} from './format.js'

/** Quantas escolas aparecem com nome na barra de distribuição; o resto vira "Outras". */
const DISTRIBUTION_SLOTS = 4

/**
 * Consumo por escola: créditos cobrados no mês contra o custo real na
 * Anthropic, para acompanhar contrato, piloto e cortesia escola a escola.
 * O saldo da Anthropic vem da página (GET de créditos), não do endpoint de consumo.
 */
export default function ConsumptionTab({ anthropic }) {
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

  return (
    <>
      <OverviewCard data={data} anthropic={anthropic} />
      <DistributionCard data={data} />

      <div className="bo__card bo__panel">
        <div className="bo__panel-head">
          <h2 className="bo__panel-title">Consumo detalhado por escola</h2>
          <span className="bo__muted">
            {rows.length === data.schools.length ? `${data.schools.length} escola(s)` : `${rows.length} de ${data.schools.length} escola(s)`}
          </span>
        </div>
        <div className="bo__filters" role="search">
          <input
            className="input"
            type="search"
            placeholder="Buscar escola…"
            aria-label="Buscar escola"
            value={text}
            onChange={(e) => setText(e.target.value)}
          />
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
            <IconDownload /> Exportar
          </button>
        </div>
        {error && (
          <p className="bo__alert" role="alert">
            {error}
          </p>
        )}
        {!data.current && (
          <p className="bo__muted bo__consumption-note">
            Mês fechado: franquia e uso gravados em {periodLabel(data.period)}. O modo é o de hoje.
          </p>
        )}
        {rows.length === 0 ? (
          <p className="bo__empty bo__empty--inline">{data.schools.length ? 'Nenhuma escola com esse filtro.' : 'Nenhuma escola cadastrada.'}</p>
        ) : (
          <>
            {data.current && <CommittedNote schools={data.schools} reference={data.reference_micro_usd_per_credit} anthropic={anthropic} />}
            <ConsumptionTable rows={rows} reference={data.reference_micro_usd_per_credit} current={data.current} />
          </>
        )}
        {nearLimit.length > 0 && (
          <p className="bo__warn" role="status">
            {nearLimit.length === 1 ? 'Perto do fim da franquia: ' : `${nearLimit.length} escolas perto do fim da franquia: `}
            {nearLimit.map((s, i) => (
              <span key={s.school_id}>
                {i > 0 && ', '}
                <strong>{s.school_name}</strong> ({s.percent}%{s.mode === 'ativo' && s.percent >= 100 ? ', bloqueada' : ''})
              </span>
            ))}
            .
          </p>
        )}
      </div>
    </>
  )
}

function OverviewCard({ data, anthropic: a }) {
  const hasBalance = Boolean(a.check) || a.topups.length > 0
  const days = runwayDays(a.available_micro_usd, data.spent_7d_micro_usd)
  const perCredit = costPerCredit(data.cost_micro_usd, data.credits)
  const ref = data.reference_micro_usd_per_credit
  const month = periodLabel(data.period)

  let runway = '—'
  let runwaySub = 'registre um aporte ou confira o saldo'
  if (hasBalance) {
    if (days === 0) {
      runway = 'Esgotado'
      runwaySub = 'disponível zerado: a IA para para todas as escolas'
    } else if (days === null) {
      runway = 'Sem previsão'
      runwaySub = 'sem gasto nos últimos 7 dias'
    } else {
      runway = `≈ ${days} dia${days === 1 ? '' : 's'}`
      runwaySub = `no ritmo dos últimos 7 dias (${formatUSD(data.spent_7d_micro_usd)})`
    }
  }

  return (
    <div className="bo__card bo__panel">
      <div className="bo__panel-head">
        <h2 className="bo__panel-title">Visão geral</h2>
        {hasBalance && (
          <span className="bo__panel-head-meta">
            <span className="bo__muted">comprometido não gasto {formatUSD(a.committed_unspent_micro_usd)}</span>
            <span className={`bo__pill ${a.below_committed ? 'bo__pill--suspended' : 'bo__pill--active'}`}>
              {a.below_committed ? 'Abaixo do comprometido' : 'Cobre o comprometido'}
            </span>
          </span>
        )}
      </div>
      {hasBalance && a.below_committed && (
        <p className="bo__alert" role="alert">
          O disponível na Anthropic ({formatUSD(a.available_micro_usd)}) não cobre o que as escolas ainda podem gastar este mês (
          {formatUSD(a.committed_unspent_micro_usd)}: franquias restantes + pacotes válidos). Compre crédito antes que a IA pare para todas.
        </p>
      )}
      <div className="bo__kpi-tiles">
        <Kpi
          label="Saldo disponível (Anthropic)"
          value={hasBalance ? formatUSD(a.available_micro_usd) : '—'}
          sub={a.check ? `conferido em ${formatDateTime(a.check.at)}` : hasBalance ? 'comprado − gasto, sem conferência' : 'nenhum saldo registrado'}
        />
        <Kpi
          label={`Gasto em ${month}`}
          value={formatUSD(data.cost_micro_usd)}
          sub={`${formatCount(data.calls)} chamada(s) ao modelo`}
          warn={data.unpriced > 0 ? `${data.unpriced} chamada(s) sem preço na tabela: custo não somado` : ''}
        />
        <Kpi
          label={`Créditos cobrados em ${month}`}
          value={formatCredits(data.credits)}
          sub={
            perCredit === null
              ? 'nenhum crédito cobrado'
              : `${formatUSDPerCredit(perCredit)} por crédito (${vsReference(perCredit, ref)} da referência ${formatUSD(ref)})`
          }
        />
        <Kpi label="Previsão de esgotamento" value={runway} sub={runwaySub} />
      </div>
    </div>
  )
}

function DistributionCard({ data }) {
  const slices = pieSlices(
    data.schools.map((s) => ({ id: s.school_id, name: s.school_name, value: s.cost_micro_usd })),
    DISTRIBUTION_SLOTS,
  )
  return (
    <div className="bo__card bo__panel">
      <div className="bo__panel-head">
        <h2 className="bo__panel-title">Distribuição do gasto em {periodLabel(data.period)}</h2>
        <span className="bo__muted">custo real na Anthropic, por escola</span>
      </div>
      {slices.length === 0 ? (
        <p className="bo__empty bo__empty--inline">Sem gasto de IA no mês.</p>
      ) : (
        <div className="bo__dist">
          <div className="bo__distbar" role="img" aria-label={slices.map((s) => `${s.name}: ${Math.round(s.share * 100)}%`).join('; ')}>
            {slices.map((s) => (
              <span key={s.id} className={`bo__distbar-seg bo__slice--${s.slot}`} style={{ flexBasis: `${s.share * 100}%` }} title={`${s.name}: ${formatUSD(s.value)}`} />
            ))}
          </div>
          <ul className="bo__dist-legend">
            {slices.map((s) => (
              <li key={s.id} className="bo__dist-item">
                <span className="bo__dist-name">
                  <span className={`bo__swatch bo__slice--${s.slot}`} aria-hidden="true" />
                  {s.name}
                </span>
                <span className="bo__dist-value">{formatUSD(s.value)}</span>
                <span className="bo__muted">{Math.round(s.share * 100)}%</span>
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  )
}

/**
 * Quanto do saldo da Anthropic as escolas ainda podem consumir no mês: o saldo
 * é um só (pré-pago do Didax), a parte de cada escola é o "Pode gastar".
 */
function CommittedNote({ schools, reference, anthropic: a }) {
  const credits = schools.reduce((sum, s) => sum + (s.available ?? 0), 0)
  const hasBalance = Boolean(a.check) || a.topups.length > 0
  return (
    <p className="bo__muted bo__consumption-note">
      As escolas ainda podem gastar {formatCredits(credits)} crédito(s) neste mês, {formatUSD(credits * reference)} a {formatUSD(reference)} por crédito
      {hasBalance ? `, contra ${formatUSD(a.available_micro_usd)} disponíveis na Anthropic.` : '.'} O saldo da Anthropic é um só: a coluna “Pode gastar” é a parte de cada escola.
    </p>
  )
}

function ConsumptionTable({ rows, reference, current }) {
  return (
    <div className="bo__tablewrap">
      <table className="bo__table bo__table--cards" aria-label="Consumo por escola">
        <thead>
          <tr>
            <th>Escola</th>
            <th>Modo</th>
            <th className="num">Créditos usados</th>
            <th className="num" title="Franquia mensal da escola a US$ 0,02 por crédito; não inclui pacotes">
              Franquia (US$)
            </th>
            {current && (
              <>
                <th className="num" title="Pacotes válidos da escola (concedidos; embaixo, o que resta)">
                  Extras (créditos)
                </th>
                <th className="num" title="Pacotes válidos a US$ 0,02 por crédito">
                  Extras (US$)
                </th>
              </>
            )}
            <th>Uso da franquia</th>
            {current && (
              <th className="num" title="Sobra da franquia + pacotes válidos, a US$ 0,02 por crédito">
                Pode gastar (US$)
              </th>
            )}
            <th className="num">Gasto (US$)</th>
            <th className="num" title={`Custo real de 1 crédito; referência ${formatUSD(reference)}`}>
              US$ por crédito
            </th>
            <th>Maior custo</th>
            <th aria-label="Ações" />
          </tr>
        </thead>
        <tbody>
          {rows.map((s) => {
            const flag = CALIBRATION_FLAG[s.flag]
            const extras = [
              s.from_packages > 0 && `+${formatCredits(s.from_packages)} de pacotes`,
              s.overage > 0 && `${formatCredits(s.overage)} excedente`,
            ].filter(Boolean)
            return (
              <tr key={s.school_id}>
                <td data-primary className="bo__strong">
                  {s.school_name}
                </td>
                <td data-label="Modo">
                  <span className={`bo__pill ${s.mode === 'ativo' ? 'bo__pill--active' : 'bo__pill--pending'}`}>{CREDITS_MODE_SHORT[s.mode] ?? s.mode}</span>
                </td>
                <td data-label="Créditos usados" className="num">
                  {formatCredits(s.used)} / {s.allowance ? formatCredits(s.allowance) : '—'}
                  {extras.length > 0 && <span className="bo__cell-sub">{extras.join(' · ')}</span>}
                </td>
                <td data-label="Franquia (US$)" className="num">
                  {s.allowance > 0 ? formatUSD(s.allowance * reference) : <span className="bo__muted">—</span>}
                </td>
                {current && (
                  <>
                    <td data-label="Extras (créditos)" className="num">
                      {s.extra_credits > 0 ? formatCredits(s.extra_credits) : <span className="bo__muted">—</span>}
                      {s.extra_credits > 0 && s.extra_remaining !== s.extra_credits && (
                        <span className="bo__cell-sub">{formatCredits(s.extra_remaining)} restante(s)</span>
                      )}
                    </td>
                    <td data-label="Extras (US$)" className="num">
                      {s.extra_credits > 0 ? formatUSD(s.extra_credits * reference) : <span className="bo__muted">—</span>}
                    </td>
                  </>
                )}
                <td data-label="Uso da franquia" className="bo__cell-meter">
                  <CreditsMeter used={s.used} allowance={s.allowance} label={`Uso da franquia de ${s.school_name}`} />
                  <span className="bo__muted">{s.allowance ? `${s.percent}%` : 'sem franquia'}</span>
                </td>
                {current && (
                  <td data-label="Pode gastar (US$)" className="num">
                    {s.available > 0 ? formatUSD(s.available * reference) : <span className="bo__muted">—</span>}
                    {s.available > 0 && <span className="bo__cell-sub">{formatCredits(s.available)} crédito(s)</span>}
                  </td>
                )}
                <td data-label="Gasto (US$)" className="num">
                  {s.cost_micro_usd > 0 ? formatUSD(s.cost_micro_usd) : <span className="bo__muted">—</span>}
                  {s.unpriced > 0 && <span className="bo__cell-sub bo__cell-sub--warn">{s.unpriced} sem preço</span>}
                </td>
                <td data-label="US$ por crédito" className="num">
                  {s.credits > 0 ? (
                    <span className="bo__nowrap">
                      {formatUSDPerCredit(s.micro_usd_per_credit)} <span className="bo__muted">({vsReference(s.micro_usd_per_credit, reference)})</span>
                    </span>
                  ) : (
                    <span className="bo__muted">—</span>
                  )}
                  {flag && (
                    <span className="bo__cell-sub">
                      <span className={`bo__flag bo__flag--${flag.tone}`}>{flag.label}</span>
                    </span>
                  )}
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
                <td className="bo__actions">
                  <Link className="btn btn--ghost" to={`/backoffice/escolas/${encodeURIComponent(s.school_id)}/creditos`}>
                    Ver detalhes
                  </Link>
                </td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}

function Kpi({ label, value, sub, warn }) {
  return (
    <div className="bo__kpi bo__kpi--tile">
      <span className="bo__kpi-label">{label}</span>
      <span className="bo__kpi-value">{value}</span>
      {sub && <span className="bo__kpi-sub">{sub}</span>}
      {warn && <span className="bo__kpi-sub bo__cell-sub--warn">{warn}</span>}
    </div>
  )
}
