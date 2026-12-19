import { useState } from 'react'

import { Modal } from './ui.jsx'
import { scoreLabel } from '../lib/format.js'
import { annualLabel, percentLabel } from '../lib/gradebook.js'
import './ClassGradebook.css'
import '../pages/StudentReportCardPage.css'

const KIND_LABEL = { prova: 'Prova', trabalho: 'Trabalho', atividade: 'Atividade', simulado: 'Simulado' }

/**
 * Tabela do boletim (SPEC-017 BL-09) com o detalhe de cada nota: a mesma para
 * o aluno e para o responsável (F4-02), que lê o boletim pelo caminho do aluno.
 */
export default function ReportCardTable({ data }) {
  const [detail, setDetail] = useState(null)
  return (
    <>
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
    </>
  )
}
