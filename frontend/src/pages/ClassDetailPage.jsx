import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'

import {
  addStudent,
  getClass,
  listAttendance,
  listPeople,
  reissueAccess,
  removeStudent,
  updateClass,
  upsertAttendance,
} from '../api/classes.js'
import * as assessmentsApi from '../api/assessments.js'
import * as materialsApi from '../api/materials.js'
import * as correctionsApi from '../api/corrections.js'
import { getSummary } from '../api/reports.js'
import { useAsync } from '../hooks/useAsync.js'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Modal, Spinner } from '../components/ui.jsx'
import { IconChevronLeft, IconLink, IconPencil, IconPlus, IconTrash } from '../components/icons/Icons.jsx'
import { useRole } from '../hooks/useRole.jsx'
import ConfirmDialog from '../components/ConfirmDialog.jsx'
import InviteLink from '../components/InviteLink.jsx'
import './ClassesPages.css'
import './ModulePages.css'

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
  const tab = params.get('tab') || 'overview'
  const { readOnly, href, isStudent, isCoordinator } = useRole()
  // Aluno: sem "Uso de IA" e com a própria frequência apenas (BACKLOG P0-1).
  const visibleTabs = isStudent
    ? TABS.filter((t) => t.id !== 'ai').map((t) => (t.id === 'attendance' ? { ...t, label: 'Minha frequência' } : t))
    : TABS
  // Turma é cadastro da escola: só a coordenação edita e matricula (SPEC-017).
  const canManage = isCoordinator

  const { data: klass, error, loading, reload, setData } = useAsync(
    (signal) => getClass(id, signal),
    { deps: [id] },
  )
  const {
    data: attendance,
    error: attendanceError,
    loading: attendanceLoading,
    reload: reloadAttendance,
  } = useAsync((signal) => listAttendance(id, signal), { deps: [id] })

  const classAssessments = useAsync((signal) => assessmentsApi.list({}, signal), { deps: [id] })
  const classMaterials = useAsync((signal) => materialsApi.list({}, signal), { deps: [id] })
  const classGrades = useAsync((signal) => correctionsApi.list({ class_id: id }, signal), { deps: [id] })
  const classReport = useAsync((signal) => getSummary({ classId: id }, signal), { deps: [id] })

  const linkedAssessments = (classAssessments.data?.items ?? []).filter((item) =>
    (item.class_ids ?? []).includes(id),
  )
  const linkedMaterials = (classMaterials.data?.items ?? []).filter((item) =>
    (item.class_ids ?? []).includes(id),
  )
  const graded = classGrades.data?.items ?? []

  const [feedback, setFeedback] = useState(null)
  const [adding, setAdding] = useState(false)
  const [editing, setEditing] = useState(false)
  const [busy, setBusy] = useState(false)
  const [form, setForm] = useState({ mode: 'existing', userId: '', name: '', email: '', username: '' })
  const [classForm, setClassForm] = useState({ name: '', grade: '', subject: '', ownerId: '' })
  const [people, setPeople] = useState({ professors: null, students: null })
  const [invite, setInvite] = useState(null)
  const [toRemove, setToRemove] = useState(null)
  const [toReissue, setToReissue] = useState(null)
  const [reissued, setReissued] = useState(null)

  // Seletores da coordenação: professores (responsável) e alunos (matrícula).
  useEffect(() => {
    if (!canManage) return undefined
    const controller = new AbortController()
    Promise.all([listPeople('professor', controller.signal), listPeople('aluno', controller.signal)])
      .then(([professors, students]) => setPeople({ professors, students }))
      .catch(() => setPeople({ professors: [], students: [] }))
    return () => controller.abort()
  }, [canManage, klass?.students?.length])
  const [attendanceDate, setAttendanceDate] = useState(() => {
    const now = new Date()
    const local = new Date(now.getTime() - now.getTimezoneOffset() * 60000)
    return local.toISOString().slice(0, 10)
  })
  const [marks, setMarks] = useState({})

  useEffect(() => {
    if (!klass) return
    const saved = attendance?.items?.find((item) => item.date === attendanceDate)
    setMarks(Object.fromEntries((klass.students ?? []).map((student) => [
      student.id,
      saved?.marks?.find((mark) => mark.student_id === student.id)?.present ?? true,
    ])))
  }, [klass, attendance, attendanceDate])

  const setTab = (next) => {
    const p = new URLSearchParams(params)
    p.set('tab', next)
    setParams(p, { replace: true })
  }

  const submitStudent = async (e) => {
    e.preventDefault()
    setBusy(true)
    try {
      const payload = form.mode === 'existing'
        ? { userId: form.userId }
        : { name: form.name.trim(), email: form.email.trim(), username: form.username.trim() }
      const updated = await addStudent(id, payload)
      const { invite: created, ...klassData } = updated
      setData(klassData)
      setForm({ mode: form.mode, userId: '', name: '', email: '', username: '' })
      if (created) {
        // Aluno novo: o link aparece no modal, uma única vez.
        setInvite(created)
      } else {
        setAdding(false)
        setFeedback({ tone: 'success', text: 'Aluno matriculado.' })
      }
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  // Abre sempre em "aluno já cadastrado": é o caso comum durante o ano.
  const openEnroll = () => {
    setInvite(null)
    setForm({ mode: 'existing', userId: '', name: '', email: '', username: '' })
    setAdding(true)
  }

  // BACKLOG P2-4: a escola gera o link de acesso do aluno que esqueceu a senha.
  const confirmReissue = async () => {
    setBusy(true)
    try {
      const link = await reissueAccess(toReissue.id)
      setReissued(link)
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
      setToReissue(null)
    }
  }

  const confirmRemove = async () => {
    setBusy(true)
    try {
      const updated = await removeStudent(id, toRemove.id)
      setData(updated)
      setFeedback({ tone: 'success', text: 'Aluno removido da turma. A conta dele continua ativa.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
      setToRemove(null)
    }
  }

  const submitClass = async (e) => {
    e.preventDefault()
    setBusy(true)
    try {
      const updated = await updateClass(id, {
        name: classForm.name,
        grade: classForm.grade,
        subject: classForm.subject,
        owner_id: classForm.ownerId,
      })
      setData(updated)
      setEditing(false)
      setFeedback({ tone: 'success', text: 'Turma atualizada.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const saveAttendance = async () => {
    setBusy(true)
    try {
      await upsertAttendance(id, {
        date: attendanceDate,
        marks: (klass.students ?? []).map((student) => ({
          student_id: student.id,
          present: marks[student.id] ?? true,
        })),
      })
      await reloadAttendance()
      setFeedback({ tone: 'success', text: 'Frequência salva.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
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
              <Link to={href('/turmas')} className="panel-head__link">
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
            onClick={() => navigate(href('/turmas'))}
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
          {canManage && (
            <button
              type="button"
              className="btn btn--ghost"
              onClick={() => {
                setClassForm({ name: klass.name, grade: klass.grade ?? '', subject: klass.subject ?? '', ownerId: klass.owner_id ?? '' })
                setEditing(true)
              }}
            >
              <IconPencil /> Editar turma
            </button>
          )}
        </header>

        <nav className="class-tabs" aria-label="Seções da turma">
          {visibleTabs.map((t) => (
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
          {tab === 'overview' && (
            <>
              <header className="class-panel__head">
                <h2 className="class-panel__title">Visão Geral</h2>
              </header>
              <div className="class-overview">
                <div className="class-overview__stat">
                  <strong>{students.length}</strong>
                  <span>{students.length === 1 ? 'aluno cadastrado' : 'alunos cadastrados'}</span>
                </div>
                <div className="module-actions">
                  <button type="button" className="btn btn--ghost" onClick={() => setTab('students')}>
                    Ver alunos
                  </button>
                  <Link className="btn btn--ghost" to={href('/avaliacoes')}>
                    Ver avaliações
                  </Link>
                  <Link className="btn btn--ghost" to={href('/planos')}>
                    Ver planos
                  </Link>
                </div>
              </div>
            </>
          )}

          {tab === 'students' && (
            <>
              <header className="class-panel__head">
                <h2 className="class-panel__title">Alunos</h2>
                {canManage && (
                  <button type="button" className="btn btn--primary" onClick={openEnroll}>
                    <IconPlus /> Matricular aluno
                  </button>
                )}
              </header>

              {students.length === 0 ? (
                <div className="class-empty">
                  <div className="class-empty__icon" aria-hidden="true">
                    🎓
                  </div>
                  <h3 className="class-empty__title">Nenhum aluno nesta turma</h3>
                  {canManage ? (
                    <>
                      <p className="class-empty__text">
                        Matricule alunos já cadastrados ou crie um aluno novo: ele recebe login e um link para criar a senha.
                      </p>
                      <button
                        type="button"
                        className="btn btn--primary"
                        onClick={openEnroll}
                      >
                        <IconPlus /> Matricular aluno
                      </button>
                    </>
                  ) : (
                    !isStudent && (
                      <p className="class-empty__text">A matrícula de alunos é feita pela coordenação da escola.</p>
                    )
                  )}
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
                        {s.email && !isStudent ? <span>{s.email}</span> : null}
                      </span>
                      {canManage && (
                        <span className="student-list__actions">
                          <span className="ui-tip" data-tip="Gerar link de acesso">
                            <button
                              type="button"
                              className="student-list__action"
                              aria-label={`Gerar link de acesso para ${s.name}`}
                              onClick={() => setToReissue(s)}
                            >
                              <IconLink />
                            </button>
                          </span>
                          <span className="ui-tip" data-tip="Remover da turma">
                            <button
                              type="button"
                              className="student-list__remove"
                              aria-label={`Remover ${s.name}`}
                              onClick={() => setToRemove(s)}
                            >
                              <IconTrash />
                            </button>
                          </span>
                        </span>
                      )}
                    </li>
                  ))}
                </ul>
              )}
            </>
          )}

          {tab === 'attendance' && isStudent && (
            <>
              <header className="class-panel__head">
                <h2 className="class-panel__title">Minha frequência</h2>
              </header>
              {attendanceLoading && <PanelLoading rows={2} />}
              {!attendanceLoading && attendanceError && <PanelError error={attendanceError} onRetry={reloadAttendance} />}
              {!attendanceLoading && !attendanceError && (() => {
                // A API devolve ao aluno só a marcação dele em cada chamada.
                const sessions = attendance?.items ?? []
                const absences = sessions.filter((session) => session.marks[0] && !session.marks[0].present).length
                return (
                  <>
                    <p className="class-empty__text" data-testid="my-attendance-summary">
                      {sessions.length === 0
                        ? 'Nenhuma chamada registrada ainda.'
                        : `${sessions.length - absences} presença(s) e ${absences} falta(s) em ${sessions.length} aula(s).`}
                    </p>
                    <ul className="attendance-history">
                      {sessions.map((session) => (
                        <li key={session.id}>
                          <strong>{new Date(`${session.date}T12:00:00`).toLocaleDateString('pt-BR')}</strong>
                          <span>{session.marks[0]?.present ? 'Presente' : 'Falta'}</span>
                        </li>
                      ))}
                    </ul>
                  </>
                )
              })()}
            </>
          )}

          {tab === 'attendance' && !isStudent && (
            <>
              <header className="class-panel__head">
                <h2 className="class-panel__title">Frequência</h2>
                <div className="module-actions">
                  <input
                    type="date"
                    className="module-input"
                    value={attendanceDate}
                    onChange={(e) => setAttendanceDate(e.target.value)}
                    disabled={readOnly}
                  />
                  {!readOnly && (
                    <button
                      type="button"
                      className="btn btn--primary"
                      disabled={busy || students.length === 0}
                      onClick={saveAttendance}
                    >
                      {busy ? <Spinner /> : null} Salvar chamada
                    </button>
                  )}
                </div>
              </header>
              {students.length === 0 ? (
                <div className="class-empty">
                  <p className="class-empty__text">{readOnly ? 'Nenhum aluno nesta turma.' : 'Adicione alunos antes de registrar frequência.'}</p>
                </div>
              ) : (
                <ul className="attendance-list">
                  {students.map((student) => (
                    <li key={student.id} className="attendance-list__row">
                      <span>{student.name}</span>
                      <label className="module-check">
                        <input
                          type="checkbox"
                          checked={marks[student.id] ?? true}
                          onChange={(e) => setMarks((value) => ({ ...value, [student.id]: e.target.checked }))}
                          disabled={readOnly}
                        />
                        Presente
                      </label>
                    </li>
                  ))}
                </ul>
              )}
              <h3 className="class-panel__subtitle">Histórico</h3>
              {attendanceLoading && <PanelLoading rows={2} />}
              {!attendanceLoading && attendanceError && <PanelError error={attendanceError} onRetry={reloadAttendance} />}
              {!attendanceLoading && !attendanceError && (
                <ul className="attendance-history">
                  {(attendance?.items ?? []).map((session) => {
                    const present = session.marks.filter((mark) => mark.present).length
                    return <li key={session.id}><strong>{new Date(`${session.date}T12:00:00`).toLocaleDateString('pt-BR')}</strong><span>{present} de {session.marks.length} presentes</span></li>
                  })}
                  {(attendance?.items ?? []).length === 0 && <li>Nenhuma chamada registrada.</li>}
                </ul>
              )}
            </>
          )}

          {!['overview', 'students', 'attendance'].includes(tab) && tab === 'activities' && (
            <>
              <header className="class-panel__head">
                <h2 className="class-panel__title">Atividades</h2>
                {!readOnly && (
                  <Link className="btn btn--primary" to={href('/avaliacoes')}>
                    <IconPlus /> Nova avaliação
                  </Link>
                )}
              </header>
              {classAssessments.loading && <PanelLoading rows={3} />}
              {classAssessments.error && <PanelError error={classAssessments.error} onRetry={classAssessments.reload} />}
              {!classAssessments.loading && !classAssessments.error && linkedAssessments.length === 0 && (
                <PanelEmpty
                  message="Nenhuma avaliação vinculada a esta turma."
                  actionLabel={readOnly ? undefined : 'Criar avaliação'}
                  onAction={readOnly ? undefined : () => navigate(href('/avaliacoes'))}
                />
              )}
              {!classAssessments.loading && linkedAssessments.length > 0 && (
                <ul className="module-list">
                  {linkedAssessments.map((item) => (
                    <li key={item.id} className="module-list__row">
                      <Link to={href(`/avaliacoes/${item.id}`)} className="module-list__main">
                        <span>
                          <strong>{item.title}</strong>
                          <span className="module-list__meta">{item.status}{item.subject ? ` • ${item.subject}` : ''}</span>
                        </span>
                      </Link>
                    </li>
                  ))}
                </ul>
              )}
            </>
          )}

          {tab === 'resources' && (
            <>
              <header className="class-panel__head">
                <h2 className="class-panel__title">Recursos</h2>
                {!readOnly && (
                  <Link className="btn btn--primary" to={href('/materiais')}>
                    <IconPlus /> Novo material
                  </Link>
                )}
              </header>
              {classMaterials.loading && <PanelLoading rows={3} />}
              {classMaterials.error && <PanelError error={classMaterials.error} onRetry={classMaterials.reload} />}
              {!classMaterials.loading && !classMaterials.error && linkedMaterials.length === 0 && (
                <PanelEmpty
                  message="Nenhum material vinculado a esta turma."
                  actionLabel={readOnly ? undefined : 'Criar material'}
                  onAction={readOnly ? undefined : () => navigate(href('/materiais'))}
                />
              )}
              {!classMaterials.loading && linkedMaterials.length > 0 && (
                <ul className="module-list">
                  {linkedMaterials.map((item) => (
                    <li key={item.id} className="module-list__row">
                      <Link to={href(`/materiais/${item.id}`)} className="module-list__main">
                        <span>
                          <strong>{item.title}</strong>
                          <span className="module-list__meta">{item.type}{item.subject ? ` • ${item.subject}` : ''}</span>
                        </span>
                      </Link>
                    </li>
                  ))}
                </ul>
              )}
            </>
          )}

          {tab === 'grades' && (
            <>
              <header className="class-panel__head">
                <h2 className="class-panel__title">Notas</h2>
                <Link className="btn btn--ghost" to={href('/correcoes')}>Ir para Correções</Link>
              </header>
              {classGrades.loading && <PanelLoading rows={3} />}
              {classGrades.error && <PanelError error={classGrades.error} onRetry={classGrades.reload} />}
              {!classGrades.loading && !classGrades.error && graded.length === 0 && (
                <PanelEmpty message="Ainda não há notas lançadas para esta turma." />
              )}
              {!classGrades.loading && graded.length > 0 && (
                <ul className="module-list">
                  {graded.map((item) => (
                    <li key={item.id} className="module-list__row">
                      <span>
                        <strong>{item.student_name}</strong>
                        <span className="module-list__meta">
                          {item.status === 'graded' && item.score != null
                            ? `Nota ${Number(item.score).toFixed(1)}`
                            : 'Pendente'}
                        </span>
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </>
          )}

          {tab === 'ai' && (
            <>
              <header className="class-panel__head">
                <h2 className="class-panel__title">Uso de IA</h2>
                <Link className="btn btn--ghost" to={href('/relatorios')}>Ver relatórios</Link>
              </header>
              {classReport.loading && <PanelLoading rows={2} />}
              {classReport.error && <PanelError error={classReport.error} onRetry={classReport.reload} />}
              {!classReport.loading && !classReport.error && (
                <div className="class-overview">
                  <div className="class-overview__stat">
                    <strong>{classReport.data?.avg_score == null ? '—' : Number(classReport.data.avg_score).toFixed(1)}</strong>
                    <span>média atual da turma</span>
                  </div>
                  <p className="class-empty__text">
                    Gerações de plano, avaliação e materiais aparecem nos módulos correspondentes.
                  </p>
                </div>
              )}
            </>
          )}
        </section>
      </div>

      {canManage && editing && (
        <Modal
          title="Editar turma"
          onClose={() => !busy && setEditing(false)}
          footer={
            <>
              <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => setEditing(false)}>
                Cancelar
              </button>
              <button type="submit" form="edit-class-form" className="btn btn--primary" disabled={busy || !classForm.name.trim()}>
                {busy ? <Spinner /> : null} Salvar
              </button>
            </>
          }
        >
          <form id="edit-class-form" className="classes-form" onSubmit={submitClass}>
            <Field label="Nome da turma" htmlFor="edit-class-name">
              <input id="edit-class-name" className="input" value={classForm.name} onChange={(e) => setClassForm((value) => ({ ...value, name: e.target.value }))} required />
            </Field>
            <Field label="Professor responsável" htmlFor="edit-class-owner">
              <select id="edit-class-owner" className="select" value={classForm.ownerId} onChange={(e) => setClassForm((value) => ({ ...value, ownerId: e.target.value }))}>
                {(people.professors ?? []).map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.name}
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Série" htmlFor="edit-class-grade">
              <input id="edit-class-grade" className="input" value={classForm.grade} onChange={(e) => setClassForm((value) => ({ ...value, grade: e.target.value }))} />
            </Field>
            <Field label="Disciplina" htmlFor="edit-class-subject">
              <input id="edit-class-subject" className="input" value={classForm.subject} onChange={(e) => setClassForm((value) => ({ ...value, subject: e.target.value }))} />
            </Field>
          </form>
        </Modal>
      )}

      {canManage && adding && (
        <Modal
          title="Matricular aluno"
          onClose={() => !busy && setAdding(false)}
          footer={
            invite ? (
              <button type="button" className="btn btn--primary" onClick={() => { setInvite(null); setAdding(false) }}>
                Concluir
              </button>
            ) : (
              <>
                <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => setAdding(false)}>
                  Cancelar
                </button>
                <button
                  type="submit"
                  form="add-student-form"
                  className="btn btn--primary"
                  disabled={busy || (form.mode === 'existing' ? !form.userId : !form.name.trim())}
                >
                  {busy ? <Spinner /> : null}
                  {form.mode === 'existing' ? 'Matricular' : 'Criar aluno e gerar convite'}
                </button>
              </>
            )
          }
        >
          {invite ? (
            <InviteLink invite={invite} />
          ) : (
            <form id="add-student-form" className="classes-form" onSubmit={submitStudent}>
              <div className="student-mode" role="group" aria-label="Tipo de matrícula">
                <button type="button" className="student-mode__opt" aria-pressed={form.mode === 'existing'} onClick={() => setForm((f) => ({ ...f, mode: 'existing' }))}>
                  Aluno já cadastrado
                </button>
                <button type="button" className="student-mode__opt" aria-pressed={form.mode === 'new'} onClick={() => setForm((f) => ({ ...f, mode: 'new' }))}>
                  Novo aluno
                </button>
              </div>
              {form.mode === 'existing' ? (
                <Field label="Aluno" htmlFor="student-existing" hint="Alunos da escola que ainda não estão nesta turma">
                  <select
                    id="student-existing"
                    className="select"
                    value={form.userId}
                    onChange={(e) => setForm((f) => ({ ...f, userId: e.target.value }))}
                  >
                    <option value="">{people.students === null ? 'Carregando…' : 'Selecione'}</option>
                    {(people.students ?? [])
                      .filter((p) => !new Set((klass?.students ?? []).map((st) => st.id)).has(p.id))
                      .map((p) => (
                        <option key={p.id} value={p.id}>
                          {p.name} ({p.login})
                        </option>
                      ))}
                  </select>
                </Field>
              ) : (
                <>
                  <Field label="Nome" htmlFor="student-name">
                    <input
                      id="student-name"
                      className="input"
                      value={form.name}
                      onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
                      placeholder="Nome completo"
                      autoFocus
                    />
                  </Field>
                  <Field label="E-mail" htmlFor="student-email" hint="Opcional (pode ser o do responsável)">
                    <input
                      id="student-email"
                      className="input"
                      type="email"
                      value={form.email}
                      onChange={(e) => setForm((f) => ({ ...f, email: e.target.value }))}
                      placeholder="aluno@escola.com"
                    />
                  </Field>
                  <Field label="Usuário" htmlFor="student-username" hint="Opcional. Sem e-mail nem usuário, o sistema gera um pelo nome e turma.">
                    <input
                      id="student-username"
                      className="input"
                      value={form.username}
                      onChange={(e) => setForm((f) => ({ ...f, username: e.target.value.toLowerCase() }))}
                    />
                  </Field>
                </>
              )}
            </form>
          )}
        </Modal>
      )}

      {toReissue && (
        <ConfirmDialog
          title="Gerar link de acesso"
          message={`Gerar um link novo para “${toReissue.name}” criar outra senha? A senha atual continua valendo até o link ser usado; depois, os aparelhos conectados saem da conta.`}
          confirmLabel="Gerar link"
          busy={busy}
          onConfirm={confirmReissue}
          onCancel={() => setToReissue(null)}
        />
      )}

      {reissued && (
        <Modal
          title="Link de acesso"
          onClose={() => setReissued(null)}
          footer={
            <button type="button" className="btn btn--primary" onClick={() => setReissued(null)}>
              Fechar
            </button>
          }
        >
          <InviteLink
            invite={reissued}
            title={
              <>
                Link novo para <strong>{reissued.name}</strong>.
              </>
            }
          />
        </Modal>
      )}

      {toRemove && (
        <ConfirmDialog
          title="Remover da turma"
          message={`Remover “${toRemove.name}” desta turma? A conta do aluno continua ativa e ele pode ser matriculado em outra turma.`}
          confirmLabel="Remover"
          danger
          busy={busy}
          onConfirm={confirmRemove}
          onCancel={() => setToRemove(null)}
        />
      )}
    </div>
  )
}
