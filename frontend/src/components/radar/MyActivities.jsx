import { Link } from 'react-router-dom'

import { listMyActivities } from '../../api/radar.js'
import { useAsync } from '../../hooks/useAsync.js'
import { useModules } from '../../hooks/useModules.js'
import { useRole } from '../../hooks/useRole.jsx'
import { Module } from '../../lib/modules.js'
import '../../pages/PlanEditorPage.css'
import './Radar.css'

/** Início do aluno: a atividade que o professor mandou só para ele. Sem nenhuma, some. */
export default function MyActivities() {
  const on = useModules().hasModule(Module.radar)
  const { href } = useRole()
  const { data } = useAsync((signal) => (on ? listMyActivities(signal) : Promise.resolve(null)), { deps: [on] })
  const items = (data?.items ?? []).filter((a) => a.status === 'open')
  if (items.length === 0) return null
  return (
    <section className="pe card stu-panel" data-testid="my-activities">
      <header className="panel-head"><h2 className="panel-head__title">{items.length === 1 ? 'Atividade para você' : 'Atividades para você'}</h2></header>
      <ul className="rd-rows">
        {items.map((a) => (
          <li key={a.id} className="rd-row">
            <span className="rd-row__main">
              <strong>{a.subject || 'Atividade'}</strong>
              <span>{[a.teacher, a.answered > 0 ? `${a.answered} ${a.answered === 1 ? 'questão respondida' : 'questões respondidas'}` : `até ${a.max} questões`].filter(Boolean).join(' · ')}</span>
            </span>
            <Link className="pe-btn pe-btn--primary" to={href(`/atividades/${a.id}`)} aria-label={`${a.answered > 0 ? 'Continuar' : 'Começar'} a atividade de ${a.subject}`}>{a.answered > 0 ? 'Continuar' : 'Começar'}</Link>
          </li>
        ))}
      </ul>
    </section>
  )
}
