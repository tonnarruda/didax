import { useEffect, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { Tabs } from '../components/Tabs.jsx'
import { IconPencil, IconPlus } from '../components/icons/Icons.jsx'
import { Banner, Field, Loading, Menu, Modal } from '../components/ui.jsx'
import { canManageStudents, canOrganize, canTakeAttendance, canWriteObservation, classDetailTabs, classStatusLabel, inviteUrl } from '../lib/campus.js'

function canSeeGradebook(role, support) {
  return support || ['professor', 'coordenador', 'diretor', 'administrador'].includes(role)
}

export default function ClassDetailPage({ role, support, modules = [] }) {
  const { id } = useParams()
  const [params, setParams] = useSearchParams()
  const [klass, setKlass] = useState(null)
  const [students, setStudents] = useState([])
  const [teachers, setTeachers] = useState([])
  const [book, setBook] = useState(null)
  const [notes, setNotes] = useState([])
  const [marks, setMarks] = useState({})
  const [assessments, setAssessments] = useState([])
  const [materials, setMaterials] = useState([])
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [name, setName] = useState('')
  const [grade, setGrade] = useState('')
  const [teacherId, setTeacherId] = useState('')
  const [subject, setSubject] = useState('Língua Portuguesa')
  const [studentId, setStudentId] = useState('')
  const [noteStudentId, setNoteStudentId] = useState('')
  const [date, setDate] = useState('2026-03-02')
  const [observation, setObservation] = useState('')
  const [reason, setReason] = useState('')
  const [editing, setEditing] = useState(false)
  const organize = canOrganize(role, support)
  const manageStudents = canManageStudents(role, support)
  const attendance = canTakeAttendance(role, support)
  const writeNote = canWriteObservation(role, support)
  const gradebook = canSeeGradebook(role, support)
  const student = role === 'aluno' && !support
  const tabs = classDetailTabs(student ? 'aluno' : role, modules)
  const tab = tabs.some((item) => item.id === params.get('aba')) ? params.get('aba') : 'overview'

  useEffect(() => {
    let cancelled = false
    async function load() {
      try {
        const data = await request(`/v1/classes/${id}`)
        if (cancelled) return
        setKlass(data)
        setName(data.name)
        setGrade(data.grade ?? '')
        if (manageStudents) {
          const roster = await request('/v1/school/students')
          if (!cancelled) setStudents(roster.items ?? [])
        }
        if (organize) {
          const list = await request('/v1/school/teachers')
          if (!cancelled) setTeachers(list.items ?? [])
        }
        if (gradebook) {
          const diary = await request(`/v1/classes/${id}/gradebook?period_id=2026-1&subject=${encodeURIComponent(subject)}`)
          if (cancelled) return
          setBook(diary)
          const next = {}
          for (const item of diary.students ?? []) next[item.student_id] = true
          setMarks(next)
        }
        const examData = await request('/v1/assessments').catch(() => ({ items: [] }))
        if (!cancelled) setAssessments((examData.items ?? []).filter((item) => (item.class_ids ?? []).includes(id)))
        if (modules.includes('gestao')) {
          const matData = await request('/v1/materials').catch(() => ({ items: [] }))
          if (!cancelled) setMaterials((matData.items ?? []).filter((item) => (item.class_ids ?? []).includes(id)))
        }
        setError('')
      } catch (err) {
        if (!cancelled) setError(err.message)
      }
    }
    load()
    return () => { cancelled = true }
  }, [id, manageStudents, organize, gradebook, subject, modules])

  async function reload() {
    const data = await request(`/v1/classes/${id}`)
    setKlass(data)
    setName(data.name)
    setGrade(data.grade ?? '')
    if (gradebook) {
      const diary = await request(`/v1/classes/${id}/gradebook?period_id=2026-1&subject=${encodeURIComponent(subject)}`)
      setBook(diary)
    }
  }

  async function saveClass(event) {
    event.preventDefault()
    try {
      await request(`/v1/classes/${id}`, { method: 'PATCH', body: { name, grade } })
      setEditing(false)
      await reload()
    } catch (err) {
      setError(err.message)
    }
  }

  async function closeClass() {
    try {
      await request(`/v1/classes/${id}/status`, { method: 'PUT', body: { status: 'ended' } })
      await reload()
    } catch (err) {
      setError(err.message)
    }
  }

  async function assign(event) {
    event.preventDefault()
    try {
      await request(`/v1/classes/${id}/teachers`, { method: 'POST', body: { teacher_id: teacherId, subject } })
      await reload()
    } catch (err) {
      setError(err.message)
    }
  }

  async function enroll(event) {
    event.preventDefault()
    try {
      await request(`/v1/classes/${id}/enrollments`, { method: 'POST', body: { student_ids: [studentId] } })
      await reload()
    } catch (err) {
      setError(err.message)
    }
  }

  async function inviteClass() {
    try {
      const data = await request(`/v1/classes/${id}/students/access`, { method: 'POST', body: {} })
      const first = data.invites?.[0]
      setNotice(first ? `Convite: ${inviteUrl(first.link)}` : 'Nenhum aluno para convidar.')
    } catch (err) {
      setError(err.message)
    }
  }

  async function saveAttendance(event) {
    event.preventDefault()
    try {
      const bodyMarks = (book?.students ?? []).map((item) => ({
        student_id: item.student_id,
        present: marks[item.student_id] !== false,
      }))
      await request(`/v1/classes/${id}/attendance`, { method: 'PUT', body: { date, subject, marks: bodyMarks } })
      setNotice('Chamada salva.')
      await reload()
    } catch (err) {
      setError(err.message)
    }
  }

  async function closeBook() {
    try {
      await request(`/v1/classes/${id}/gradebook/close`, { method: 'POST', body: { period_id: '2026-1', subject } })
      await reload()
    } catch (err) {
      setError(err.message)
    }
  }

  async function reopenBook(event) {
    event.preventDefault()
    try {
      await request(`/v1/classes/${id}/gradebook/reopen`, { method: 'POST', body: { period_id: '2026-1', subject, reason } })
      await reload()
    } catch (err) {
      setError(err.message)
    }
  }

  async function addNote(event) {
    event.preventDefault()
    try {
      await request(`/v1/classes/${id}/students/${noteStudentId}/observations`, { method: 'POST', body: { text: observation } })
      const list = await request(`/v1/classes/${id}/students/${noteStudentId}/observations`)
      setNotes(list.items ?? [])
      setObservation('')
    } catch (err) {
      setError(err.message)
    }
  }

  if (!klass && !error) return <Loading />
  if (!klass) return <Banner tone="error">{error}</Banner>
  const rows = book?.students ?? []
  const subjects = [...new Set((klass.teachers ?? []).map((item) => item.subject).filter(Boolean))]
  const classMenu = organize && klass.status === 'active' ? [{ label: 'Encerrar turma', onSelect: closeClass }] : []

  return (
    <div className="pe ct ct-detail">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to="/turmas">{student ? 'Minhas turmas' : 'Turmas'}</Link> / <span className="pe-crumbs__here">{klass.name}</span>
      </nav>
      <header className="pe-head">
        <div className="pe-head__main">
          <h1 className="ct-detail__title">{klass.name}</h1>
          <div className="pe-head__meta">
            <span>{[subjects.join(', '), klass.grade].filter(Boolean).join(' · ') || 'Sem disciplina e série'}</span>
            {klass.status && klass.status !== 'active' ? <span className="pe-tag pe-tag--neutral">{classStatusLabel(klass.status)}</span> : null}
          </div>
        </div>
        {!student && (organize || classMenu.length > 0) ? (
          <div className="pe-head__actions">
            {organize ? (
              <button type="button" className="pe-btn pe-btn--secondary" onClick={() => setEditing(true)}>
                <IconPencil /> Editar turma
              </button>
            ) : null}
            {classMenu.length > 0 ? <Menu label="Mais ações da turma" items={classMenu} /> : null}
          </div>
        ) : null}
      </header>
      {error ? <Banner tone="error">{error}</Banner> : null}
      {notice ? <Banner tone="info">{notice}</Banner> : null}

      <Tabs
        tabs={tabs}
        active={tab}
        onChange={(next) => setParams(next === 'overview' ? {} : { aba: next }, { replace: true })}
        idPrefix="turma"
        label="Seções da turma"
        panels={false}
        className="pe-tabs ct-tabs"
      />

      <section className="pe-card class-panel">
        {tab === 'overview' ? (
          <>
            <header className="class-panel__head">
              <h2 className="class-panel__title">Visão Geral</h2>
            </header>
            <div className="class-overview">
              <div className="class-overview__stat">
                <strong>{rows.length}</strong>
                <span>{rows.length === 1 ? 'aluno matriculado' : 'alunos matriculados'}</span>
              </div>
              <div className="module-actions">
                {!student ? <button type="button" className="btn btn--ghost" onClick={() => setParams({ aba: 'students' }, { replace: true })}>Ver alunos</button> : null}
                <Link className="btn btn--ghost" to="/avaliacoes">Ver avaliações</Link>
                {!student ? <Link className="btn btn--ghost" to="/planos">Ver planos</Link> : null}
              </div>
            </div>
            {!student ? (
              <div className="class-teachers">
                <h3>Professores e disciplinas</h3>
                {(klass.teachers ?? []).length === 0 ? <p>Nenhum professor nesta turma.</p> : (
                  <ul className="student-list">
                    {(klass.teachers ?? []).map((item, index) => (
                      <li key={`${item.teacher_id}-${index}`} className="student-list__row">
                        <span className="student-list__info"><strong>{item.subject}</strong></span>
                      </li>
                    ))}
                  </ul>
                )}
                {organize ? (
                  <form onSubmit={assign}>
                    <label className="field" htmlFor="teacher-id">
                      <span>Professor</span>
                      <select id="teacher-id" value={teacherId} onChange={(e) => setTeacherId(e.target.value)} required>
                        <option value="">Escolha o professor</option>
                        {teachers.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
                      </select>
                    </label>
                    <Field id="subject" label="Disciplina" value={subject} onChange={(e) => setSubject(e.target.value)} required />
                    <button type="submit" className="pe-btn pe-btn--primary">Vincular professor</button>
                  </form>
                ) : null}
              </div>
            ) : null}
          </>
        ) : null}

        {tab === 'activities' ? (
          <>
            <header className="class-panel__head"><h2 className="class-panel__title">Atividades</h2></header>
            {assessments.length === 0 ? <p>Nenhuma avaliação desta turma ainda.</p> : (
              <ul className="student-list">
                {assessments.map((item) => (
                  <li key={item.id} className="student-list__row">
                    <span className="student-list__info">
                      <Link to={`/avaliacoes/${item.id}`}><strong>{item.title}</strong></Link>
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </>
        ) : null}

        {tab === 'resources' ? (
          <>
            <header className="class-panel__head"><h2 className="class-panel__title">Recursos</h2></header>
            {materials.length === 0 ? <p>Nenhum material publicado nesta turma.</p> : (
              <ul className="student-list">
                {materials.map((item) => (
                  <li key={item.id} className="student-list__row">
                    <span className="student-list__info">
                      <Link to={`/materiais/${item.id}`}><strong>{item.title}</strong></Link>
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </>
        ) : null}

        {tab === 'students' ? (
          <>
            <header className="class-panel__head">
              <h2 className="class-panel__title">Alunos</h2>
              {manageStudents ? (
                <div className="module-actions">
                  <button type="button" className="btn btn--ghost" onClick={inviteClass}>Convidar turma</button>
                </div>
              ) : null}
            </header>
            {rows.length === 0 ? (
              <div className="class-empty">
                <h3 className="class-empty__title">{manageStudents ? 'Matricule os alunos desta turma' : 'Nenhum aluno matriculado'}</h3>
                <p className="class-empty__text">{manageStudents ? 'Escolha o aluno do cadastro da escola.' : 'A coordenação ainda não matriculou os alunos desta turma.'}</p>
              </div>
            ) : (
              <ul className="student-list">
                {rows.map((item) => (
                  <li key={item.student_id} className="student-list__row">
                    <span className="student-list__avatar" aria-hidden="true">{String(item.name ?? '?').slice(0, 1).toUpperCase()}</span>
                    <span className="student-list__info"><strong>{item.name}</strong></span>
                  </li>
                ))}
              </ul>
            )}
            {manageStudents ? (
              <form onSubmit={enroll}>
                <label className="field" htmlFor="student-id">
                  <span>Aluno</span>
                  <select id="student-id" value={studentId} onChange={(e) => setStudentId(e.target.value)} required>
                    <option value="">Escolha o aluno</option>
                    {students.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
                  </select>
                </label>
                <button type="submit" className="pe-btn pe-btn--primary"><IconPlus /> Adicionar alunos</button>
              </form>
            ) : null}
            {writeNote ? (
              <form onSubmit={addNote}>
                <h3>Observações do aluno</h3>
                <label className="field" htmlFor="note-student">
                  <span>Aluno</span>
                  <select id="note-student" value={noteStudentId} onChange={(e) => setNoteStudentId(e.target.value)} required>
                    <option value="">Escolha o aluno</option>
                    {rows.map((item) => <option key={item.student_id} value={item.student_id}>{item.name}</option>)}
                  </select>
                </label>
                <Field id="observation" label="Observação" value={observation} onChange={(e) => setObservation(e.target.value)} required />
                <button type="submit" className="pe-btn pe-btn--secondary">Registrar observação</button>
                <ul>{notes.map((item) => <li key={item.id}>{item.text}</li>)}</ul>
              </form>
            ) : null}
          </>
        ) : null}

        {tab === 'grades' || tab === 'boletim' ? (
          <>
            <header className="class-panel__head"><h2 className="class-panel__title">{tab === 'boletim' ? 'Boletim' : 'Notas'}</h2></header>
            {gradebook ? (
              <>
                <p>Período 1º bimestre · {book?.status === 'closed' ? 'Fechado' : 'Aberto'}</p>
                {role === 'professor' || support || role === 'administrador' ? <button type="button" className="pe-btn pe-btn--secondary" onClick={closeBook}>Fechar diário</button> : null}
                {role === 'coordenador' || support || role === 'administrador' ? (
                  <form onSubmit={reopenBook}>
                    <Field id="reopen-reason" label="Motivo da reabertura" value={reason} onChange={(e) => setReason(e.target.value)} />
                    <button type="submit" className="pe-btn pe-btn--ghost">Reabrir diário</button>
                  </form>
                ) : null}
              </>
            ) : <p>As notas aparecem quando houver avaliação corrigida.</p>}
          </>
        ) : null}

        {tab === 'desempenho' || tab === 'ai' ? (
          <>
            <header className="class-panel__head"><h2 className="class-panel__title">{tab === 'ai' ? 'Uso de IA' : 'Desempenho'}</h2></header>
            <p>{tab === 'ai' ? 'O uso de IA desta turma aparece aqui.' : 'O desempenho da turma aparece depois das primeiras avaliações.'}</p>
          </>
        ) : null}

        {tab === 'attendance' ? (
          attendance ? (
            <form onSubmit={saveAttendance}>
              <header className="class-panel__head"><h2 className="class-panel__title">Frequência</h2></header>
              <Field id="attendance-date" label="Data" type="date" value={date} onChange={(e) => setDate(e.target.value)} required />
              {rows.length === 0 ? <p>A chamada aparece quando a turma tiver aluno matriculado.</p> : (
                <ul className="student-list">
                  {rows.map((item) => (
                    <li key={item.student_id} className="student-list__row">
                      <label className="check-row" htmlFor={`present-${item.student_id}`}>
                        <input
                          id={`present-${item.student_id}`}
                          type="checkbox"
                          checked={marks[item.student_id] !== false}
                          onChange={(e) => setMarks({ ...marks, [item.student_id]: e.target.checked })}
                        />
                        <span>{item.name}</span>
                      </label>
                    </li>
                  ))}
                </ul>
              )}
              <button type="submit" className="pe-btn pe-btn--primary">Salvar chamada</button>
            </form>
          ) : <p>A frequência desta turma aparece aqui.</p>
        ) : null}
      </section>

      {editing ? (
        <Modal
          title="Editar turma"
          onClose={() => setEditing(false)}
          footer={(
            <>
              <button type="button" className="btn btn--ghost" onClick={() => setEditing(false)}>Cancelar</button>
              <button type="submit" form="edit-class-form" className="btn btn--primary">Salvar turma</button>
            </>
          )}
        >
          <form id="edit-class-form" onSubmit={saveClass}>
            <Field id="edit-name" label="Nome da turma" value={name} onChange={(e) => setName(e.target.value)} required />
            <Field id="edit-grade" label="Série" value={grade} onChange={(e) => setGrade(e.target.value)} />
          </form>
        </Modal>
      ) : null}
    </div>
  )
}
