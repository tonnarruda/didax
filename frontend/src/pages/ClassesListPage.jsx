import { useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'

import { createClass, deleteClass, listClasses, listSchoolTeachers } from '../api/classes.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { CLASS_STATUS_LABEL } from '../lib/classSubjects.js'
import CoordinatorAssignments from '../components/CoordinatorAssignments.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import GradeSelect from '../components/GradeSelect.jsx'
import Pagination from '../components/Pagination.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Modal, ModalFeedback, Spinner } from '../components/ui.jsx'
import { IconChevronRight, IconClasses, IconPlus, IconTrash } from '../components/icons/Icons.jsx'
import { groupStudentClasses } from '../lib/classGroups.js'
import './ModulePages.css'
import './ClassesPages.css'
import { useConfirm } from '../components/Confirm.jsx'

export default function ClassesListPage() {
  const confirm = useConfirm()
  const navigate = useNavigate()
  const { readOnly, href, isStudent, scoped } = useRole()
  // Arquivadas ficam fora até pedir (F1-03).
  const [showArchived, setShowArchived] = useState(false)
  // Ano letivo (F1-18): vazio é o atual, que o servidor escolhe.
  const [params, setParams] = useSearchParams()
  const year = params.get('ano') ?? ''
  const setYear = (v) => {
    const next = new URLSearchParams(params)
    if (v) next.set('ano', v)
    else next.delete('ano')
    setParams(next, { replace: true })
  }
  const { data, error, loading, reload } = useAsync((signal) => listClasses(signal, { archived: showArchived, year }), { deps: [showArchived, year] })
  const currentYear = data?.current_year
  const years = data?.years ?? []
  const [feedback, setFeedback] = useState(null)
  // Erro de ação feita num modal: aparece no próprio modal, porque o banner
  // da página fica atrás do overlay.
  const [modalFeedback, setModalFeedback] = useState(null)
  const [creating, setCreating] = useState(false)
  const [busy, setBusy] = useState(false)
  const [form, setForm] = useState({ name: '', grade: '', subject: '', teacherId: '', year: '' })
  // A administração cria a turma e indica o professor (F1-04); o professor
  // que cria vira o professor dela.
  const { user } = useAuth()
  const isAdmin = user?.role === 'administrador'
  // Turmas de cada coordenador (F1-01b): só a administração.
  const [assigning, setAssigning] = useState(false)
  const teachers = useAsync((signal) => (isAdmin ? listSchoolTeachers(signal) : Promise.resolve({ items: [] })), { deps: [isAdmin] })

  const items = data?.items ?? []
  const pager = usePagination(items)

  const submitCreate = async (e) => {
    e.preventDefault()
    setBusy(true)
    setModalFeedback(null)
    try {
      const created = await createClass(form)
      setCreating(false)
      setForm({ name: '', grade: '', subject: '', teacherId: '', year: '' })
      navigate(href(`/turmas/${created.id}`))
    } catch (err) {
      setModalFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const remove = async (id, name) => {
    const ok = await confirm({
      title: 'Excluir turma?',
      message: <>A turma <strong>“{name}”</strong> será excluída. Não dá para desfazer.</>,
      confirmLabel: 'Excluir turma',
      tone: 'danger',
    })
    if (!ok) return
    try {
      await deleteClass(id)
      setFeedback({ tone: 'success', text: 'Turma excluída.' })
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  return (
    <div className={`page${isStudent ? " page--full" : ""}`}>
      <div className="page__main">
        <header className="page-head">
          <div>
            <h1 className="page-head__title">{isStudent ? (groupStudentClasses(items).length > 1 ? 'Minhas turmas' : 'Minha turma') : 'Turmas'}</h1>
            <p className="page-head__subtitle">
              {isStudent
                ? 'Sua turma e as disciplinas que você cursa.'
                : readOnly ? (scoped ? 'Consulte as suas turmas.' : 'Consulte as turmas da escola.') : 'Organize alunos e acompanhe cada turma.'}
            </p>
          </div>
          <div className="module-actions">
            {isAdmin && (
              <button type="button" className="btn btn--ghost" onClick={() => setAssigning(true)}>
                Coordenação das turmas
              </button>
            )}
            {isAdmin && (
              <Link className="btn btn--ghost" to={href('/turmas/virada')}>Virada do ano</Link>
            )}
            {!readOnly && (
              <button type="button" className="btn btn--primary" onClick={() => { setModalFeedback(null); setCreating(true) }}>
                <IconPlus /> Nova turma
              </button>
            )}
          </div>
        </header>

        {!isStudent && (
          <div className="module-toolbar classes-toolbar">
            {years.length > 1 && (
              <label className="classes-year">
                <span>Ano letivo</span>
                <select className="module-select" aria-label="Ano letivo" value={year || String(currentYear ?? '')} onChange={(e) => setYear(e.target.value === String(currentYear) ? '' : e.target.value)}>
                  {years.map((y) => <option key={y} value={y}>{y}{y === currentYear ? ' (atual)' : ''}</option>)}
                </select>
              </label>
            )}
            <label className="module-check">
              <input type="checkbox" checked={showArchived} onChange={(e) => setShowArchived(e.target.checked)} />
              Mostrar arquivadas
            </label>
          </div>
        )}

        {feedback && (
          <Banner
            tone={feedback.tone}
            onClose={() => setFeedback(null)}
          >
            {feedback.text}
          </Banner>
        )}

        {loading && (
          <section className="card" style={{ padding: 24 }}>
            <PanelLoading rows={4} label="Carregando turmas" />
          </section>
        )}

        {!loading && error && (
          <section className="card" style={{ padding: 24 }}>
            <PanelError error={error} onRetry={reload} />
          </section>
        )}

        {!loading && !error && items.length === 0 && (
          <section className="card classes-empty">
            <PanelEmpty
              message={isStudent ? 'Você ainda não está em nenhuma turma.'
                : year && Number(year) !== currentYear ? `Nenhuma turma em ${year}.`
                  : readOnly ? 'Nenhuma turma na escola ainda.' : 'Você ainda não tem turmas. Crie a primeira para começar a adicionar alunos.'}
              actionLabel={readOnly ? undefined : 'Criar turma'}
              onAction={readOnly ? undefined : () => { setModalFeedback(null); setCreating(true) }}
            />
          </section>
        )}

        {!loading && !error && items.length > 0 && isStudent && (
          <ul className="student-classes">
            {groupStudentClasses(items).map((g) => (
              <li key={g.key} className="card student-class">
                <header className="student-class__head">
                  <span className="class-card__icon student-class__icon" aria-hidden="true">
                    <IconClasses />
                  </span>
                  <div>
                    <h2 className="student-class__name">{g.name}</h2>
                    <p className="student-class__meta">
                      {[g.grade, `${g.subjects.length} ${g.subjects.length === 1 ? 'disciplina' : 'disciplinas'}`].filter(Boolean).join(' · ')}
                    </p>
                  </div>
                </header>
                <ul className="student-class__subjects">
                  {g.subjects.map((s) => (
                    <li key={s.id}>
                      <Link to={href(`/turmas/${s.id}`)} className="student-class__subject">
                        <span className="student-class__subject-name">{s.subject}</span>
                        <span className="student-class__subject-go">
                          Abrir <IconChevronRight aria-hidden="true" />
                        </span>
                      </Link>
                    </li>
                  ))}
                </ul>
              </li>
            ))}
          </ul>
        )}

        {!loading && !error && items.length > 0 && !isStudent && (
          <>
          <ul className="classes-grid">
            {pager.items.map((c) => (
              <li key={c.id} className="card class-card">
                <Link to={href(`/turmas/${c.id}`)} className="class-card__link">
                  <span className="class-card__icon" aria-hidden="true">
                    <IconClasses />
                  </span>
                  <span className="class-card__body">
                    <strong className="class-card__name">
                      {c.name}
                      {c.status && c.status !== 'active' && (
                        <span className={`badge badge--${c.status} class-card__status`}>{CLASS_STATUS_LABEL[c.status]}</span>
                      )}
                    </strong>
                    <span className="class-card__meta">
                      {[c.subject, c.grade].filter(Boolean).join(' • ') || 'Sem disciplina/série'}
                    </span>
                    <span className="class-card__count">
                      {c.students?.length ?? 0}{' '}
                      {(c.students?.length ?? 0) === 1 ? 'aluno' : 'alunos'}
                    </span>
                  </span>
                </Link>
                {!readOnly && c.permissions?.edit !== false && (
                  <button
                    type="button"
                    className="class-card__delete"
                    aria-label={`Excluir ${c.name}`}
                    onClick={() => remove(c.id, c.name)}
                  >
                    <IconTrash />
                  </button>
                )}
              </li>
            ))}
          </ul>
          <Pagination pager={pager} noun={['turma', 'turmas']} label="Paginação das turmas" />
          </>
        )}
      </div>

      {isAdmin && assigning && <CoordinatorAssignments onClose={() => setAssigning(false)} />}

      {!readOnly && creating && (
        <Modal
          title="Nova turma"
          onClose={() => !busy && setCreating(false)}
          footer={
            <>
              <button
                type="button"
                className="btn btn--ghost"
                disabled={busy}
                onClick={() => setCreating(false)}
              >
                Cancelar
              </button>
              <button
                type="submit"
                form="create-class-form"
                className="btn btn--primary"
                disabled={busy || !form.name.trim()}
              >
                {busy ? <Spinner /> : null}
                Criar
              </button>
            </>
          }
        >
          <ModalFeedback feedback={modalFeedback} onDismiss={() => setModalFeedback(null)} />
          <form id="create-class-form" className="classes-form" onSubmit={submitCreate}>
            <Field label="Nome da turma" htmlFor="class-name">
              <input
                id="class-name"
                className="input"
                value={form.name}
                onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
                placeholder="Ex.: 9º A"
                required
                autoFocus
              />
            </Field>
            <Field label="Série" htmlFor="class-grade" hint="Opcional">
              <GradeSelect id="class-grade" value={form.grade} onChange={(grade) => setForm((f) => ({ ...f, grade }))} />
            </Field>
            {currentYear && (
              <Field label="Ano letivo" htmlFor="class-year" hint="Em dezembro já dá para montar as turmas do ano seguinte">
                <select
                  id="class-year"
                  className="input"
                  value={form.year || String(currentYear)}
                  onChange={(e) => setForm((f) => ({ ...f, year: e.target.value }))}
                >
                  <option value={currentYear}>{currentYear}</option>
                  <option value={currentYear + 1}>{currentYear + 1}</option>
                </select>
              </Field>
            )}
            <Field label="Disciplina" htmlFor="class-subject" hint="Opcional">
              <input
                id="class-subject"
                className="input"
                value={form.subject}
                onChange={(e) => setForm((f) => ({ ...f, subject: e.target.value }))}
                placeholder="Ex.: Matemática"
              />
            </Field>
            {isAdmin && (
              <Field label="Professor da disciplina" htmlFor="class-teacher" hint="Opcional: dá para vincular depois, na turma">
                <select
                  id="class-teacher"
                  className="input"
                  value={form.teacherId}
                  onChange={(e) => setForm((f) => ({ ...f, teacherId: e.target.value }))}
                >
                  <option value="">Sem professor por enquanto</option>
                  {(teachers.data?.items ?? []).map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
                </select>
              </Field>
            )}
          </form>
        </Modal>
      )}
    </div>
  )
}
