import { LETTERS } from '../../lib/radar.js'
import { Modal } from '../ui.jsx'
import './Radar.css'

/** O que o aluno vê, com uma questão do conjunto. Nada aqui envia resposta. */
export default function StudentPreview({ kit, onClose }) {
  const q = kit.questions?.find((x) => x.skill_code === kit.skill_code && x.difficulty === 'medium') ?? kit.questions?.[0]
  return (
    <Modal title="Visão do aluno" onClose={onClose}>
      <p className="rd-muted">O aluno nunca lê “Radar”, “dificuldade” nem o código da habilidade.</p>
      <div className="rd-phone" data-testid="student-preview">
        <p className="rd-phone__title">Atividade para você</p>
        <p className="rd-muted">{kit.subject} · Não vale nota</p>
        <p className="rd-muted">Questão 1 de até 8</p>
        <div className="act__bar" aria-hidden="true"><span style={{ width: '12%' }} /></div>
        {q ? (
          <>
            <p className="act__prompt">{q.prompt}</p>
            <ul className="act__choices rd-phone__choices">
              {q.choices.map((c, i) => <li key={i} className="act__choice">{LETTERS[i]}) {c}</li>)}
            </ul>
            <span className="pe-btn pe-btn--primary act__send" aria-hidden="true">Responder</span>
          </>
        ) : <p className="rd-text">Ainda não há questões neste conjunto.</p>}
      </div>
    </Modal>
  )
}
