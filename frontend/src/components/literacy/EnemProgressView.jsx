import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import { ENEM_MODE_LABEL } from '../../lib/literacy.js'
import { PanelEmpty, PanelError, PanelLoading } from '../PanelState.jsx'

const COMPETENCIES = ['c1', 'c2', 'c3', 'c4', 'c5']

/**
 * Evolução ENEM (SPEC-023 EN-07, EN-08, RF-021, RF-022): foco da série,
 * redações corrigidas com total e competências (quando a série vê pontuação),
 * e as recomendações para as competências mais fracas.
 */
export default function EnemProgressView({ studentId = 'me' }) {
  const { data, error, loading, reload } = useAsync((signal) => api.enemProgress(studentId, signal), { deps: [studentId] })
  if (loading && !data) return <PanelLoading rows={4} label="Carregando evolução…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  if (!data.mode) return <PanelEmpty message="A preparação para a redação do ENEM começa no 9º ano." />
  const points = data.points ?? []
  const withScore = points.some((p) => p.total != null)
  return (
    <div className="lit-rubrics">
      <section className="lit-prompt" aria-label="Foco da série">
        <h2 className="lit-h3">Trilha · {ENEM_MODE_LABEL[data.mode] ?? data.mode}</h2>
        <ul className="lit-list">
          {(data.focus ?? []).map((f) => (
            <li key={f}>{f}</li>
          ))}
        </ul>
      </section>
      {points.length === 0 ? (
        <PanelEmpty message="Nenhuma redação ENEM corrigida ainda." />
      ) : (
        <section aria-label="Evolução">
          <h2 className="lit-h3">Evolução</h2>
          {withScore && (
            <ul className="lit-bars" aria-label="Total estimado por redação">
              {points.map((p) => (
                <li key={p.result_id}>
                  <span className="lit-bars__label">{new Date(p.published_at).toLocaleDateString('pt-BR')}</span>
                  <span className="lit-bars__track">
                    <span className="lit-bars__fill" style={{ width: `${(p.total / 1000) * 100}%` }} />
                  </span>
                  <span className="lit-bars__value">{p.total}</span>
                </li>
              ))}
            </ul>
          )}
          <div className="lit-table-wrap">
            <table className="lit-table">
              <thead>
                <tr>
                  <th scope="col">Redação</th>
                  {COMPETENCIES.map((c) => (
                    <th scope="col" key={c}>
                      {c.toUpperCase()}
                    </th>
                  ))}
                  {withScore && <th scope="col">Total</th>}
                </tr>
              </thead>
              <tbody>
                {points.map((p) => (
                  <tr key={p.result_id}>
                    <th scope="row">{p.title || new Date(p.published_at).toLocaleDateString('pt-BR')}</th>
                    {COMPETENCIES.map((c) => (
                      <td key={c}>{withScore ? p.competency?.[c] : p.levels?.[c]}</td>
                    ))}
                    {withScore && <td>{p.total}</td>}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {data.disclaimer && <p className="lit-ai-note">{data.disclaimer}</p>}
        </section>
      )}
      {(data.recommendations ?? []).length > 0 && (
        <section aria-label="Recomendações">
          <h2 className="lit-h3">Para melhorar</h2>
          <ul className="lit-criteria">
            {data.recommendations.map((r) => (
              <li key={r.competency} className="lit-criteria__item">
                <div className="lit-criteria__head">
                  <strong>{r.skill}</strong>
                  <span className="lit-level">{r.competency.toUpperCase()}</span>
                </div>
                <p className="lit-criteria__text">{r.activity}</p>
                <p className="lit-muted">
                  {r.evidence} Objetivo: {r.goal}
                </p>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  )
}
