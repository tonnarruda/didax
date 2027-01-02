import { useState } from 'react'
import { Link } from 'react-router-dom'

import { isFlagged, pct } from '../../lib/diagnosis.js'
import { activeForSkill } from '../../lib/interventions.js'
import { skillNote } from '../../lib/radar.js'
import SmallSample from '../SmallSample.jsx'
import { Menu, Modal } from '../ui.jsx'
import StatusPill from './StatusPill.jsx'
import '../../pages/DiagnosisPage.css'
import './Radar.css'

// Alunos à vista por turma: com 30, a segunda turma sumia da tela.
const FIRST = 8

/**
 * Uma habilidade: quem precisa de ajuda em cada turma e o que fazer. A
 * intervenção e a investigação são de uma turma, então a ação fica em cada
 * uma. `actions` vem só com o que o papel pode fazer.
 */
export default function SkillPanel({ item, cut, actions, interventions, href, onStudent, onEvidence, onClose }) {
  return (
    <Modal side title={item.skill_code} onClose={onClose} footer={
      <button type="button" className="pe-btn pe-btn--secondary" onClick={onEvidence}>Ver as questões</button>
    }>
      <div className="rd-stack" data-testid="skill-panel">
        {item.description && <p className="rd-text">{item.description}</p>}
        {item.classes.map((c) => (
          <ClassBlock key={c.id} item={item} room={c} cut={cut} actions={actions} href={href} onStudent={onStudent}
            ongoing={activeForSkill(interventions, c.id, item.skill_code)} />
        ))}
      </div>
    </Modal>
  )
}

function ClassBlock({ item, room, cut, actions, ongoing, href, onStudent }) {
  const [all, setAll] = useState(false)
  // Quem está em dúvida e não foi sinalizado também aparece, uma vez só.
  const people = [...room.students, ...room.doubts.filter((d) => !room.students.some((s) => s.student_id === d.student_id))]
  const shown = all ? people : people.slice(0, FIRST)
  const group = { skill_code: item.skill_code, description: item.description, class_id: room.id, students: room.students }
  const doubts = room.doubts.length > 0 ? room.doubts : room.students
  return (
    <section className="dg-class" aria-label={room.name} data-class={room.id}>
      <h3 className="dg-class__head">
        {room.name}
        {typeof room.percent === 'number' && <small>{pct(room.percent)} de acerto na turma<SmallSample students={room.size} cut={cut} /></small>}
        {people.length === 0 && isFlagged(room.status) && <StatusPill status={room.status} />}
      </h3>
      {people.length > 0 && (
        <ul className="dg-people">
          {shown.map((st) => (
            <li key={st.student_id}>
              <button type="button" className="dg-person" onClick={() => onStudent({ ...st, class_id: room.id })}>
                <span className="dg-person__name">{st.student_name || 'Aluno sem nome'}</span>
                <span className="dg-person__pct">{pct(st.percent)}</span>
                <StatusPill status={st.status} />
                {skillNote(st) && <span className="dg-person__note">{skillNote(st)}</span>}
              </button>
            </li>
          ))}
        </ul>
      )}
      {people.length > FIRST && (
        <button type="button" className="rd-more" aria-expanded={all} onClick={() => setAll((v) => !v)}>{all ? 'Mostrar menos' : `Ver os ${people.length} alunos`}</button>
      )}
      {ongoing.length > 0 && (
        <p className="rd-muted" data-testid="skill-ongoing">
          Em andamento:{' '}
          {ongoing.map((it, i) => <span key={it.id}>{i > 0 && ', '}<Link className="rd-link" to={href(`/radar/intervencoes/${it.id}`)}>{it.title}</Link></span>)}
        </p>
      )}
      {people.length > 0 && (actions.register || actions.investigate) && (
        <div className="rd-actions">
          {actions.register && room.students.length > 0 && (
            <button type="button" className={`pe-btn pe-btn--${ongoing.length > 0 ? 'secondary' : 'primary'}`} onClick={() => actions.register(group)}
              aria-label={`Criar intervenção para ${room.name}`}>Criar intervenção</button>
          )}
          {actions.investigate && (
            <button type="button" className="pe-btn pe-btn--secondary" onClick={() => actions.investigate({ ...group, students: doubts })}
              aria-label={`Investigar ${room.name}`}>Investigar</button>
          )}
          {actions.recover && room.students.length > 0 && (
            <Menu label={`Mais ações para ${room.name}`} align="left" items={[{ label: 'Gerar atividade de recuperação', onSelect: () => actions.recover(group) }]} />
          )}
        </div>
      )}
    </section>
  )
}
