import { Link } from 'react-router-dom'

import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import { useRole } from '../../hooks/useRole.jsx'
import { ENEM_COMPETENCIES, competencyLabel, competencyValue, competencyWidth, delta, deltaText, deltaTone, enemBand } from '../../lib/enem.js'
import { ENEM_MODE_LABEL, gradeLabel } from '../../lib/literacy.js'
import { PanelEmpty, PanelError, PanelLoading } from '../PanelState.jsx'
import './Enem.css'

const dateLabel = (iso) => new Date(iso).toLocaleDateString('pt-BR')

/**
 * Evolução ENEM de um aluno, para a equipe (SPEC-023 EN-07, EN-08; PRD §7.7).
 * O aluno usa o mesmo corpo na "Minha preparação ENEM".
 */
export default function EnemProgressView({ studentId }) {
  const { data, error, loading, reload } = useAsync((signal) => api.enemProgress(studentId, signal), { deps: [studentId] })
  if (loading && !data) return <PanelLoading rows={4} label="Carregando evolução…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  if (!data.mode) return <PanelEmpty message="A preparação para a redação do ENEM começa no 9º ano." />
  return (
    <>
      <p className="enem-meta">
        {gradeLabel(data.grade)} · {ENEM_MODE_LABEL[data.mode] ?? data.mode}
      </p>
      <EnemProgressBody data={data} student={false} />
    </>
  )
}

/**
 * Desempenho por competência (última redação, com a variação desde a anterior),
 * o que treinar, a lista de redações e o foco da série. No 9º ano o servidor não
 * manda pontos (EN-09): as barras e a variação usam o nível (0–5).
 */
export function EnemProgressBody({ data, student }) {
  const { href } = useRole()
  const points = data.points ?? []
  const withScore = points.some((p) => p.total != null)
  const ninth = data.mode === 'formativo' && !withScore
  const last = points.at(-1)
  const prev = points.length > 1 ? points.at(-2) : null
  return (
    <div className="enem-body">
      <section className="enem-card" aria-labelledby="enem-perf">
        <div className="enem-card__head">
          <h2 id="enem-perf" className="enem-card__title">
            {student ? 'Seu desempenho' : 'Desempenho por competência'}
          </h2>
          {last && (
            <span className="enem-muted">
              Última redação: {last.title || 'Redação'} · {dateLabel(last.published_at)}
            </span>
          )}
        </div>
        {!last && (
          <p className="enem-muted">
            {student ? 'Sua primeira redação corrigida aparece aqui' : 'A primeira redação corrigida aparece aqui'}, com {ninth ? 'o nível' : 'a nota'} de
            cada competência.
          </p>
        )}
        {last && withScore && (
          <p className="enem-total">
            <span className="enem-total__value">{last.total}</span>
            <span className="enem-total__max">de 1.000</span>
            {prev && <span className={`enem-trend enem-trend--${deltaTone(delta(last.total, prev.total))}`}>{deltaText(delta(last.total, prev.total))} desde a anterior</span>}
          </p>
        )}
        <ul className="enem-comp">
          {ENEM_COMPETENCIES.map((c) => {
            const now = competencyValue(last, c.key)
            const d = delta(now, competencyValue(prev, c.key))
            return (
              <li key={c.key} className="enem-comp__row">
                <span className="enem-comp__label">{competencyLabel(c.key)}</span>
                <span className="enem-comp__track" aria-hidden="true">
                  <span
                    className={`enem-comp__fill enem-comp__fill--${withScore ? enemBand(now) : enemBand(now == null ? null : now * 40)}`}
                    style={{ width: `${competencyWidth(now, withScore)}%` }}
                  />
                </span>
                <span className="enem-comp__value">
                  {now == null ? '—' : withScore ? now : `Nível ${now} de 5`}
                  {d ? <span className={`enem-trend enem-trend--${deltaTone(d)}`}> {deltaText(d)}</span> : null}
                </span>
              </li>
            )
          })}
        </ul>
        {withScore && <p className="enem-note">{data.disclaimer}</p>}
        {ninth && student && <p className="enem-note">No 9º ano você vê o nível de cada competência, sem nota: o foco é aprender a estrutura da redação.</p>}
      </section>

      {(data.recommendations ?? []).length > 0 && (
        <section aria-labelledby="enem-recs">
          <h2 id="enem-recs" className="enem-section-title">
            O que treinar agora
          </h2>
          <ul className="enem-recs">
            {data.recommendations.map((r) => (
              <li key={r.competency} className="enem-rec">
                <span className="enem-rec__tag">{r.competency.toUpperCase()}</span>
                <div className="enem-rec__body">
                  <strong className="enem-rec__title">{r.skill}</strong>
                  <p className="enem-rec__text">{r.activity}</p>
                  <p className="enem-muted">Meta: {r.goal}</p>
                </div>
              </li>
            ))}
          </ul>
        </section>
      )}

      {points.length > 0 && (
        <section aria-labelledby="enem-essays">
          <h2 id="enem-essays" className="enem-section-title">
            {student ? 'Suas redações' : 'Redações corrigidas'} · {points.length}
          </h2>
          <ul className="enem-essays">
            {[...points].reverse().map((p, i, arr) => {
              const before = arr[i + 1]
              const d = withScore && before ? delta(p.total, before.total) : null
              return (
                <li key={p.result_id}>
                  <Link className="enem-essay" to={href(`/letramento/producao-textual/atividades/${p.activity_id}`)}>
                    <span className="enem-essay__main">
                      <span className="enem-essay__title">{p.title || 'Redação'}</span>
                      <span className="enem-muted">{dateLabel(p.published_at)}</span>
                    </span>
                    {withScore && (
                      <span className="enem-essay__score">
                        <strong>{p.total}</strong>
                        {d ? <span className={`enem-trend enem-trend--${deltaTone(d)}`}>{deltaText(d)}</span> : null}
                      </span>
                    )}
                    <span className="enem-essay__go">Ver correção</span>
                  </Link>
                </li>
              )
            })}
          </ul>
        </section>
      )}

      {(data.focus ?? []).length > 0 && (
        <details className="enem-focus">
          <summary>O que o {gradeLabel(data.grade)} trabalha na trilha ENEM</summary>
          <ul className="enem-focus__list">
            {data.focus.map((f) => (
              <li key={f}>{f}</li>
            ))}
          </ul>
        </details>
      )}
    </div>
  )
}
