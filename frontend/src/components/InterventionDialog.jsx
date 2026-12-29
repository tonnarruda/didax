import { useId, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { createIntervention } from '../api/interventions.js'
import { useRole } from '../hooks/useRole.jsx'
import { candidateLabel } from '../lib/recovery.js'
import { Banner, Modal, Spinner } from './ui.jsx'
import './RecoveryDialog.css'

const MAX_NOTES = 2000

/**
 * Registrar uma intervenção pedagógica a partir do diagnóstico (F2-08), sem
 * gerar atividade: reforço em sala, agrupamento, conversa com a família. O
 * servidor recalcula o diagnóstico e grava a foto. A coordenação escolhe o
 * professor responsável; o professor é o próprio responsável.
 */
export default function InterventionDialog({ skillCode, description = '', candidates, klass, subject = '', subjects = [], period = '', teachers = [], onClose, onCreated }) {
  const navigate = useNavigate()
  const { href, isCoordinator } = useRole()
  const ids = useId()
  const [chosen, setChosen] = useState(() => candidates.map((st) => st.student_id))
  const [title, setTitle] = useState('')
  const [notes, setNotes] = useState('')
  const [responsible, setResponsible] = useState('')
  const [pickedSubject, setPickedSubject] = useState(subject || (subjects.length === 1 ? subjects[0] : ''))
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const toggle = (id) => setChosen((list) => (list.includes(id) ? list.filter((x) => x !== id) : [...list, id]))
  const needsSubject = !subject && subjects.length > 1
  const ready = chosen.length > 0 && pickedSubject && !busy

  const submit = async () => {
    if (!ready) return
    setBusy(true)
    setError(null)
    try {
      const it = await createIntervention({
        classId: klass.id, subject: pickedSubject, period, skillCodes: [skillCode], studentIds: chosen,
        title, notes, responsibleId: responsible,
      })
      // Quem trabalha uma lista continua nela; sem onCreated, abre a intervenção.
      if (onCreated) onCreated(it)
      else navigate(href(`/intervencoes/${it.id}`))
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      title={`Registrar intervenção · ${skillCode}`}
      onClose={() => !busy && onClose()}
      footer={
        <>
          <button type="button" className="btn btn--ghost" disabled={busy} onClick={onClose}>Cancelar</button>
          <button type="button" className="btn btn--primary" disabled={!ready} onClick={submit}>
            {busy ? <Spinner /> : null} Registrar
          </button>
        </>
      }
    >
      <div className="recovery" data-testid="intervention-dialog">
        {description && <p className="recovery__desc">{description}</p>}
        <p className="recovery__lead">
          Registre o que vai ser feito com estes alunos de <strong>{klass.name}</strong>. A situação de cada um hoje fica
          guardada, para comparar depois. Atividades entram na intervenção quando você gerar ou ligar.
        </p>
        {error && <Banner tone="error">{error}</Banner>}

        <fieldset className="recovery__field">
          <legend>Alunos ({chosen.length} de {candidates.length})</legend>
          <ul className="recovery__students">
            {candidates.map((st) => (
              <li key={st.student_id}>
                <label className="module-check">
                  <input type="checkbox" checked={chosen.includes(st.student_id)} onChange={() => toggle(st.student_id)} disabled={busy} />
                  <span>{candidateLabel(st)}</span>
                </label>
              </li>
            ))}
          </ul>
          {chosen.length === 0 && <p className="recovery__warn">Marque pelo menos um aluno.</p>}
        </fieldset>

        <div className="recovery__row">
          <label className="recovery__field" htmlFor={`${ids}-title`}>
            <span className="recovery__label">Título</span>
            <input id={`${ids}-title`} className="module-input" maxLength={120} value={title} placeholder={`Intervenção em ${skillCode}`}
              onChange={(e) => setTitle(e.target.value)} disabled={busy} />
          </label>
          {needsSubject && (
            <label className="recovery__field" htmlFor={`${ids}-subject`}>
              <span className="recovery__label">Disciplina</span>
              <select id={`${ids}-subject`} className="module-select" value={pickedSubject} onChange={(e) => setPickedSubject(e.target.value)} disabled={busy}>
                <option value="">Escolha</option>
                {subjects.map((s) => <option key={s} value={s}>{s}</option>)}
              </select>
            </label>
          )}
          {isCoordinator && teachers.length > 0 && (
            <label className="recovery__field" htmlFor={`${ids}-resp`}>
              <span className="recovery__label">Responsável</span>
              <select id={`${ids}-resp`} className="module-select" value={responsible} onChange={(e) => setResponsible(e.target.value)} disabled={busy}>
                <option value="">Eu (coordenação)</option>
                {teachers.map((t) => <option key={`${t.teacher_id}|${t.subject}`} value={t.teacher_id}>{t.teacher_name || t.teacher_id} · {t.subject}</option>)}
              </select>
            </label>
          )}
        </div>

        <label className="recovery__field" htmlFor={`${ids}-notes`}>
          <span className="recovery__label">O que vai ser feito</span>
          <textarea id={`${ids}-notes`} className="module-textarea" rows="4" maxLength={MAX_NOTES} value={notes} disabled={busy}
            placeholder="Ex.: reforço às terças com experimentos de termômetro; retomar em 3 semanas."
            onChange={(e) => setNotes(e.target.value)} />
          <span className="recovery__hint">
            {notes.length}/{MAX_NOTES}. As anotações são do grupo: não registre saúde, família ou religião sem necessidade pedagógica.
          </span>
        </label>
      </div>
    </Modal>
  )
}
