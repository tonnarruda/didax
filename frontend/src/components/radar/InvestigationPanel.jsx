import { useState } from 'react'
import { Link } from 'react-router-dom'

import { getInvestigation } from '../../api/radar.js'
import { useAsync } from '../../hooks/useAsync.js'
import { useRole } from '../../hooks/useRole.jsx'
import { adaptivePath, investigationStatus } from '../../lib/radar.js'
import { IconChevronDown, IconEye } from '../icons/Icons.jsx'
import { Tag } from '../planEditor/PlanEditorParts.jsx'
import { Banner, Modal, Spinner } from '../ui.jsx'
import './Radar.css'

const day = (iso) => new Date(iso).toLocaleDateString('pt-BR')

/** Uma habilidade numa turma: a conclusão de cada aluno e o caminho dele. */
export default function InvestigationPanel({ group, kit, onClose, onPreview, onSend }) {
  const { href } = useRole()
  const [open, setOpen] = useState('')
  return (
    <Modal side title={`${group.skill_code} · ${group.class_name}`} onClose={onClose} footer={
      <>
        {kit && <Link className="btn btn--ghost" to={href(`/radar/investigacoes/questoes/${kit.id}`)}>Ver questões</Link>}
        {onSend
          ? <button type="button" className="btn btn--primary" onClick={onSend}>Enviar para mais alunos</button>
          : <button type="button" className="btn btn--primary" onClick={onClose}>Fechar</button>}
      </>
    }>
      <div className="rd-stack" data-testid="investigation-panel">
        <div className="rd-stack rd-stack--tight">
          {group.description && <p className="rd-text">{group.description}</p>}
          <p className="rd-muted">{group.subject} · {group.finished} de {group.total} {group.total === 1 ? 'aluno com conclusão' : 'alunos com conclusão'}</p>
        </div>
        {kit?.questions?.length > 0 && (
          <span><button type="button" className="pe-btn pe-btn--secondary" onClick={onPreview}><IconEye aria-hidden="true" /> Visão do aluno</button></span>
        )}
        <section aria-label="Alunos">
          <ul className="rd-people">
            {group.items.map((inv) => {
              const st = investigationStatus(inv)
              const on = open === inv.id
              return (
                <li key={inv.id} className="rd-person">
                  <button type="button" className="rd-person__head" aria-expanded={on} onClick={() => setOpen(on ? '' : inv.id)}>
                    <span className="rd-person__name">{inv.student_name || 'Aluno'}<small>{day(inv.finished_at ?? inv.created_at)}</small></span>
                    <Tag tone={st.tone}>{st.label}</Tag>
                    <IconChevronDown aria-hidden="true" className="rd-person__chev" />
                  </button>
                  {on && <Path id={inv.id} link={href(`/radar/investigacoes/${inv.id}`)} />}
                </li>
              )
            })}
          </ul>
        </section>
      </div>
    </Modal>
  )
}

function Path({ id, link }) {
  const { data, error, loading } = useAsync((signal) => getInvestigation(id, signal), { deps: [id] })
  const steps = adaptivePath(data)
  return (
    <div className="rd-person__body">
      {loading && <p role="status" className="pe-loading"><Spinner /> Carregando…</p>}
      {error && <Banner tone="error">{error.userMessage || 'Não foi possível carregar.'}</Banner>}
      {data && (steps.length === 0 ? <p className="rd-muted">Ainda não respondeu.</p> : (
        <>
          <p className="rd-muted">Caminho das questões</p>
          <ol className="rd-path" data-testid="adaptive-path">
            {steps.map((s, i) => <li key={i} className={s.correct ? 'is-right' : 'is-wrong'}>{s.label} · {s.correct ? 'acertou' : 'errou'}</li>)}
          </ol>
        </>
      ))}
      <Link className="rd-link" to={link}>Ver respostas e conclusão</Link>
    </div>
  )
}
