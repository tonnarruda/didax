import { useCallback, useEffect, useState } from 'react'

import { IconHistory, IconSparkles } from '../components/icons/Icons.jsx'
import { getAIQuality } from './api.js'
import { aiQualityRows, formatDate, formatUSD, rateOf } from './format.js'

const PERIODS = [
  { days: 7, label: 'Últimos 7 dias' },
  { days: 30, label: 'Últimos 30 dias' },
  { days: 90, label: 'Últimos 90 dias' },
]

/**
 * Qualidade da IA (F2-10, PRD §11), aba de IA: o que acontece com o que a IA
 * gera, por funcionalidade e no total de todas as escolas, para o conteúdo
 * criado no período. Aprovar é publicar (o professor revisa antes, PRD §7.3).
 */
export function QualityTab() {
  const [days, setDays] = useState(30)
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const load = useCallback(() => {
    setLoading(true)
    setError('')
    getAIQuality(days)
      .then(setData)
      .catch((err) => {
        setData(null)
        setError(err.message)
      })
      .finally(() => setLoading(false))
  }, [days])
  useEffect(load, [load])

  return (
    <>
      <div className="bo-toolbar">
        <select className="select" aria-label="Período" value={days} onChange={(e) => setDays(Number(e.target.value))}>
          {PERIODS.map((p) => (
            <option key={p.days} value={p.days}>
              {p.label}
            </option>
          ))}
        </select>
        <button type="button" className="btn btn--ghost" onClick={load} disabled={loading}>
          <IconHistory aria-hidden="true" /> {loading ? 'Atualizando…' : 'Atualizar'}
        </button>
      </div>
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      {!data && !error && <p className="bo__muted">Carregando…</p>}
      {data && <QualityBody data={data} days={days} />}
    </>
  )
}

function Stat({ testid, label, value, sub }) {
  return (
    <li>
      <div className="bo-stats__item" data-testid={testid}>
        <span className="bo-stats__label">{label}</span>
        <span className="bo-stats__value">{value}</span>
        <span className="bo-stats__sub">{sub}</span>
      </div>
    </li>
  )
}

function QualityBody({ data, days }) {
  const t = data.total
  const all = aiQualityRows(data)
  const rows = all.filter((r) => !r.callsOnly)
  const callRows = all.filter((r) => r.callsOnly)
  if (!t.generated && !t.calls)
    return (
      <div className="bo-empty">
        <IconSparkles className="bo-empty__icon" aria-hidden="true" />
        <p className="bo-empty__title">Nada gerado pela IA nos últimos {days} dias</p>
        <p className="bo-empty__desc">Os números aparecem quando os professores usarem a IA: planos, avaliações, materiais, quizzes, correções ou o Tuco.</p>
      </div>
    )
  return (
    <>
      <ul className="bo-stats" aria-label="Qualidade da IA em todas as escolas">
        <Stat testid="kpi-approval" label="Aprovação" value={rateOf(t.approval, t.published, t.generated)} sub={`das ${t.generated} geradas, o professor publicou ou jogou`} />
        <Stat testid="kpi-edit" label="Editadas antes de publicar" value={rateOf(t.edit_rate, t.edited, t.tracked)} sub="das publicadas" />
        <Stat testid="kpi-use" label="Uso efetivo" value={rateOf(t.use_rate, t.used, t.use_base)} sub="avaliações e quizzes com resposta de aluno" />
        <Stat
          testid="kpi-failure"
          label="Falha nas chamadas"
          value={rateOf(t.failure_rate, t.errors, t.calls)}
          sub={t.avg_cost_micro_usd === null ? 'timeout, recusa ou saída inválida' : `${formatUSD(t.avg_cost_micro_usd)} por chamada`}
        />
      </ul>

      <section className="bo-section" aria-labelledby="quality-by-feature">
        <div className="bo-section__head">
          <h2 id="quality-by-feature" className="bo-section__title">
            Conteúdo gerado
          </h2>
          <span className="bo-section__sub">Conteúdo gerado desde {formatDate(data.since)}.</span>
        </div>
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards bo__table--cards-md" aria-label="Qualidade da IA por funcionalidade" data-testid="ai-quality-table">
            <thead>
              <tr>
                <th>Funcionalidade</th>
                <th className="num">Geradas</th>
                <th>Aprovação</th>
                <th>Editadas antes de publicar</th>
                <th>Uso efetivo</th>
                <th>Chamadas ao modelo</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((r) => (
                <tr key={r.feature}>
                  <td data-primary>{r.label}</td>
                  <td data-label="Geradas" className="num">{r.generated}</td>
                  <td data-label="Aprovação">
                    <span className="bo__cell-stack">
                      <span className="bo__nowrap">{r.approval}</span>
                      {r.states && <span className="bo__muted bo__cell-sub">{r.states}</span>}
                    </span>
                  </td>
                  <td data-label="Editadas antes de publicar">
                    <span className="bo__cell-stack">
                      <span className="bo__nowrap">{r.edit}</span>
                      {r.changed && <span className="bo__muted bo__cell-sub">{r.changed}</span>}
                      {r.untracked && <span className="bo__muted bo__cell-sub">{r.untracked}</span>}
                    </span>
                  </td>
                  <td data-label="Uso efetivo"><span className="bo__nowrap">{r.use}</span></td>
                  <td data-label="Chamadas ao modelo">
                    <span className="bo__cell-stack">
                      <span className="bo__nowrap">{r.failure === '—' ? '—' : `${r.failure} com falha`}</span>
                      {r.cost !== '—' && <span className="bo__muted bo__cell-sub">{r.cost} por chamada</span>}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <details className="bo-fold">
          <summary className="bo-fold__summary">Como cada número é calculado</summary>
          <p className="bo-fold__body bo-section__sub">
            Aprovação: conteúdo gerado no período que o professor publicou (avaliação, material, plano de aula) ou levou para uma partida
            (quiz). Edição: dos aprovados, os que tiveram questão, slide, pergunta ou parte do plano (objetivo, etapa, atividade) mudada,
            acrescentada ou tirada até a primeira publicação ou partida; o conteúdo gerado antes desta medição fica fora. Na aula da
            unidade, a referência é o roteiro que a IA completou. Uso efetivo: avaliações com envio de aluno e quizzes com resposta numa
            partida; plano e material não recebem envio. Falha e custo vêm das chamadas ao modelo no mesmo período. Mudar a ordem não
            conta como edição.
          </p>
        </details>
      </section>

      {callRows.length > 0 && (
        <section className="bo-section" aria-labelledby="quality-calls">
          <div className="bo-section__head">
            <h2 id="quality-calls" className="bo-section__title">
              Outras funcionalidades de IA
            </h2>
            <span className="bo-section__sub">Sem conteúdo para publicar: só as chamadas ao modelo.</span>
          </div>
          <div className="bo__tablewrap">
            <table className="bo__table bo__table--cards" aria-label="Chamadas ao modelo das outras funcionalidades" data-testid="ai-quality-calls">
              <thead>
                <tr>
                  <th>Funcionalidade</th>
                  <th className="num">Chamadas</th>
                  <th>Falha</th>
                  <th className="num">Custo por chamada</th>
                </tr>
              </thead>
              <tbody>
                {callRows.map((r) => (
                  <tr key={r.feature}>
                    <td data-primary>{r.label}</td>
                    <td data-label="Chamadas" className="num">{r.calls}</td>
                    <td data-label="Falha"><span className="bo__nowrap">{r.failure}</span></td>
                    <td data-label="Custo por chamada" className="num">{r.cost}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}
    </>
  )
}
