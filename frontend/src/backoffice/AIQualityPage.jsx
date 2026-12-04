import { useCallback, useEffect, useState } from 'react'

import { IconHistory } from '../components/icons/Icons.jsx'
import { getAIQuality } from './api.js'
import { aiQualityRows, formatDate, formatUSD, rateOf } from './format.js'
import Kpi from './Kpi.jsx'

const PERIODS = [
  { days: 7, label: 'Últimos 7 dias' },
  { days: 30, label: 'Últimos 30 dias' },
  { days: 90, label: 'Últimos 90 dias' },
]

/**
 * Qualidade da IA (F2-10, PRD §11): o que acontece com o que a IA gera, por
 * funcionalidade e no total de todas as escolas, para o conteúdo criado no
 * período. Aprovar é publicar (o professor revisa antes, PRD §7.3).
 */
export default function AIQualityPage() {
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
    <section>
      <div className="bo__titlebar">
        <h1 className="bo__title">Qualidade da IA</h1>
        <div className="bo__pagebar-actions">
          <select className="select bo__panel-select" aria-label="Período" value={days} onChange={(e) => setDays(Number(e.target.value))}>
            {PERIODS.map((p) => <option key={p.days} value={p.days}>{p.label}</option>)}
          </select>
          <button type="button" className="btn btn--ghost" onClick={load} disabled={loading}>
            <IconHistory aria-hidden="true" /> {loading ? 'Atualizando…' : 'Atualizar'}
          </button>
        </div>
      </div>
      {error && <p className="bo__alert" role="alert">{error}</p>}
      {!data && !error && <p className="bo__muted">Carregando…</p>}
      {data && <QualityBody data={data} />}
    </section>
  )
}

function QualityBody({ data }) {
  const t = data.total
  const rows = aiQualityRows(data)
  return (
    <>
      <div className="bo__card bo__panel">
        <div className="bo__panel-head">
          <h2 className="bo__panel-title">Todas as escolas</h2>
          <span className="bo__muted">Conteúdo gerado desde {formatDate(data.since)}: avaliações, recuperações e materiais.</span>
        </div>
        <div className="bo__kpi-tiles bo__kpi-tiles--3">
          <Kpi testid="kpi-approval" label="Aprovação" value={rateOf(t.approval, t.published, t.generated)} sub="geradas que o professor publicou" />
          <Kpi testid="kpi-edit" label="Editadas antes de publicar" value={rateOf(t.edit_rate, t.edited, t.tracked)}
            sub={t.untracked > 0 ? `das publicadas com registro; ${t.untracked} sem registro` : 'das publicadas'} />
          <Kpi testid="kpi-use" label="Efetivamente usadas" value={rateOf(t.use_rate, t.used, t.use_base)} sub="avaliações publicadas com envio de aluno" />
          <Kpi testid="kpi-failure" label="Falha nas chamadas" value={rateOf(t.failure_rate, t.errors, t.calls)} sub="timeout, recusa, limite ou saída inválida" />
          <Kpi testid="kpi-cost" label="Custo médio por chamada" value={t.avg_cost_micro_usd === null ? '—' : formatUSD(t.avg_cost_micro_usd)} sub="preço de lista, estimado" />
          <Kpi testid="kpi-generated" label="Geradas no período" value={String(t.generated)} sub={`${t.pending} em rascunho · ${t.discarded} na lixeira`} />
        </div>
      </div>

      <div className="bo__card bo__panel">
        <div className="bo__panel-head">
          <h2 className="bo__panel-title">Por funcionalidade</h2>
          <span className="bo__muted">Mudar a ordem das questões não conta como edição.</span>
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
        <p className="bo__muted bo__footnote">
          Aprovação: geradas no período que o professor publicou. Edição: das publicadas, as que tiveram questão (ou slide) mudada,
          acrescentada ou tirada até a primeira publicação; o conteúdo gerado antes desta medição fica fora. Uso efetivo: avaliações
          publicadas que receberam envio de aluno. Falha e custo vêm das chamadas ao modelo no mesmo período. Planos de aula e banco de
          questões ainda não entram: não têm publicação.
        </p>
      </div>
    </>
  )
}
