import { useState } from 'react'

import { assignTeacher, listSchoolTeachers, replaceTeacher, unassignTeacher } from '../api/classes.js'
import { useAsync } from '../hooks/useAsync.js'
import { subjectLabel } from '../lib/classSubjects.js'
import { useConfirm } from './Confirm.jsx'
import { Banner, Spinner } from './ui.jsx'
import './ClassTeachers.css'

/**
 * Professores e disciplinas da turma (F1-02). Todos veem quem dá cada
 * disciplina; só a administração (permissions.teachers) vincula, troca e tira.
 */
export default function ClassTeachers({ klass, onChange }) {
  const confirm = useConfirm()
  const canManage = Boolean(klass.permissions?.teachers)
  const teachers = useAsync((signal) => (canManage ? listSchoolTeachers(signal) : Promise.resolve({ items: [] })), { deps: [canManage] })
  const options = teachers.data?.items ?? []
  const [form, setForm] = useState({ subject: '', teacherId: '' })
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)

  async function run(fn, success) {
    setBusy(true)
    setFeedback(null)
    try {
      const next = await fn()
      onChange?.(next)
      setFeedback({ tone: 'success', text: success })
      return true
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
      return false
    } finally {
      setBusy(false)
    }
  }

  async function add(e) {
    e.preventDefault()
    const ok = await run(() => assignTeacher(klass.id, form), `${form.subject.trim()} vinculada à turma.`)
    if (ok) setForm({ subject: '', teacherId: '' })
  }

  async function remove(subject) {
    const yes = await confirm({
      title: `Tirar ${subjectLabel(subject)} da turma?`,
      message: 'A chamada e o fechamento desta disciplina ficam guardados e voltam se ela for vinculada de novo com o mesmo nome.',
      confirmLabel: 'Tirar disciplina',
      tone: 'danger',
    })
    if (yes) await run(() => unassignTeacher(klass.id, subject), `${subjectLabel(subject)} saiu da turma.`)
  }

  return (
    <section className="class-teachers" aria-label="Professores e disciplinas" data-testid="class-teachers">
      <h3 className="class-panel__subtitle">Professores e disciplinas</h3>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {klass.teachers.length === 0 ? (
        <p className="class-teachers__empty">Nenhum professor vinculado ainda.</p>
      ) : (
        <ul className="class-teachers__list">
          {klass.teachers.map((t) => (
            <li key={t.subject} className="class-teachers__row">
              <span className="class-teachers__subject">{subjectLabel(t.subject)}</span>
              {canManage ? (
                <select
                  className="module-select class-teachers__select"
                  aria-label={`Professor de ${subjectLabel(t.subject)}`}
                  value={t.teacher_id}
                  disabled={busy}
                  onChange={(e) => run(() => replaceTeacher(klass.id, { subject: t.subject, teacherId: e.target.value }), `Professor de ${subjectLabel(t.subject)} trocado.`)}
                >
                  {!options.some((o) => o.id === t.teacher_id) && <option value={t.teacher_id}>{t.teacher_name || 'Professor desativado'}</option>}
                  {options.map((o) => <option key={o.id} value={o.id}>{o.name}</option>)}
                </select>
              ) : (
                <span className="class-teachers__name">{t.teacher_name || '—'}</span>
              )}
              {canManage && (
                <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => remove(t.subject)}>
                  Tirar
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
      {canManage && (
        <form className="class-teachers__add" onSubmit={add}>
          <input
            className="module-input"
            aria-label="Nova disciplina"
            placeholder="Disciplina (ex.: Matemática)"
            value={form.subject}
            maxLength={120}
            onChange={(e) => setForm((f) => ({ ...f, subject: e.target.value }))}
          />
          <select
            className="module-select"
            aria-label="Professor da nova disciplina"
            value={form.teacherId}
            onChange={(e) => setForm((f) => ({ ...f, teacherId: e.target.value }))}
          >
            <option value="">Escolha o professor</option>
            {options.map((o) => <option key={o.id} value={o.id}>{o.name}</option>)}
          </select>
          <button type="submit" className="btn btn--primary" disabled={busy || !form.subject.trim() || !form.teacherId}>
            {busy ? <Spinner /> : null} Vincular
          </button>
        </form>
      )}
      {!canManage && klass.teachers.length > 1 && (
        <p className="class-teachers__hint">Os professores da turma são definidos pela administração da escola.</p>
      )}
    </section>
  )
}
