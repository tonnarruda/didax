import { useId } from 'react'

import { cx } from '../../lib/cx.js'
import { MAX_WEEKLY } from '../../lib/classes.js'
import './SubjectsEditor.css'

/**
 * Disciplinas da turma (SPEC-005 FR-83): uma linha por disciplina da matriz da
 * série, com marcar, professor e aulas por semana. Só professores ativos da
 * escola aparecem (SPEC-003 D-25). errors: {subjectId: texto}.
 */
export function SubjectsEditor({ rows, onChange, teachers, errors = {}, disabled = false }) {
  const base = useId()
  const update = (i, patch) => onChange(rows.map((r, j) => (j === i ? { ...r, ...patch } : r)))
  if (!rows.length) return <p className="subjects__empty">Escolha a série para ver as disciplinas da matriz.</p>
  return (
    <fieldset className="subjects" disabled={disabled}>
      <legend className="subjects__legend">Disciplinas</legend>
      <ul className="subjects__list">
        {rows.map((r, i) => {
          const id = `${base}-${r.subjectId}`
          const err = errors[r.subjectId]
          return (
            <li key={r.subjectId} className={cx('subjects__row', r.selected && 'subjects__row--on', err && 'subjects__row--error')}>
              <div className="subjects__check">
                <input id={id} type="checkbox" checked={r.selected} onChange={(e) => update(i, { selected: e.target.checked })} />
                <label htmlFor={id}>
                  {r.name}
                  {r.mandatory && <span className="subjects__tag">obrigatória</span>}
                </label>
              </div>
              {r.selected && (
                <div className="subjects__fields">
                  <label className="subjects__field">
                    <span>Professor</span>
                    <select
                      className="field__control--select"
                      aria-label={`Professor de ${r.name}`}
                      aria-describedby={err ? `${id}-err` : undefined}
                      value={r.teacherUserId}
                      onChange={(e) => update(i, { teacherUserId: e.target.value })}
                    >
                      <option value="">Sem professor por enquanto</option>
                      {teachers.map((t) => (
                        <option key={t.userId} value={t.userId}>
                          {t.name}
                        </option>
                      ))}
                    </select>
                  </label>
                  <label className="subjects__field subjects__field--lessons">
                    <span>Aulas/semana</span>
                    <input
                      type="number"
                      inputMode="numeric"
                      aria-label={`Aulas por semana de ${r.name}`}
                      aria-invalid={err ? true : undefined}
                      aria-describedby={err ? `${id}-err` : undefined}
                      min="0"
                      max={MAX_WEEKLY}
                      value={r.weeklyLessons}
                      onChange={(e) => update(i, { weeklyLessons: e.target.value })}
                    />
                  </label>
                </div>
              )}
              {err && (
                <p id={`${id}-err`} className="subjects__error">
                  {err}
                </p>
              )}
            </li>
          )
        })}
      </ul>
    </fieldset>
  )
}
