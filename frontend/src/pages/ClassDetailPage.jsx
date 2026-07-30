import { useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'

import { addStudent, getClass, removeStudent } from '../api/classes.js'
import { useAsync } from '../hooks/useAsync.js'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Modal, Spinner } from '../components/ui.jsx'
import { IconChevronLeft, IconPlus, IconTrash } from '../components/icons/Icons.jsx'
import './ClassesPages.css'

const TABS = [
  { id: 'overview', label: 'Visão Geral' },
  { id: 'activities', label: 'Atividades' },
  { id: 'resources', label: 'Recursos' },
  { id: 'students', label: 'Alunos' },
  { id: 'grades', label: 'Notas' },
  { id: 'ai', label: 'Uso de IA' },
  { id: 'attendance', label: 'Frequência' },
]

export default function ClassDetailPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const tab = params.get('tab') || 'students'

  const { data: klass, error, loading, reload, setData } = useAsync(
    (signal) => getClass(id, signal),
    { deps: [id] },
  )

  const [feedback, setFeedback] = useState(null)
  const [adding, setAdding] = useState(false)
  const [busy, setBusy] = useState(false)
  const [form, setForm] = useState({ name: '', email: '' })

  const setTab = (next) => {
    const p = new URLSearchParams(params)
    p.set('tab', next)
    setParams(p, { replace: true })
  }

  const submitStudent = async (e) => {
    e.preventDefault()
    setBusy(true)
    try {
      const updated = await addStudent(id, form)
      setData(updated)
      setAdding(false)
      setForm({ name: '', email: '' })
      setFeedback({ tone: 'success', text: 'Aluno adicionado.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const remove = async (studentId, name) => {
    if (!window.confirm(`Remover “${name}” desta turma?`)) return
    try {
      const updated = await removeStudent(id, studentId)
      setData(updated)
      setFeedback({ tone: 'success', text: 'Aluno removido.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  if (loading) {
    return (
      <div className="page">
        <div className="page__main">
          <section className="card" style={{ padding: 24 }}>
            <PanelLoading rows={5} label="Carregando turma" />
          </section>
        </div>
      </div>
    )
  }

  if (error || !klass) {
    return (
      <div className="page">
        <div className="page__main">
          <section className="card" style={{ padding: 24 }}>
            <PanelError error={error} onRetry={reload} />
            <div style={{ textAlign: 'center', marginTop: 12 }}>
              <Link to="/turmas" className="panel-head__link">
                Voltar para turmas
              </Link>
            </div>
          </section>
        </div>
      </div>
    )
  }

  const students = klass.students ?? []

  return (
    <div className="page">
      <div className="page__main">
        <header className="class-detail__head">
          <button
            type="button"
            className="class-detail__back"
            onClick={() => navigate('/turmas')}
            aria-label="Voltar"
          >
            <IconChevronLeft />
          </button>
          <div className="class-detail__titles">
            <p className="class-detail__eyebrow">Turma</p>
            <h1 className="class-detail__title">{klass.name}</h1>
            <p className="class-detail__meta">
              {[klass.subject, klass.grade].filter(Boolean).join(' • ') || '—'}
            </p>
          </div>
        </header>

        <nav className="class-tabs" aria-label="Seções da turma">
          {TABS.map((t) => (
            <button
              key={t.id}
              type="button"
              className={`class-tabs__item${tab === t.id ? ' class-tabs__item--on' : ''}`}
              onClick={() => setTab(t.id)}
            >
              {t.label}
            </button>
          ))}
        </nav>

        {feedback && (
          <Banner
            tone={feedback.tone}
            onClose={() => setFeedback(null)}
            autoCloseMs={feedback.tone === 'success' ? 4000 : undefined}
          >
            {feedback.text}
          </Banner>
        )}

        <section className="card class-panel">
          {tab === 'students' && (
            <>
              <header className="class-panel__head">
                <h2 className="class-panel__title">Alunos</h2>
                <button type="button" className="btn btn--primary" onClick={() => setAdding(true)}>
                  <IconPlus /> Adicionar alunos
                </button>
              </header>

              {students.length === 0 ? (
                <div className="class-empty">
                  <div className="class-empty__icon" aria-hidden="true">
                    🎓
                  </div>
                  <h3 className="class-empty__title">Traga seus alunos para a turma</h3>
                  <p className="class-empty__text">
                    Adicione alunos manualmente para organizar a turma. Depois eles poderão
                    receber recursos e avaliações.
                  </p>
                  <button
                    type="button"
                    className="btn btn--primary"
                    onClick={() => setAdding(true)}
                  >
                    <IconPlus /> Adicionar alunos
                  </button>
                </div>
              ) : (
                <ul className="student-list">
                  {students.map((s) => (
                    <li key={s.id} className="student-list__row">
                      <span className="student-list__avatar" aria-hidden="true">
                        {s.name.slice(0, 1).toUpperCase()}
                      </span>
                      <span className="student-list__info">
                        <strong>{s.name}</strong>
                        {s.email ? <span>{s.email}</span> : null}
                      </span>
                      <button
                        type="button"
                        className="student-list__remove"
                        aria-label={`Remover ${s.name}`}
                        onClick={() => remove(s.id, s.name)}
                      >
                        <IconTrash />
                      </button>
                    </li>
                  ))}
                </ul>
              )}
            </>
          )}

          {tab !== 'students' && (
            <div className="class-empty">
              <h3 className="class-empty__title">{TABS.find((t) => t.id === tab)?.label}</h3>
              <p className="class-empty__text">
                Esta seção chega em breve. Por enquanto, foque em cadastrar os alunos.
              </p>
              <button type="button" className="btn btn--ghost" onClick={() => setTab('students')}>
                Ir para Alunos
              </button>
            </div>
          )}
        </section>
      </div>

      {adding && (
        <Modal
          title="Adicionar aluno"
          onClose={() => !busy && setAdding(false)}
          footer={
            <>
              <button
                type="button"
                className="btn btn--ghost"
                disabled={busy}
                onClick={() => setAdding(false)}
              >
                Cancelar
              </button>
              <button
                type="submit"
                form="add-student-form"
                className="btn btn--primary"
                disabled={busy || !form.name.trim()}
              >
                {busy ? <Spinner /> : null}
                Adicionar
              </button>
            </>
          }
        >
          <form id="add-student-form" className="classes-form" onSubmit={submitStudent}>
            <Field label="Nome" htmlFor="student-name">
              <input
                id="student-name"
                className="input"
                value={form.name}
                onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
                placeholder="Nome completo"
                required
                autoFocus
              />
            </Field>
            <Field label="E-mail" htmlFor="student-email" hint="Opcional">
              <input
                id="student-email"
                className="input"
                type="email"
                value={form.email}
                onChange={(e) => setForm((f) => ({ ...f, email: e.target.value }))}
                placeholder="aluno@escola.com"
              />
            </Field>
          </form>
        </Modal>
      )}
    </div>
  )
}
