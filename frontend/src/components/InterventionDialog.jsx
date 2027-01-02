import { useId, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { createIntervention } from '../api/interventions.js'
import { useRole } from '../hooks/useRole.jsx'
import { discardSuggestion } from '../api/radar.js'
import { EMPTY_PLAN, formToPlan } from '../lib/radar.js'
import { pct, statusInfo } from '../lib/diagnosis.js'
import { candidateLabel } from '../lib/recovery.js'
import { skillTopic } from '../lib/skillTopic.js'
import PlanFields from './radar/PlanFields.jsx'
import { Banner, Modal, Spinner } from './ui.jsx'
import './RecoveryDialog.css'

const MAX_NOTES = 2000

/**
 * Registrar uma intervenção pedagógica a partir do diagnóstico (F2-08), sem
 * gerar atividade: reforço em sala, agrupamento, conversa com a família. O
 * servidor recalcula o diagnóstico e grava a foto. A coordenação escolhe o
 * professor responsável; o professor é o próprio responsável.
 *
 * `groups` são os grupos prontos (interventionGroups), um por turma, com
 * `klass`: dá para trocar a turma e tirar habilidades. Sem ele, vale a
 * habilidade e os alunos informados.
 */
export default function InterventionDialog({ skillCode, description = '', candidates = [], klass: room, subject = '', subjects = [], period = '', teachers: roomTeachers = [], groups = null, onClose, onCreated }) {
  const navigate = useNavigate()
  const { href, isCoordinator } = useRole()
  const ids = useId()
  const [at, setAt] = useState(0)
  const [skipped, setSkipped] = useState([])
  const [out, setOut] = useState([])
  const group = groups?.[at]
  const klass = group?.klass ?? room
  const teachers = group ? group.klass.teachers ?? [] : roomTeachers
  const codes = group ? group.skills.map((s) => s.skill_code).filter((c) => !skipped.includes(c)) : [skillCode]
  const people = group
    ? group.students.map((st) => ({ ...st, skills: st.skills.filter((s) => codes.includes(s.skill_code)) })).filter((st) => st.skills.length > 0)
    : candidates
  const chosen = people.map((st) => st.student_id).filter((id) => !out.includes(id))
  const [title, setTitle] = useState('')
  const [notes, setNotes] = useState('')
  const [responsible, setResponsible] = useState('')
  const [pickedSubject, setPickedSubject] = useState(subject || (subjects.length === 1 ? subjects[0] : ''))
  const [plan, setPlan] = useState(EMPTY_PLAN)
  const [suggestion, setSuggestion] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const flip = (set) => (id) => set((list) => (list.includes(id) ? list.filter((x) => x !== id) : [...list, id]))
  const toggle = flip(setOut)
  const toggleSkill = flip(setSkipped)
  const pickClass = (e) => {
    setAt(Number(e.target.value))
    setSkipped([])
    setOut([])
    setResponsible('')
  }
  const needsSubject = !subject && subjects.length > 1
  const ready = chosen.length > 0 && pickedSubject && !busy

  // Fechar com uma sugestão na tela é recusá-la (Radar 4.2).
  const close = () => {
    if (busy) return
    if (suggestion) discardSuggestion(suggestion).catch(() => {})
    onClose()
  }

  const submit = async () => {
    if (!ready) return
    setBusy(true)
    setError(null)
    try {
      const it = await createIntervention({
        classId: klass.id, subject: pickedSubject, period, skillCodes: codes, studentIds: chosen,
        title, notes, responsibleId: responsible, plan: formToPlan(plan), suggestionId: suggestion,
      })
      // Quem trabalha uma lista continua nela; sem onCreated, abre a intervenção.
      if (onCreated) onCreated(it)
      else navigate(href(`/radar/intervencoes/${it.id}`))
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      title={group && group.skills.length > 1 ? 'Registrar intervenção' : `Registrar intervenção · ${codes[0] ?? group.skills[0].skill_code}`}
      onClose={close}
      footer={
        <>
          <button type="button" className="btn btn--ghost" disabled={busy} onClick={close}>Cancelar</button>
          <button type="button" className="btn btn--primary" disabled={!ready} onClick={submit}>
            {busy ? <Spinner /> : null} Registrar
          </button>
        </>
      }
    >
      <div className="recovery" data-testid="intervention-dialog">
        {groups?.length > 1 && (
          <label className="recovery__field" htmlFor={`${ids}-class`}>
            <span className="recovery__label">Turma</span>
            <select id={`${ids}-class`} className="module-select" value={at} onChange={pickClass} disabled={busy}>
              {groups.map((g, i) => <option key={g.class_id} value={i}>{g.class_name} · {g.students.length} {g.students.length === 1 ? 'aluno' : 'alunos'}</option>)}
            </select>
          </label>
        )}
        {description && <p className="recovery__desc">{description}</p>}
        <p className="recovery__lead">
          Registre o que vai ser feito com estes alunos de <strong>{klass.name}</strong>. A situação de cada um hoje fica
          guardada, para comparar depois. Atividades entram na intervenção quando você gerar ou ligar.
        </p>
        {error && <Banner tone="error">{error}</Banner>}

        {group && group.skills.length > 1 && (
          <fieldset className="recovery__field">
            <legend>Habilidades ({codes.length} de {group.skills.length})</legend>
            <ul className="recovery__students">
              {group.skills.map((s) => (
                <li key={s.skill_code}>
                  <label className="module-check">
                    <input type="checkbox" checked={codes.includes(s.skill_code)} onChange={() => toggleSkill(s.skill_code)} disabled={busy} />
                    <span title={s.description}>{s.skill_code}{s.description && ` · ${skillTopic(s.description)}`}</span>
                  </label>
                </li>
              ))}
            </ul>
            {codes.length === 0 && <p className="recovery__warn">Marque pelo menos uma habilidade.</p>}
          </fieldset>
        )}

        <fieldset className="recovery__field">
          <legend>Alunos ({chosen.length} de {people.length})</legend>
          <ul className="recovery__students">
            {people.map((st) => (
              <li key={st.student_id}>
                <label className="module-check">
                  <input type="checkbox" checked={chosen.includes(st.student_id)} onChange={() => toggle(st.student_id)} disabled={busy} />
                  <span>{group ? `${st.student_name || 'Aluno sem nome'} · ${st.skills.map((s) => `${statusInfo(s.status).short.toLowerCase()} em ${s.skill_code}, ${pct(s.percent)}`).join('; ')}` : candidateLabel(st)}</span>
                </label>
              </li>
            ))}
          </ul>
          {codes.length > 0 && chosen.length === 0 && <p className="recovery__warn">Marque pelo menos um aluno.</p>}
        </fieldset>

        <div className="recovery__row">
          <label className="recovery__field" htmlFor={`${ids}-title`}>
            <span className="recovery__label">Título</span>
            <input id={`${ids}-title`} className="module-input" maxLength={120} value={title} placeholder={`Intervenção em ${codes.join(', ')}`}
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

        <details className="rd-planform">
          <summary>Montar o plano: objetivo, estratégias e como saber que deu certo (opcional)</summary>
          <PlanFields form={plan} onChange={setPlan} suggestionId={suggestion} onSuggestion={setSuggestion} disabled={busy}
            ask={{ classId: klass.id, subject: pickedSubject, period, skillCodes: codes, studentIds: chosen }} />
        </details>

        <label className="recovery__field" htmlFor={`${ids}-notes`}>
          <span className="recovery__label">Anotações</span>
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
