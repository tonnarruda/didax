import { gradeGroups } from '../lib/schoolStage.js'

/**
 * Série da turma escolhida numa lista, agrupada por etapa de ensino. As
 * opções são as mesmas do assistente de plano, para a série casar com a BNCC.
 */
export default function GradeSelect({ id, value, onChange }) {
  return (
    <select id={id} className="select" value={value ?? ''} onChange={(e) => onChange(e.target.value)}>
      <option value="">Sem série</option>
      {gradeGroups(value).map((g) => (
        <optgroup key={g.label} label={g.label}>
          {g.grades.map((grade) => (
            <option key={grade} value={grade}>
              {grade}
            </option>
          ))}
        </optgroup>
      ))}
    </select>
  )
}
