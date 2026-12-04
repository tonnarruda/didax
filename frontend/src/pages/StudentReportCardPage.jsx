import { useState } from 'react'

import { listClasses } from '../api/classes.js'
import { getReportCard } from '../api/student.js'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Modal } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { scoreLabel } from '../lib/format.js'
import { annualLabel, percentLabel } from '../lib/gradebook.js'
import '../components/ClassGradebook.css'
import './ModulePages.css'
import './StudentReportCardPage.css'

const KIND_LABEL = { prova: 'Prova', trabalho: 'Trabalho', atividade: 'Atividade', simulado: 'Simulado' }

/** Boletim do aluno (SPEC-017 BL-09): só mostra nota de período fechado. */
export default function StudentReportCardPage() {
  // Ano letivo (F1-18): depois da virada o aluno tem turma em dois anos, e
  // cada boletim mostra a turma do seu ano. Sem escolha, o ano atual.
  const [year, setYear] = useState('')
  const { data, error, loading, reload } = useAsync((signal) => getReportCard(year || undefined, signal), { deps: [year] })
  const years = useAsync((signal) => listClasses(signal, { year: 'all' }), { deps: [] }).data?.years ?? []
  const [detail, setDetail] = useState(null)

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Boletim {data ? data.year : ''}</h1>
          <p className="page-head__subtitle">
            A nota aparece quando o professor fecha o período. Antes disso, o período fica “em andamento”.
          </p>
        </div>
        {years.length > 1 && (
          <label className="report__year">
            <span>Ano letivo</span>
            <select className="module-select" aria-label="Ano letivo" value={year || String(data?.year ?? '')} onChange={(e) => setYear(e.target.value)}>
              {years.map((y) => <option key={y} value={y}>{y}</option>)}
            </select>
          </label>
        )}
      </header>

      <section className="card module-card">
        {loading && <PanelLoading rows={4} />}
        {error && <PanelError error={error} onRetry={reload} />}
        {data && data.subjects.length === 0 && <PanelEmpty message="Você ainda não está em nenhuma turma." />}
        {data && data.subjects.length > 0 && (
          <>
            <p className="gradebook__rules">
              Média mínima <strong>{scoreLabel(data.min_grade)}</strong> · frequência mínima{' '}
              <strong>{percentLabel(data.min_attendance)}</strong>. Toque numa nota para ver as avaliações.
            </p>
            <div className="gradebook__wrap report">
              <table className="gradebook__table report__table">
                <thead>
                  <tr>
                    <th scope="col">Disciplina</th>
                    {data.periods.map((p) => <th key={p.id} scope="col" className="num">{p.name}</th>)}
                    <th scope="col">Resultado</th>
                  </tr>
                </thead>
                <tbody>
                  {data.subjects.map((s) => {
                    const res = annualLabel(s.annual)
                    return (
                      <tr key={`${s.class_id}|${s.subject}`}>
                        <th scope="row" className="gradebook__name">
                          {s.subject || s.class_name}
                          <span className="gradebook__meta report__class">{s.class_name}</span>
                        </th>
                        {s.cells.map((c, i) => {
                          const period = data.periods[i]
                          if (c.status !== 'closed') {
                            return <td key={c.period_id} data-label={period.name} className="num report__open">em andamento</td>
                          }
                          const low = c.average != null && c.average < data.min_grade
                          return (
                            <td key={c.period_id} data-label={period.name} className="num">
                              <button type="button" className={`report__cell${low ? ' gradebook__neg' : ''}`}
                                onClick={() => setDetail({ subject: s.subject || s.class_name, period, cell: c })}
                                aria-label={`${s.subject}, ${period.name}: média ${c.average == null ? 'sem nota' : scoreLabel(c.average)}. Ver avaliações`}>
                                {c.average == null ? '—' : scoreLabel(c.average)}
                              </button>
                              <span className={`gradebook__meta report__freq${c.attendance != null && c.attendance < data.min_attendance ? ' gradebook__neg' : ''}`}>
                                freq. {percentLabel(c.attendance)}
                              </span>
                            </td>
                          )
                        })}
                        <td data-label="Resultado">
                          {s.annual.complete && s.annual.average != null && (
                            <strong className="report__annual">{scoreLabel(s.annual.average)}</strong>
                          )}
                          <span className={`gradebook__tag gradebook__tag--${res.tone}`}>{res.label}</span>
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          </>
        )}
      </section>

      {detail && (
        <Modal title={`${detail.subject} · ${detail.period.name}`} onClose={() => setDetail(null)}>
          <p className="gradebook__rules">
            Média <strong>{detail.cell.average == null ? '—' : scoreLabel(detail.cell.average)}</strong> · frequência{' '}
            <strong>{percentLabel(detail.cell.attendance)}</strong>
            {detail.cell.sessions > 0 ? ` (${detail.cell.present} de ${detail.cell.sessions} aulas)` : ''}
          </p>
          <h3 className="gradebook__subtitle">Entram na média</h3>
          <ul className="gradebook__list">
            {detail.cell.items.filter((i) => i.counts_for_grade).map((i) => (
              <li key={i.title}>
                <span>{i.title}</span>
                <span className="gradebook__meta">
                  {KIND_LABEL[i.kind] ?? i.kind} · peso {i.weight.toLocaleString('pt-BR')} · nota{' '}
                  {i.score == null ? 'não entregue' : scoreLabel(i.score)}
                </span>
              </li>
            ))}
          </ul>
          {detail.cell.items.some((i) => !i.counts_for_grade) && (
            <>
              <h3 className="gradebook__subtitle">Não entram na média</h3>
              <ul className="gradebook__list">
                {detail.cell.items.filter((i) => !i.counts_for_grade).map((i) => (
                  <li key={i.title}>
                    <span>{i.title}</span>
                    <span className="gradebook__meta">
                      {KIND_LABEL[i.kind] ?? i.kind} · nota {i.score == null ? 'não entregue' : scoreLabel(i.score)}
                    </span>
                  </li>
                ))}
              </ul>
            </>
          )}
        </Modal>
      )}
    </div>
  )
}
