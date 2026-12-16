import { useEffect, useId, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import { IconDownload } from '../components/icons/Icons.jsx'
import {
  failureRows,
  formatTokens,
  perUseLabel,
  periodOption,
  personLabel,
  rateLabel,
  roleLabel,
  sharePct,
  spendBRL,
  spendCsv,
  spendCsvName,
  spendHeadline,
} from './aispend.js'
import { getAISpend, listSchools } from './api.js'
import DailySpendChart from './DailySpendChart.jsx'
import { aiFeatureLabel, formatCount, formatUSD, periodLabel } from './format.js'
import { formatBRL } from './proposals.js'
import './aispend.css'

/**
 * Gastos de IA em reais: tudo o que foi consumido no modelo no mês, aberto por
 * funcionalidade, escola (ou pessoa, com a escola escolhida), modelo e tokens,
 * e o que se perdeu em falhas e estornos. O mês e a escola ficam na URL.
 */
export default function AISpendTab() {
  const uid = useId()
  const [search, setSearch] = useSearchParams()
  const period = search.get('mes') ?? ''
  const schoolId = search.get('escola') ?? ''
  const [data, setData] = useState(null)
  const [schools, setSchools] = useState([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  const setParam = (key, value) =>
    setSearch(
      (s) => {
        const next = new URLSearchParams(s)
        if (value) next.set(key, value)
        else next.delete(key)
        return next
      },
      { replace: true },
    )

  useEffect(() => {
    listSchools()
      .then((list) => setSchools([...list].sort((a, b) => a.name.localeCompare(b.name, 'pt-BR'))))
      .catch(() => setSchools([]))
  }, [])

  useEffect(() => {
    let alive = true
    setLoading(true)
    getAISpend(period, schoolId)
      .then((d) => {
        if (!alive) return
        setData(d)
        setError('')
      })
      .catch((err) => alive && setError(err.message))
      .finally(() => alive && setLoading(false))
    return () => {
      alive = false
    }
  }, [period, schoolId])

  if (error && !data)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (!data) return <p className="bo__muted">Carregando…</p>

  const exportCsv = () => {
    const blob = new Blob([spendCsv(data)], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = spendCsvName(data)
    a.click()
    URL.revokeObjectURL(url)
  }

  const h = spendHeadline(data)
  const month = periodLabel(data.period)
  const scope = data.school_id ? data.school_name : 'todas as escolas'
  const empty = data.total.calls === 0 && data.total.refunds === 0

  return (
    <div className="bo-spend" aria-busy={loading}>
      <div className="bo-toolbar bo-spend__toolbar">
        <div className="field bo-spend__filter">
          <label className="field__label" htmlFor={`${uid}-period`}>
            Mês
          </label>
          <select
            id={`${uid}-period`}
            className="select"
            value={data.period}
            onChange={(e) => setParam('mes', e.target.value === data.periods[0] ? '' : e.target.value)}
          >
            {data.periods.map((p) => (
              <option key={p} value={p}>
                {periodOption(p, p === data.periods[0])}
              </option>
            ))}
          </select>
        </div>
        <div className="field bo-spend__filter bo-spend__filter--wide">
          <label className="field__label" htmlFor={`${uid}-school`}>
            Escola
          </label>
          <select id={`${uid}-school`} className="select" value={schoolId} onChange={(e) => setParam('escola', e.target.value)}>
            <option value="">Todas as escolas</option>
            {schools.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        </div>
        <button type="button" className="btn btn--ghost bo-spend__export" onClick={exportCsv} disabled={empty}>
          <IconDownload aria-hidden="true" /> Exportar CSV
        </button>
      </div>

      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}

      <ul className="bo-stats" aria-label={`Resumo de ${month}, ${scope}`}>
        <Stat label={`Gasto em ${month}`} value={h.cost} sub={h.costSub} />
        {h.projection ? (
          <Stat label="Projeção do mês" value={h.projection} sub={h.projectionSub} />
        ) : (
          <Stat label="Custo por uso" value={h.perUse} sub={h.perUseSub} />
        )}
        <Stat label="Perdido em falhas" value={h.failures} sub={h.failuresSub} tone={data.total.error_cost_cents > 0 ? 'bad' : ''} />
        <Stat
          label="Peso no valor dos contratos"
          value={h.contractShare === null ? '—' : `${h.contractShare}%`}
          sub={data.revenue_cents > 0 ? `de ${formatBRL(data.revenue_cents)} por mês` : 'sem contrato no recorte'}
        />
      </ul>
      {data.total.unpriced > 0 && (
        <p className="bo__warn" role="status">
          {formatCount(data.total.unpriced)} {data.total.unpriced === 1 ? 'chamada usou' : 'chamadas usaram'} modelo fora da tabela de preços e{' '}
          {data.total.unpriced === 1 ? 'ficou' : 'ficaram'} fora da soma. Atualize a tabela em usage/pricing.go.
        </p>
      )}

      {empty ? (
        <div className="bo-empty">
          <p className="bo-empty__title">Nenhum uso de IA em {month}</p>
          <p className="bo-empty__desc">
            {data.school_id ? `${data.school_name} não chamou o modelo neste mês.` : 'Nenhuma escola chamou o modelo neste mês.'}
          </p>
        </div>
      ) : (
        <>
          <DailySpendChart data={data} />
          <Features data={data} />
          {data.school_id ? <People data={data} /> : <Schools data={data} onPick={(id) => setParam('escola', id)} />}
          <Models data={data} />
          <Failures data={data} />
        </>
      )}

      <p className="bo-spend__note">
        Custo pelo preço de lista da Anthropic em cada chamada real ao modelo, convertido pelo câmbio do contrato de cada escola (sem contrato,{' '}
        {rateLabel(data.brl_per_usd_cents)} da tabela de preços). Chamada que falhou também é paga à Anthropic; o uso volta para a escola e o custo fica com a
        Didax.
      </p>
    </div>
  )
}

function Stat({ label, value, sub, tone }) {
  return (
    <li>
      <div className="bo-stats__item">
        <span className="bo-stats__label">{label}</span>
        <span className={`bo-stats__value${tone === 'bad' ? ' bo-stats__value--bad' : ''}`}>{value}</span>
        <span className="bo-stats__sub">{sub}</span>
      </div>
    </li>
  )
}

/** Cabeçalho de seção com título e linha de apoio. */
function Section({ id, title, sub, children }) {
  return (
    <section className="bo-section" aria-labelledby={id}>
      <div className="bo-section__head">
        <h2 id={id} className="bo-section__title">
          {title}
        </h2>
        {sub && <span className="bo-section__sub">{sub}</span>}
      </div>
      {children}
    </section>
  )
}

/** Barra de participação no total, com o número ao lado. */
function Share({ part, total }) {
  const pct = sharePct(part, total) ?? 0
  return (
    <span className="bo-spend__share">
      <span className="bo__meter bo-spend__bar" aria-hidden="true">
        <span className="bo__meter-fill" style={{ width: `${Math.min(pct, 100)}%` }} />
      </span>
      <span className="bo-spend__pct">{pct}%</span>
    </span>
  )
}

function Cost({ line }) {
  return (
    <div>
      {spendBRL(line.cost_cents, line.cost_micro_usd)}
      <span className="bo__cell-sub">{formatUSD(line.cost_micro_usd)}</span>
    </div>
  )
}

function Features({ data }) {
  const id = useId()
  return (
    <Section id={id} title="Por funcionalidade" sub="O que a IA fez, do maior custo para o menor">
      <div className="bo__tablewrap">
        <table className="bo__table bo__table--cards" aria-labelledby={id}>
          <thead>
            <tr>
              <th>Funcionalidade</th>
              <th className="num">Usos</th>
              <th className="num">Tokens (entrada · saída)</th>
              <th className="num">Custo</th>
              <th>Parte do gasto</th>
              <th className="num">Custo por uso</th>
            </tr>
          </thead>
          <tbody>
            {data.features
              .filter((f) => f.calls > 0)
              .map((f) => (
                <tr key={f.feature}>
                  <td data-primary>
                    <span className="bo__strong">{aiFeatureLabel(f.feature)}</span>
                  </td>
                  <td className="num" data-label="Usos">
                    <div>
                      {formatCount(f.calls)}
                      {f.errors > 0 && <span className="bo__cell-sub bo__cell-sub--warn">{formatCount(f.errors)} com falha</span>}
                    </div>
                  </td>
                  <td className="num" data-label="Tokens (entrada · saída)">
                    {formatTokens(f.input_tokens + f.cache_read_tokens + f.cache_write_tokens)} · {formatTokens(f.output_tokens)}
                  </td>
                  <td className="num" data-label="Custo">
                    <Cost line={f} />
                  </td>
                  <td data-label="Parte do gasto">
                    <Share part={f.cost_micro_usd} total={data.total.cost_micro_usd} />
                  </td>
                  <td className="num" data-label="Custo por uso">
                    {perUseLabel(f.cost_cents, f.calls)}
                  </td>
                </tr>
              ))}
          </tbody>
        </table>
      </div>
    </Section>
  )
}

function Schools({ data, onPick }) {
  const id = useId()
  const used = data.schools.filter((s) => s.calls > 0 || s.refunds > 0)
  const idle = data.schools.length - used.length
  return (
    <Section id={id} title="Por escola" sub={`${used.length} com uso${idle ? ` · ${idle} sem uso no mês` : ''}. Escolha uma escola para ver por pessoa.`}>
      <div className="bo__tablewrap">
        <table className="bo__table bo__table--cards" aria-labelledby={id}>
          <thead>
            <tr>
              <th>Escola</th>
              <th className="num">Usos</th>
              <th className="num">Custo</th>
              <th>Parte do gasto</th>
              <th className="num">Contrato por mês</th>
              <th className="num">IA no contrato</th>
              <th>Maior custo</th>
            </tr>
          </thead>
          <tbody>
            {used.map((s) => {
              const pct = s.revenue_cents > 0 ? sharePct(s.cost_cents, s.revenue_cents) : null
              return (
                <tr key={s.school_id}>
                  <td data-primary>
                    <button type="button" className="bo__linkbtn bo-spend__pick" onClick={() => onPick(s.school_id)}>
                      {s.school_name}
                    </button>
                  </td>
                  <td className="num" data-label="Usos">
                    {formatCount(s.calls)}
                  </td>
                  <td className="num" data-label="Custo">
                    <Cost line={s} />
                  </td>
                  <td data-label="Parte do gasto">
                    <Share part={s.cost_micro_usd} total={data.total.cost_micro_usd} />
                  </td>
                  <td className="num" data-label="Contrato por mês">
                    {s.revenue_cents > 0 ? formatBRL(s.revenue_cents) : <span className="bo__muted">sem contrato</span>}
                  </td>
                  <td className="num" data-label="IA no contrato">
                    {pct === null ? <span className="bo__muted">—</span> : `${pct}%`}
                  </td>
                  <td data-label="Maior custo">{s.top_feature ? aiFeatureLabel(s.top_feature) : <span className="bo__muted">—</span>}</td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>
    </Section>
  )
}

function People({ data }) {
  const id = useId()
  const month = data.period
  return (
    <Section id={id} title="Por pessoa" sub={`${data.school_name}: quem usou a IA, do maior custo para o menor`}>
      {data.people.length === 0 ? (
        <p className="bo__muted">Ninguém desta escola usou a IA no mês.</p>
      ) : (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-labelledby={id}>
            <thead>
              <tr>
                <th>Pessoa</th>
                <th className="num">Usos</th>
                <th className="num">Custo</th>
                <th>Parte do gasto</th>
                <th>Maior custo</th>
                <th>
                  <span className="bo__sr-only">Extrato</span>
                </th>
              </tr>
            </thead>
            <tbody>
              {data.people.map((p) => (
                <tr key={p.user_id || 'sistema'}>
                  <td data-primary>
                    <span className="bo__strong">{personLabel(p)}</span>
                    {p.role && <span className="bo__cell-sub">{roleLabel(p.role)}</span>}
                  </td>
                  <td className="num" data-label="Usos">
                    <div>
                      {formatCount(p.calls)}
                      {p.errors > 0 && <span className="bo__cell-sub bo__cell-sub--warn">{formatCount(p.errors)} com falha</span>}
                    </div>
                  </td>
                  <td className="num" data-label="Custo">
                    <Cost line={p} />
                  </td>
                  <td data-label="Parte do gasto">
                    <Share part={p.cost_micro_usd} total={data.total.cost_micro_usd} />
                  </td>
                  <td data-label="Maior custo">{p.top_feature ? aiFeatureLabel(p.top_feature) : <span className="bo__muted">—</span>}</td>
                  <td>
                    {p.user_id && (
                      <Link
                        to={`/escolas/${encodeURIComponent(data.school_id)}/extrato?mes=${month}&pessoa=${encodeURIComponent(p.user_id)}`}
                        className="bo-spend__link"
                      >
                        Ver extrato
                      </Link>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Section>
  )
}

function Models({ data }) {
  const id = useId()
  return (
    <Section id={id} title="Por modelo e tokens" sub="Tokens como a Anthropic cobra. Cache lido sai mais barato que a entrada comum.">
      <div className="bo__tablewrap">
        <table className="bo__table bo__table--cards" aria-labelledby={id}>
          <thead>
            <tr>
              <th>Modelo</th>
              <th className="num">Chamadas</th>
              <th className="num">Entrada</th>
              <th className="num">Cache lido</th>
              <th className="num">Cache gravado</th>
              <th className="num">Saída</th>
              <th className="num">Custo</th>
              <th className="num">Cache poupou</th>
            </tr>
          </thead>
          <tbody>
            {data.models.map((m) => (
              <tr key={m.model || 'sem-modelo'}>
                <td data-primary>
                  <span className="bo__strong bo-spend__model">{m.model || 'sem modelo'}</span>
                  {m.unpriced > 0 && <span className="bo__cell-sub bo__cell-sub--warn">fora da tabela de preços</span>}
                </td>
                <td className="num" data-label="Chamadas">
                  {formatCount(m.calls)}
                </td>
                <td className="num" data-label="Entrada">
                  {formatTokens(m.input_tokens)}
                </td>
                <td className="num" data-label="Cache lido">
                  {formatTokens(m.cache_read_tokens)}
                </td>
                <td className="num" data-label="Cache gravado">
                  {formatTokens(m.cache_write_tokens)}
                </td>
                <td className="num" data-label="Saída">
                  {formatTokens(m.output_tokens)}
                </td>
                <td className="num" data-label="Custo">
                  <Cost line={m} />
                </td>
                <td className="num" data-label="Cache poupou">
                  {m.cache_saving_micro_usd === 0 ? <span className="bo__muted">—</span> : spendBRL(m.cache_saving_cents, m.cache_saving_micro_usd)}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Section>
  )
}

function Failures({ data }) {
  const id = useId()
  const rows = failureRows(data.features)
  return (
    <Section id={id} title="Falhas e estornos" sub="Chamada que falhou é paga à Anthropic; o uso volta para a escola">
      {rows.length === 0 ? (
        <p className="bo__muted">Nenhuma falha nem uso devolvido no mês.</p>
      ) : (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-labelledby={id}>
            <thead>
              <tr>
                <th>Funcionalidade</th>
                <th className="num">Falhas</th>
                <th className="num">Taxa de falha</th>
                <th className="num">Custo das falhas</th>
                <th className="num">Usos devolvidos</th>
                <th className="num">Créditos devolvidos</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((f) => (
                <tr key={f.feature}>
                  <td data-primary>
                    <span className="bo__strong">{aiFeatureLabel(f.feature)}</span>
                  </td>
                  <td className="num" data-label="Falhas">
                    {formatCount(f.errors)}
                  </td>
                  <td className="num" data-label="Taxa de falha">
                    {f.calls ? `${sharePct(f.errors, f.calls)}%` : '—'}
                  </td>
                  <td className="num" data-label="Custo das falhas">
                    {spendBRL(f.error_cost_cents, f.error_cost_micro_usd)}
                  </td>
                  <td className="num" data-label="Usos devolvidos">
                    {formatCount(f.refunds)}
                  </td>
                  <td className="num" data-label="Créditos devolvidos">
                    {formatCount(f.refunded_credits)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Section>
  )
}
