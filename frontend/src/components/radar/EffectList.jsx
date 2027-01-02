import { Link } from 'react-router-dom'

import { useRole } from '../../hooks/useRole.jsx'
import { RESULTS, idleText } from '../../lib/radar.js'
import { Tag } from '../planEditor/PlanEditorParts.jsx'
import { Modal } from '../ui.jsx'
import './Radar.css'

/** A lista por trás de um número. */
export function EffectList({ data, open, onClose }) {
  const { href } = useRole()
  if (open.kind === 'state') {
    const list = data.interventions.filter((it) => it.state !== 'done').sort((a, b) => b.idle_days - a.idle_days)
    return (
      <Modal title={`Intervenções em andamento (${list.length})`} onClose={onClose} wide>
        <ul className="rd-rows">
          {list.map((it) => (
            <li key={it.id} className="rd-row">
              <span className="rd-row__main">
                <Link to={href(`/radar/intervencoes/${it.id}`)}>{it.title}</Link>
                <span>{[it.class_name, it.subject, it.skill_codes.join(', '), `${it.students} ${it.students === 1 ? 'aluno' : 'alunos'}`].filter(Boolean).join(' · ')}</span>
              </span>
              {it.state === 'stalled' && <Tag tone="warning">{idleText(it)}</Tag>}
            </li>
          ))}
        </ul>
      </Modal>
    )
  }
  const list = data.pairs.filter((p) => open.ids.includes(p.result))
  return (
    <Modal title={`${open.title} (${list.length})`} onClose={onClose} wide>
      <ul className="rd-rows">
        {list.map((p) => (
          <li key={`${p.intervention_id}|${p.student_id}|${p.skill_code}`} className="rd-row">
            <span className="rd-row__main">
              <strong>{p.student_name || 'Aluno sem nome'}</strong>
              <span>{[p.class_name, p.subject, p.skill_code, RESULTS.find((r) => r.id === p.result)?.label].filter(Boolean).join(' · ')}</span>
            </span>
            <Link className="pe-btn pe-btn--ghost" to={href(`/radar/intervencoes/${p.intervention_id}`)} aria-label={`Abrir a intervenção de ${p.student_name}`}>Abrir a intervenção</Link>
          </li>
        ))}
      </ul>
    </Modal>
  )
}
