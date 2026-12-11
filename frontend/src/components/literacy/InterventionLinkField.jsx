import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import { linkableInterventions, studentsLabel } from '../../lib/literacy.js'

/**
 * Campo opcional "Vincular a uma intervenção" das telas de nova atividade
 * (D-23). Só aparece quando as turmas escolhidas têm intervenção aberta do
 * mesmo tipo. Vinculada, a redação vai só para os alunos do grupo e a
 * intervenção passa a "em andamento" ao publicar.
 */
export default function InterventionLinkField({ classIds, kind, value, onChange }) {
  const list = useAsync((signal) => api.literacyInterventions('', signal).catch(() => ({ items: [] })))
  const options = linkableInterventions(list.data?.items, classIds, kind)
  if (!options.length) return null
  const chosen = options.find((i) => i.id === value)
  return (
    <label className="field">
      <span className="field__label">Vincular a uma intervenção (opcional)</span>
      <select className="select" value={value} onChange={(e) => onChange(e.target.value)}>
        <option value="">Nenhuma</option>
        {options.map((i) => (
          <option key={i.id} value={i.id}>
            {i.recommendation.skill} · {studentsLabel(i.student_names)} · {i.class_name}
          </option>
        ))}
      </select>
      {chosen && (
        <span className="field__hint">
          {kind === 'leitura'
            ? `O resultado de ${studentsLabel(chosen.student_names)} entra na intervenção.`
            : `Vai só para ${studentsLabel(chosen.student_names)}, e a intervenção passa a em andamento.`}
        </span>
      )}
    </label>
  )
}
