import { useId, useState } from 'react'

import { studentsOf, toggleTarget } from '../lib/targeting.js'
import './TargetStudents.css'

/**
 * "Quem recebe" (F2-06): a turma inteira ou só alguns alunos das turmas
 * escolhidas. value é a lista de IDs; vazia é a turma inteira.
 */
export default function TargetStudents({ classes = [], value = [], onChange, disabled = false, label = 'a atividade' }) {
  const name = useId()
  // "Só alguns" fica marcado enquanto a professora escolhe, mesmo com a lista
  // ainda vazia; ao salvar, lista vazia volta a ser a turma inteira.
  const [some, setSome] = useState(value.length > 0)
  const students = studentsOf(classes)
  const targeted = some || value.length > 0

  if (classes.length === 0) {
    return <p className="target__hint">Escolha a turma primeiro.</p>
  }
  return (
    <div className="target" data-testid="target-students">
      <div className="target__modes" role="radiogroup" aria-label={`Quem recebe ${label}`}>
        <label className="module-check">
          <input type="radio" name={name} checked={!targeted} disabled={disabled}
            onChange={() => { setSome(false); onChange([]) }} />
          Toda a turma
        </label>
        <label className="module-check">
          <input type="radio" name={name} checked={targeted} disabled={disabled} onChange={() => setSome(true)} />
          Só alguns alunos
        </label>
      </div>
      {targeted && (
        <>
          <p className="target__hint">
            Só os alunos marcados veem {label} e podem responder. Os outros não a veem, e ela não aparece no boletim deles.
            {value.length === 0 && <strong> Marque pelo menos um aluno, ou ela vai para a turma inteira.</strong>}
          </p>
          <ul className="target__list" data-testid="target-list">
            {students.map((s) => (
              <li key={s.id}>
                <label className="module-check">
                  <input type="checkbox" checked={value.includes(s.id)} disabled={disabled}
                    onChange={() => onChange(toggleTarget(value, s.id))} />
                  <span>{s.name}</span>
                  {classes.length > 1 && <span className="target__class">{s.className}</span>}
                </label>
              </li>
            ))}
          </ul>
          {/* Só os visíveis: o anonimizado (F4-03) fica fora da conta. */}
          <p className="target__count">{value.filter((id) => students.some((st) => st.id === id)).length} de {students.length} alunos</p>
        </>
      )}
    </div>
  )
}
