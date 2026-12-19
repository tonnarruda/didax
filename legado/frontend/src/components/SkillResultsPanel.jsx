import { useState } from 'react'

import * as assessments from '../api/assessments.js'
import { useAsync } from '../hooks/useAsync.js'
import { percentLabel, skillResultsNotes } from '../lib/skillResults.js'
import { PanelEmpty, PanelError, PanelLoading } from './PanelState.jsx'
import './SkillResultsPanel.css'

/**
 * Resultado da avaliação por habilidade BNCC (F1-14). Mostra, da pior para a
 * melhor, a porcentagem de acerto da turma em cada habilidade, somando os
 * pontos das questões ligadas a ela. classes são as turmas da avaliação.
 */
export default function SkillResultsPanel({ assessmentId, classes = [] }) {
  const [classId, setClassId] = useState('')
  const { data, error, loading, reload } = useAsync(
    (signal) => assessments.skillResults(assessmentId, classId, signal),
    { deps: [assessmentId, classId] },
  )
  const skills = data?.skills ?? []
  const notes = skillResultsNotes(data)

  return (
    <section className="card module-card skill-results" aria-labelledby="skill-results-title">
      <div className="skill-results__head">
        <h2 id="skill-results-title" className="class-panel__title">Resultado por habilidade</h2>
        {classes.length > 1 && (
          <select className="module-select" aria-label="Turma do resultado" value={classId} onChange={(e) => setClassId(e.target.value)}>
            <option value="">Todas as turmas</option>
            {classes.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
          </select>
        )}
      </div>
      {loading && <PanelLoading rows={3} />}
      {!loading && error && <PanelError error={error} onRetry={reload} />}
      {!loading && !error && skills.length === 0 && (
        <PanelEmpty message={Number(data?.counted ?? 0) === 0
          ? 'Ainda não há correção concluída com nota por questão.'
          : 'As questões corrigidas não têm habilidade BNCC.'}
        />
      )}
      {!loading && !error && skills.length > 0 && (
        <ul className="module-list">
          {skills.map((skill) => (
            <li key={skill.code} className="module-list__row skill-results__row">
              <span className="skill-results__skill">
                <strong>{skill.code}</strong>
                <span className="module-list__meta">{skill.description || 'Habilidade'}</span>
                <span className="module-list__meta">
                  {skill.questions === 1 ? '1 questão' : `${skill.questions} questões`}
                  {' · '}
                  {skill.students === 1 ? '1 aluno' : `${skill.students} alunos`}
                </span>
              </span>
              <span className="skill-results__score">
                <span className="skill-results__percent">{percentLabel(skill.percent)}</span>
                <span className="skill-results__bar" aria-hidden="true">
                  <span className="skill-results__fill" style={{ width: `${Math.max(0, Math.min(100, skill.percent))}%` }} />
                </span>
              </span>
            </li>
          ))}
        </ul>
      )}
      {!loading && !error && notes.length > 0 && (
        <ul className="skill-results__notes">
          {notes.map((note) => <li key={note} className="module-list__meta">{note}</li>)}
        </ul>
      )}
    </section>
  )
}
