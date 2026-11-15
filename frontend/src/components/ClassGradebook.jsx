import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { getGradebook } from '../api/classes.js'
import { getTerm } from '../api/terms.js'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { scoreLabel } from '../lib/format.js'
import { byName, percentLabel, situation } from '../lib/gradebook.js'
import { PanelEmpty, PanelError, PanelLoading } from './PanelState.jsx'
import './ClassGradebook.css'

const KIND_LABEL = { prova: 'Prova', trabalho: 'Trabalho', atividade: 'Atividade', simulado: 'Simulado' }

/**
 * Boletim da turma no período (SPEC-017 BL-12): média e frequência ao vivo,
 * calculadas pelo servidor. Ainda sem fechamento (2ª entrega).
 */
export default function ClassGradebook({ classId }) {
  const { href } = useRole()
  const term = useAsync((signal) => getTerm(undefined, signal), { deps: [] })
  const [periodId, setPeriodId] = useState('')

  useEffect(() => {
    if (!periodId && term.data) setPeriodId(term.data.current_period_id || term.data.periods[0]?.id || '')
  }, [term.data, periodId])

  const book = useAsync(
    (signal) => (periodId ? getGradebook(classId, periodId, signal) : Promise.resolve(null)),
    { deps: [classId, periodId] },
  )

  const data = book.data
  const students = data ? [...data.students].sort(byName) : []
  const counting = data ? data.assessments.filter((a) => a.counts_for_grade) : []
  const outside = data ? data.assessments.filter((a) => !a.counts_for_grade) : []

  return (
    <>
      <header className="class-panel__head">
        <h2 className="class-panel__title">Boletim</h2>
        {term.data && (
          <label className="gradebook__period">
            <span className="sr-only">Período</span>
            <select className="module-select" value={periodId} onChange={(e) => setPeriodId(e.target.value)}>
              {term.data.periods.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}{p.id === term.data.current_period_id ? ' (atual)' : ''}
                </option>
              ))}
            </select>
          </label>
        )}
      </header>

      {(term.loading || book.loading) && <PanelLoading rows={4} />}
      {term.error && <PanelError error={term.error} onRetry={term.reload} />}
      {book.error && <PanelError error={book.error} onRetry={book.reload} />}

      {data && !book.loading && (
        <>
          <p className="gradebook__rules">
            Média mínima <strong>{scoreLabel(data.min_grade)}</strong> · frequência mínima{' '}
            <strong>{percentLabel(data.min_attendance)}</strong> · {data.sessions_total}{' '}
            {data.sessions_total === 1 ? 'aula com chamada' : 'aulas com chamada'} no período.
            Média em andamento: muda até o fechamento do período.
          </p>

          {data.pending > 0 && (
            <p className="gradebook__warn" role="status">
              {data.pending} {data.pending === 1 ? 'envio aguarda' : 'envios aguardam'} correção e ainda não{' '}
              {data.pending === 1 ? 'entra' : 'entram'} na média.{' '}
              <Link to={href('/correcoes')}>Ir para Correções</Link>
            </p>
          )}

          {students.length === 0 ? (
            <PanelEmpty message="Nenhum aluno nesta turma." />
          ) : (
            <div className="gradebook__wrap">
              <table className="gradebook__table">
                <thead>
                  <tr>
                    <th scope="col">Aluno</th>
                    <th scope="col" className="num">Média</th>
                    <th scope="col" className="num">Frequência</th>
                    <th scope="col">Situação</th>
                  </tr>
                </thead>
                <tbody>
                  {students.map((s) => {
                    const sit = situation(s)
                    return (
                      <tr key={s.id}>
                        <th scope="row" className="gradebook__name">{s.name}</th>
                        <td data-label="Média" className={`num${s.below_grade ? ' gradebook__neg' : ''}`}>
                          {s.average == null ? '—' : scoreLabel(s.average)}
                          {s.graded > 0 && <span className="gradebook__meta"> · {s.graded} {s.graded === 1 ? 'nota' : 'notas'}</span>}
                        </td>
                        <td data-label="Frequência" className={`num${s.low_attendance ? ' gradebook__neg' : ''}`}>
                          {percentLabel(s.attendance)}
                          {s.sessions > 0 && <span className="gradebook__meta"> · {s.present}/{s.sessions}</span>}
                        </td>
                        <td data-label="Situação">
                          <span className={`gradebook__tag gradebook__tag--${sit.tone}`}>{sit.label}</span>
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          )}

          <section className="gradebook__asms" aria-label="Avaliações do período">
            <h3 className="gradebook__subtitle">Entram na média ({counting.length})</h3>
            {counting.length === 0 ? (
              <p className="gradebook__empty">Nenhuma avaliação publicada que conte para a média neste período.</p>
            ) : (
              <ul className="gradebook__list">
                {counting.map((a) => (
                  <li key={a.id}>
                    <Link to={href(`/avaliacoes/${a.id}`)}>{a.title}</Link>
                    <span className="gradebook__meta">
                      {KIND_LABEL[a.kind] ?? a.kind} · peso {a.weight.toLocaleString('pt-BR')} · {a.graded} corrigidas
                      {a.pending ? ` · ${a.pending} pendentes` : ''}
                    </span>
                  </li>
                ))}
              </ul>
            )}
            {outside.length > 0 && (
              <>
                <h3 className="gradebook__subtitle">Fora da média ({outside.length})</h3>
                <ul className="gradebook__list">
                  {outside.map((a) => (
                    <li key={a.id}>
                      <Link to={href(`/avaliacoes/${a.id}`)}>{a.title}</Link>
                      <span className="gradebook__meta">
                        {KIND_LABEL[a.kind] ?? a.kind} · {a.graded} corrigidas
                      </span>
                    </li>
                  ))}
                </ul>
              </>
            )}
          </section>
        </>
      )}
    </>
  )
}
