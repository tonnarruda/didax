import { Link } from 'react-router-dom'

import { listInterventions } from '../../api/interventions.js'
import { listInvestigations } from '../../api/radar.js'
import { useAsync } from '../../hooks/useAsync.js'
import { useRole } from '../../hooks/useRole.jsx'
import { interventionDates, interventionStatus, tagTone } from '../../lib/interventions.js'
import { investigationStatus } from '../../lib/radar.js'
import { PanelError } from '../PanelState.jsx'
import { SectionCard, Tag } from '../planEditor/PlanEditorParts.jsx'
import './Radar.css'

const day = (iso) => new Date(iso).toLocaleDateString('pt-BR')
const same = (a, b) => (a ?? '').toLocaleLowerCase('pt-BR') === (b ?? '').toLocaleLowerCase('pt-BR')

/**
 * O que já foi feito com o aluno na disciplina: intervenções e investigações,
 * na mesma tela das habilidades, das evidências e das observações.
 */
export default function StudentRadar({ classId, studentId, subject }) {
  const { href } = useRole()
  const { data, error, reload } = useAsync(async (signal) => {
    const [itv, inv] = await Promise.all([listInterventions({ classId }, signal), listInvestigations({ classId, studentId }, signal)])
    return {
      interventions: (itv.items ?? []).filter((it) => same(it.subject, subject) && (it.students ?? []).some((s) => s.id === studentId)),
      investigations: (inv.items ?? []).filter((x) => same(x.subject, subject)),
    }
  }, { deps: [classId, studentId, subject] })

  // Sem nada registrado, o cartão não aparece.
  if (!error && (!data || data.interventions.length + data.investigations.length === 0)) return null
  return (
    <SectionCard title="Intervenções e investigações">
      {error && <PanelError error={error} onRetry={reload} />}
      {data && (
        <ul className="rd-rows" data-testid="student-radar">
          {data.interventions.map((it) => {
            const st = interventionStatus(it.status)
            return (
              <li key={it.id} className="rd-row">
                <span className="rd-row__main">
                  <Link to={href(`/radar/intervencoes/${it.id}`)}>{it.title}</Link>
                  <span>{interventionDates(it)}</span>
                </span>
                <Tag tone={tagTone(st.tone)}>{st.label}</Tag>
              </li>
            )
          })}
          {data.investigations.map((x) => {
            const st = investigationStatus(x)
            return (
              <li key={x.id} className="rd-row">
                <span className="rd-row__main">
                  <Link to={href(`/radar/investigacoes/${x.id}`)}>Investigação em {x.skill_code}</Link>
                  <span>Iniciada em {day(x.created_at)}{x.finished_at ? ` · terminada em ${day(x.finished_at)}` : ''}</span>
                </span>
                <Tag tone={st.tone}>{st.label}</Tag>
              </li>
            )
          })}
        </ul>
      )}
    </SectionCard>
  )
}
