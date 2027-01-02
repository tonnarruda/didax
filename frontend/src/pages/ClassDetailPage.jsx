import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'

import {
  deleteClass,
  getClass,
  listAttendance,
  listClasses,
  studentAccess,
  studentsAccessAll,
  updateClass,
  setClassStatus,
  upsertAttendance,
} from '../api/classes.js'
import { classRoster } from '../api/students.js'
import * as assessmentsApi from '../api/assessments.js'
import * as materialsApi from '../api/materials.js'
import * as correctionsApi from '../api/corrections.js'
import IndicatorsDashboard from '../components/IndicatorsDashboard.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Menu, Modal, ModalFeedback, Spinner, StatusBadge } from '../components/ui.jsx'
import { Button, Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { IconPencil, IconPlus } from '../components/icons/Icons.jsx'
import EnrollStudentsModal from '../components/EnrollStudentsModal.jsx'
import { EndEnrollmentModal, TransferModal } from '../components/EnrollmentActions.jsx'
import { useRole } from '../hooks/useRole.jsx'
import ClassGradebook from '../components/ClassGradebook.jsx'
import ClassTeachers from '../components/ClassTeachers.jsx'
import ClassCoordinators from '../components/ClassCoordinators.jsx'
import GradeSelect from '../components/GradeSelect.jsx'
import StudentInviteModal from '../components/StudentInviteModal.jsx'
import BulkInviteModal from '../components/BulkInviteModal.jsx'
import { accessInfo } from '../lib/studentAccess.js'
import { ownAttendance } from '../lib/classGroups.js'
import { CLASS_STATUS_LABEL, pickSubject, subjectLabel, subjectOptions } from '../lib/classSubjects.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { Module, filterByModule, hasModule } from '../lib/modules.js'
import './ClassesPages.css'
import './ModulePages.css'
import './PlanEditorPage.css'
import { assessmentKinds, scoreLabel } from '../lib/format.js'
import { classAssessmentHistory } from '../lib/classHistory.js'
import { getTerm } from '../api/terms.js'
import { WEEKDAYS, scheduleLabel } from '../lib/schedule.js'
import { useConfirm } from '../components/Confirm.jsx'
import { Tabs } from '../components/Tabs.jsx'

const MATERIAL_TYPE = { slides: 'Slides', worksheet: 'Folha de atividades', other: 'Outro' }

const TABS = [
  { id: 'overview', label: 'Visão Geral' },
  { id: 'activities', label: 'Atividades' },
  // Recursos são os materiais da turma (SPEC-022 MD-34).
  { id: 'resources', label: 'Recursos', module: Module.materiais },
  { id: 'students', label: 'Alunos', staffOnly: true },
  { id: 'grades', label: 'Notas' },
  // Boletim e frequência: Família e boletim (SPEC-022 MD-34).
  { id: 'boletim', label: 'Boletim', staffOnly: true, module: Module.familiaBoletim },
  { id: 'desempenho', label: 'Desempenho', staffOnly: true },
  { id: 'ai', label: 'Uso de IA', staffOnly: true },
  { id: 'attendance', label: 'Frequência', module: Module.familiaBoletim },
]

const kindLabel = (kind) => assessmentKinds.find((k) => k.value === kind)?.label ?? ''
// Avaliação é feminino: o statusLabel comum diz "Publicado".
const ASSESSMENT_STATUS = { draft: 'Rascunho', published: 'Publicada', archived: 'Arquivada', trashed: 'Na lixeira' }
const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

export default function ClassDetailPage() {
  const confirm = useConfirm()
  const { id } = useParams()
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const rawTab = params.get('tab') || 'overview'
  const { readOnly, href, isStudent } = useRole()
  const [invite, setInvite] = useState(null)
  const [accessBusy, setAccessBusy] = useState(null)
  const [bulk, setBulk] = useState(null)
  const { user } = useAuth()
  // Aluno não abre aba de professor nem pela URL; aba de módulo desligado
  // também não (SPEC-022).
  const tabs = filterByModule(TABS.filter((t) => !(t.staffOnly && isStudent)), user)
  const tab = tabs.some((t) => t.id === rawTab) || !TABS.some((t) => t.id === rawTab) ? rawTab : 'overview'
  const engagement = hasModule(user, Module.materiais)
  const schoolLife = hasModule(user, Module.familiaBoletim)

  const { data: klass, error, loading, reload, setData } = useAsync(
    (signal) => getClass(id, signal),
    { deps: [id] },
  )
  // A turma é da escola (SPEC-025): quem monta, matricula e arquiva vem das
  // permissões do servidor. O professor da turma só vê a lista.
  const canEnroll = Boolean(klass?.permissions?.enroll)
  const canEdit = Boolean(klass?.permissions?.edit)
  const canArchive = Boolean(klass?.permissions?.archive)
  // Lista da aba Alunos: só as matrículas ativas, com código e acesso (MT-06).
  const roster = useAsync((signal) => (isStudent ? Promise.resolve({ items: [] }) : classRoster(id, signal)), { deps: [id, isStudent] })
  // Turmas do ano, para transferir (carrega quando abre a transferência).
  const [moving, setMoving] = useState(null)
  const [ending, setEnding] = useState(null)
  const yearClasses = useAsync(
    (signal) => (moving ? listClasses(signal, { year: klass?.school_year }) : Promise.resolve(null)),
    { deps: [Boolean(moving), klass?.school_year] },
  )
  const sharedClass = (klass?.teachers?.length ?? 0) > 1
  // Turma encerrada ou arquivada: chamada só para consulta (F1-03).
  const attendanceLocked = readOnly || (klass?.status ?? 'active') !== 'active'
  const {
    data: attendance,
    error: attendanceError,
    loading: attendanceLoading,
    reload: reloadAttendance,
  } = useAsync((signal) => (schoolLife ? listAttendance(id, signal) : Promise.resolve({ items: [] })), { deps: [id, schoolLife] })

  // Só as da turma, filtradas na API (F1-05): antes vinham as da escola toda,
  // com questões e gabaritos, e o navegador descartava as outras turmas.
  const classAssessments = useAsync((signal) => assessmentsApi.list({ class_id: id }, signal), { deps: [id] })
  // Sem o Gestão a rota responde 403: nem pede (SPEC-022).
  const classMaterials = useAsync(
    (signal) => (engagement ? materialsApi.list({ class_id: id }, signal) : Promise.resolve({ items: [] })),
    { deps: [id, engagement] },
  )
  const classGrades = useAsync((signal) => correctionsApi.list({ class_id: id }, signal), { deps: [id] })

  const term = useAsync((signal) => getTerm('', signal), { deps: [] })
  const assessmentHistory = classAssessmentHistory(
    classAssessments.data?.items ?? [],
    classGrades.data?.items ?? [],
    term.data?.periods ?? [],
  )
  const linkedMaterials = classMaterials.data?.items ?? []
  const graded = classGrades.data?.items ?? []

  const [feedback, setFeedback] = useState(null)
  // Erro de ação feita num modal: aparece no próprio modal, porque o banner
  // da página fica atrás do overlay.
  const [modalFeedback, setModalFeedback] = useState(null)
  const [adding, setAdding] = useState(false)
  const [editing, setEditing] = useState(false)
  const [busy, setBusy] = useState(false)
  const [classForm, setClassForm] = useState({ name: '', grade: '', subject: '', weekdays: [], start_time: '07:30' })
  const [attendanceDate, setAttendanceDate] = useState(() => {
    const now = new Date()
    const local = new Date(now.getTime() - now.getTimezoneOffset() * 60000)
    return local.toISOString().slice(0, 10)
  })
  const [marks, setMarks] = useState({})
  // Chamada por disciplina (F1-02): o professor, a sua; a coordenação escolhe.
  const subjects = subjectOptions(klass, user)
  const [chosenSubject, setChosenSubject] = useState('')
  const attSubject = pickSubject(subjects, chosenSubject)
  const subjectSessions = (attendance?.items ?? []).filter((item) => (item.subject ?? '') === attSubject)

  useEffect(() => {
    if (!klass) return
    const saved = subjectSessions.find((item) => item.date === attendanceDate)
    setMarks(Object.fromEntries((klass.students ?? []).map((student) => [
      student.id,
      saved?.marks?.find((mark) => mark.student_id === student.id)?.present ?? true,
    ])))
    // subjectSessions deriva de attendance e attSubject, que já estão aqui.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [klass, attendance, attendanceDate, attSubject])

  const setTab = (next) => {
    const p = new URLSearchParams(params)
    p.set('tab', next)
    setParams(p, { replace: true })
  }

  const giveAccess = async (student) => {
    if (student.access === 'active') {
      const ok = await confirm({
        title: 'Redefinir a senha?',
        message: <><strong>{student.name}</strong> recebe um link novo para criar outra senha. A senha atual continua valendo até o link ser usado.</>,
        confirmLabel: 'Gerar link',
      })
      if (!ok) return
    }
    setAccessBusy(student.id)
    try {
      setInvite(await studentAccess(id, student.id))
      roster.reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setAccessBusy(null)
    }
  }

  const giveAccessAll = async (count) => {
    const ok = await confirm({
      title: `Criar acesso para ${count === 1 ? '1 aluno' : `${count} alunos`}?`,
      message: 'Cada aluno sem acesso ganha a conta e um link para criar a senha. Quem já tem acesso continua como está.',
      confirmLabel: 'Criar acessos',
    })
    if (!ok) return
    setAccessBusy('all')
    try {
      setBulk(await studentsAccessAll(id))
      roster.reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setAccessBusy(null)
    }
  }

  // Depois de matricular, transferir ou encerrar: a lista e a contagem mudam.
  const rosterChanged = (text) => {
    roster.reload()
    reload()
    if (text) setFeedback({ tone: 'success', text })
  }

  const removeClass = async () => {
    const ok = await confirm({
      title: 'Excluir turma?',
      message: <>A turma <strong>“{klass.name}”</strong> é excluída. Só dá para excluir turma sem alunos nem registros; com histórico, arquive.</>,
      confirmLabel: 'Excluir turma',
      tone: 'danger',
    })
    if (!ok) return
    try {
      await deleteClass(id)
      navigate(href('/turmas'))
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const submitClass = async (e) => {
    e.preventDefault()
    setBusy(true)
    setModalFeedback(null)
    try {
      if (classForm.start_time && !/^([01]\d|2[0-3]):[0-5]\d$/.test(classForm.start_time)) {
        setModalFeedback({ tone: 'error', text: 'Horário inválido: use HH:MM.' })
        return
      }
      // Turma com várias disciplinas: a disciplina muda pelos vínculos, não aqui.
      const { subject, ...rest } = classForm
      const updated = await updateClass(id, sharedClass ? rest : { ...rest, subject })
      setData(updated)
      setEditing(false)
      setFeedback({ tone: 'success', text: 'Turma atualizada.' })
    } catch (err) {
      setModalFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const STATUS_CONFIRM = {
    ended: { title: 'Encerrar turma?', message: 'Chamada, alunos e professores ficam só para consulta, e a turma sai dos indicadores. Notas e fechamento de período continuam. Dá para reabrir depois.', confirmLabel: 'Encerrar turma' },
    archived: { title: 'Arquivar turma?', message: 'A turma some da lista de turmas (aparece em "Mostrar arquivadas"). Continua só para consulta.', confirmLabel: 'Arquivar' },
  }
  const STATUS_DONE = { active: 'Turma reaberta.', ended: 'Turma encerrada.', archived: 'Turma arquivada.' }

  const changeStatus = async (status) => {
    const ask = STATUS_CONFIRM[status]
    if (ask && (klass.status === 'active' || status === 'archived')) {
      if (!(await confirm(ask))) return
    }
    setBusy(true)
    try {
      setData(await setClassStatus(id, status))
      setFeedback({ tone: 'success', text: STATUS_DONE[status] })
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
        subject: attSubject,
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
      <div className="pe ct">
        <p role="status" className="pe-loading">
          <Spinner /> Carregando a turma…
        </p>
      </div>
    )
  }

  if (error || !klass) {
    return (
      <div className="pe ct">
        <div className="pe-fail">
          <h1 className="pe-fail__title">Não foi possível abrir a turma</h1>
          <p className="pe-fail__text">{error?.userMessage || 'Ela pode ter sido excluída ou o link está incompleto.'}</p>
          <div className="pe-head__actions">
            <Link className="pe-btn pe-btn--secondary" to={href('/turmas')}>Voltar às turmas</Link>
            <Button onClick={reload}>Tentar de novo</Button>
          </div>
        </div>
      </div>
    )
  }

  const students = klass.students ?? []
  const enrolled = roster.data?.items ?? []
  const withoutAccess = enrolled.filter((s) => s.access === 'none').length
  const classMenu = [
    ...(klass.permissions?.status && klass.status === 'active' ? [{ label: 'Encerrar turma', disabled: busy, onSelect: () => changeStatus('ended') }] : []),
    ...(canArchive && klass.status !== 'archived' ? [{ label: 'Arquivar turma', disabled: busy, onSelect: () => changeStatus('archived') }] : []),
    ...(canArchive ? [{ label: 'Excluir turma', danger: true, disabled: busy, onSelect: removeClass }] : []),
  ]

  return (
    <div className="pe ct ct-detail">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to={href('/turmas')}>{isStudent ? 'Minhas turmas' : 'Turmas'}</Link> /{' '}
        <span className="pe-crumbs__here">{klass.name}</span>
      </nav>

      <header className="pe-head">
        <div className="pe-head__main">
          <h1 className="ct-detail__title">{klass.name}</h1>
          <div className="pe-head__meta">
            <span>
              {[klass.subject, klass.grade].filter(Boolean).join(' · ') || 'Sem disciplina e série'}
              {!isStudent && ` · Aulas: ${scheduleLabel(klass) ?? 'dias de aula não informados'}`}
            </span>
            {klass.status && klass.status !== 'active' && <Tag tone="neutral">{CLASS_STATUS_LABEL[klass.status]}</Tag>}
          </div>
        </div>
        {!isStudent && (canEdit || classMenu.length > 0) && (
          <div className="pe-head__actions">
            {canEdit && (
              <Button
                variant="secondary"
                onClick={() => {
                  setClassForm({
                    name: klass.name,
                    grade: klass.grade ?? '',
                    subject: klass.subject ?? '',
                    weekdays: klass.weekdays ?? [],
                    start_time: klass.start_time || '07:30',
                  })
                  setModalFeedback(null)
                  setEditing(true)
                }}
              >
                <IconPencil /> Editar turma
              </Button>
            )}
            {classMenu.length > 0 && <Menu label="Mais ações da turma" items={classMenu} />}
          </div>
        )}
      </header>

      {!isStudent && klass.status && klass.status !== 'active' && (
        <div className="pe-notice" role="status" data-testid="class-status">
          <span className="pe-notice__text">
            <strong>Turma {CLASS_STATUS_LABEL[klass.status].toLowerCase()}.</strong>{' '}
            Chamada, alunos e professores ficam só para consulta, e a turma não entra nos indicadores. Notas e fechamento de período continuam.
          </span>
          {klass.permissions?.status && (
            <span className="pe-notice__actions">
              <Button variant="secondary" disabled={busy} onClick={() => changeStatus('active')}>Reabrir turma</Button>
              {klass.status === 'ended' && canArchive && (
                <Button variant="secondary" disabled={busy} onClick={() => changeStatus('archived')}>Arquivar</Button>
              )}
              {klass.status === 'archived' && canArchive && (
                <Button variant="secondary" disabled={busy} onClick={() => changeStatus('ended')}>Desarquivar</Button>
              )}
            </span>
          )}
        </div>
      )}

        <Tabs tabs={tabs.map((t) => ({ id: t.id, label: t.label }))} active={tab} onChange={setTab}
          idPrefix="turma" label="Seções da turma" panels={false} className="pe-tabs ct-tabs" />

        {feedback && (
          <Banner
            tone={feedback.tone}
            onClose={() => setFeedback(null)}
          >
            {feedback.text}
          </Banner>
        )}

        <section className="pe-card class-panel">
          {tab === 'overview' && (
            <>
              <header className="class-panel__head">
                <h2 className="class-panel__title">Visão Geral</h2>
              </header>
              <div className="class-overview">
                {isStudent ? (
                  schoolLife && <div className="class-overview__stat">
                    <strong>{ownAttendance(attendance?.items, user?.id).percent ?? '—'}{ownAttendance(attendance?.items, user?.id).percent != null ? '%' : ''}</strong>
                    <span>de frequência nesta disciplina</span>
                  </div>
                ) : (
                  <div className="class-overview__stat">
                    <strong>{students.length}</strong>
                    <span>{students.length === 1 ? 'aluno matriculado' : 'alunos matriculados'}</span>
                  </div>
                )}
                <div className="module-actions">
                  {!isStudent && (
                    <button type="button" className="btn btn--ghost" onClick={() => setTab('students')}>
                      Ver alunos
                    </button>
                  )}
                  <Link className="btn btn--ghost" to={href('/avaliacoes')}>
                    Ver avaliações
                  </Link>
                  {!isStudent && (
                    <Link className="btn btn--ghost" to={href('/planos')}>
                      Ver planos
                    </Link>
                  )}
                </div>
              </div>
            </>
          )}

          {tab === 'overview' && !isStudent && <ClassTeachers klass={klass} onChange={(next) => next && setData(next)} />}
          {/* Quem coordena a turma (F1-01b): só a administração e a direção atribuem. */}
          {tab === 'overview' && ['administrador', 'diretor'].includes(user?.role) && <ClassCoordinators klass={klass} />}

          {tab === 'students' && (
            <>
              <header className="class-panel__head">
                <h2 className="class-panel__title">Alunos</h2>
                {canEnroll && (
                  <div className="module-actions">
                    {withoutAccess > 0 && (
                      <button
                        type="button"
                        className="btn btn--ghost"
                        disabled={accessBusy === 'all'}
                        onClick={() => giveAccessAll(withoutAccess)}
                      >
                        {accessBusy === 'all' ? <Spinner /> : null} Criar acesso para todos ({withoutAccess})
                      </button>
                    )}
                    <button type="button" className="btn btn--primary" onClick={() => setAdding(true)}>
                      <IconPlus /> Adicionar alunos
                    </button>
                  </div>
                )}
              </header>

              {roster.loading && <PanelLoading rows={3} />}
              {!roster.loading && roster.error && <PanelError error={roster.error} onRetry={roster.reload} />}
              {!roster.loading && !roster.error && enrolled.length === 0 && (
                <div className="class-empty">
                  <div className="class-empty__icon" aria-hidden="true">
                    🎓
                  </div>
                  <h3 className="class-empty__title">{canEnroll ? 'Matricule os alunos desta turma' : 'Nenhum aluno matriculado'}</h3>
                  <p className="class-empty__text">
                    {canEnroll
                      ? 'Busque no cadastro da escola e marque vários de uma vez, ou cadastre um aluno novo. Depois, crie o acesso de cada um.'
                      : 'A coordenação ainda não matriculou os alunos desta turma.'}
                  </p>
                  {canEnroll && (
                    <button type="button" className="btn btn--primary" onClick={() => setAdding(true)}>
                      <IconPlus /> Adicionar alunos
                    </button>
                  )}
                </div>
              )}
              {!roster.loading && !roster.error && enrolled.length > 0 && (
                <ul className="student-list">
                  {enrolled.map((s) => (
                    <li key={s.id} className="student-list__row">
                      <span className="student-list__avatar" aria-hidden="true">
                        {s.name.slice(0, 1).toUpperCase()}
                      </span>
                      <span className="student-list__info">
                        <strong>{s.name}</strong>
                        {(s.registration_code || s.email) && (
                          <span>{[s.registration_code && `Código ${s.registration_code}`, s.email].filter(Boolean).join(' · ')}</span>
                        )}
                      </span>
                      {canEnroll && (() => {
                        const info = accessInfo(s.access)
                        if (!info.label && !info.action) return null
                        return (
                          <span className="student-list__access-wrap">
                            {info.label && (
                              <span className={`student-list__access student-list__access--${info.tone}`}>{info.label}</span>
                            )}
                            {info.action && (
                              <button
                                type="button"
                                className="btn btn--ghost student-list__action"
                                disabled={accessBusy === s.id}
                                onClick={() => giveAccess(s)}
                              >
                                {accessBusy === s.id ? <Spinner /> : null} {info.action}
                              </button>
                            )}
                          </span>
                        )
                      })()}
                      {canEnroll && (
                        <Menu
                          label={`Matrícula de ${s.name}`}
                          items={[
                            { label: 'Transferir para outra turma', onSelect: () => setMoving(s) },
                            { label: 'Encerrar matrícula', danger: true, onSelect: () => setEnding(s) },
                          ]}
                        />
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
                const resumo = ownAttendance(attendance?.items, user?.id)
                const minhas = (attendance?.items ?? [])
                  .map((session) => ({ id: session.id, date: session.date, mark: session.marks.find((m) => m.student_id === user?.id) }))
                  .filter((x) => x.mark)
                  .sort((a, b) => b.date.localeCompare(a.date))
                return (
                  <>
                    <p className="class-panel__lead">
                      {resumo.total === 0
                        ? 'Nenhuma chamada registrada para você ainda.'
                        : `Presente em ${resumo.present} de ${resumo.total} aulas (${String(resumo.percent).replace('.', ',')}%).`}
                    </p>
                    <ul className="attendance-history">
                      {minhas.map((x) => (
                        <li key={x.id}>
                          <strong>{new Date(`${x.date}T12:00:00`).toLocaleDateString('pt-BR')}</strong>
                          <span className={x.mark.present ? '' : 'attendance-history__absent'}>{x.mark.present ? 'Presente' : 'Falta'}</span>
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
                  {subjects.length > 1 && (
                    <select
                      className="module-select"
                      aria-label="Disciplina da chamada"
                      value={attSubject}
                      onChange={(e) => setChosenSubject(e.target.value)}
                    >
                      {subjects.map((sub) => (
                        <option key={sub} value={sub}>{subjectLabel(sub)}</option>
                      ))}
                    </select>
                  )}
                  <input
                    type="date"
                    className="module-input"
                    value={attendanceDate}
                    onChange={(e) => setAttendanceDate(e.target.value)}
                    disabled={readOnly}
                  />
                  {!attendanceLocked && (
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
                  <p className="class-empty__text">Nenhum aluno matriculado nesta turma. A matrícula é feita pela coordenação ou pela secretaria.</p>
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
                          disabled={attendanceLocked}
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
                  {subjectSessions.map((session) => {
                    const present = session.marks.filter((mark) => mark.present).length
                    return <li key={session.id}><strong>{new Date(`${session.date}T12:00:00`).toLocaleDateString('pt-BR')}</strong><span>{present} de {session.marks.length} presentes</span></li>
                  })}
                  {subjectSessions.length === 0 && <li>Nenhuma chamada registrada{subjects.length > 1 ? ` em ${subjectLabel(attSubject)}` : ''}.</li>}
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
              {!classAssessments.loading && !classAssessments.error && assessmentHistory.length === 0 && (
                <PanelEmpty
                  message="Nenhuma avaliação vinculada a esta turma."
                  actionLabel={readOnly ? undefined : 'Criar avaliação'}
                  onAction={readOnly ? undefined : () => navigate(href('/avaliacoes'))}
                />
              )}
              {!classAssessments.loading && assessmentHistory.length > 0 && (
                <ul className="module-list" data-testid="class-assessment-history">
                  {assessmentHistory.map((item) => (
                    <li key={item.id} className="module-list__row">
                      <Link to={href(`/avaliacoes/${item.id}`)} className="module-list__main">
                        <span>
                          <strong>{item.title}</strong>
                          <span className="module-list__meta">
                            {[kindLabel(item.kind), item.periodName, ASSESSMENT_STATUS[item.status] ?? item.status]
                              .filter(Boolean)
                              .join(' · ')}
                            {item.countsForGrade === false && ' · não conta para a média'}
                          </span>
                          {/* Números da turma: o aluno só recebe os próprios envios, e a
                              "média" dele seria a própria nota. */}
                          {!isStudent && (
                            <span className="module-list__meta module-list__meta--line">
                              {item.submitted === 0
                                ? 'Nenhuma entrega'
                                : `${plural(item.submitted, 'entrega', 'entregas')} · ${plural(item.graded, 'corrigida', 'corrigidas')}` +
                                  (item.pending > 0 ? ` · ${plural(item.pending, 'pendente', 'pendentes')}` : '') +
                                  (item.average !== null ? ` · média ${scoreLabel(item.average)}` : '')}
                            </span>
                          )}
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
                  message={isStudent ? 'Nenhum material publicado para esta turma ainda.' : 'Nenhum material vinculado a esta turma.'}
                  actionLabel={readOnly ? undefined : 'Criar material'}
                  onAction={readOnly ? undefined : () => navigate(href('/materiais'))}
                />
              )}
              {!classMaterials.loading && linkedMaterials.length > 0 && (
                <>
                  {!isStudent && (
                    <p className="class-panel__hint">Os alunos da turma veem só os materiais publicados.</p>
                  )}
                  <ul className="module-list">
                    {linkedMaterials.map((item) => (
                      <li key={item.id} className="module-list__row">
                        <Link to={href(`/materiais/${item.id}`)} className="module-list__main">
                          <span>
                            <strong>{item.title}</strong>
                            <span className="module-list__meta">{MATERIAL_TYPE[item.type] ?? item.type}{item.subject ? ` • ${item.subject}` : ''}</span>
                          </span>
                        </Link>
                        {!isStudent && <StatusBadge status={item.status} />}
                      </li>
                    ))}
                  </ul>
                </>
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
                            ? `Nota ${scoreLabel(item.score)}`
                            : 'Pendente'}
                        </span>
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </>
          )}

          {tab === 'boletim' && !isStudent && <ClassGradebook classId={id} subjects={subjects} />}

          {/* Indicadores da turma (F1-08): só a equipe; o aluno não vê indicadores. */}
          {tab === 'desempenho' && !isStudent && (
            <>
              <IndicatorsDashboard variant="class" classId={id} title="Desempenho da turma" embedded />
              {engagement && (
                <p className="class-diag-link">
                  <Link to={href(`/radar/diagnostico?visao=turma&turma=${encodeURIComponent(id)}`)}>Ver o diagnóstico por habilidade BNCC da turma</Link>
                </p>
              )}
            </>
          )}

          {tab === 'ai' && (
            <>
              <header className="class-panel__head">
                <h2 className="class-panel__title">Uso de IA</h2>
                <Link className="btn btn--ghost" to={href('/relatorios')}>Ver relatórios</Link>
              </header>
              <p className="class-empty__text">
                Gerações de plano, avaliação e materiais aparecem nos módulos correspondentes. O desempenho da turma está na aba Desempenho.
              </p>
            </>
          )}
        </section>

      {canEdit && !isStudent && editing && (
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
          <ModalFeedback feedback={modalFeedback} onDismiss={() => setModalFeedback(null)} />
          <form id="edit-class-form" className="classes-form" onSubmit={submitClass}>
            <Field label="Nome da turma" htmlFor="edit-class-name">
              <input id="edit-class-name" className="input" value={classForm.name} onChange={(e) => setClassForm((value) => ({ ...value, name: e.target.value }))} required />
            </Field>
            <Field label="Série" htmlFor="edit-class-grade">
              <GradeSelect id="edit-class-grade" value={classForm.grade} onChange={(grade) => setClassForm((value) => ({ ...value, grade }))} />
            </Field>
            {!sharedClass && (
              <Field label="Disciplina" htmlFor="edit-class-subject">
                <input id="edit-class-subject" className="input" value={classForm.subject} onChange={(e) => setClassForm((value) => ({ ...value, subject: e.target.value }))} />
              </Field>
            )}
            <Field label="Dias de aula" hint="Usados para agendar as aulas geradas do plano anual">
              <div className="weekday-picker" role="group" aria-label="Dias de aula">
                {WEEKDAYS.map((d) => {
                  const on = classForm.weekdays.includes(d.value)
                  return (
                    <button
                      key={d.value}
                      type="button"
                      className={`weekday-chip${on ? ' weekday-chip--on' : ''}`}
                      aria-pressed={on}
                      title={d.long}
                      onClick={() =>
                        setClassForm((value) => ({
                          ...value,
                          weekdays: on
                            ? value.weekdays.filter((x) => x !== d.value)
                            : [...value.weekdays, d.value].sort((a, b) => a - b),
                        }))
                      }
                    >
                      {d.short}
                    </button>
                  )
                })}
              </div>
            </Field>
            <Field label="Início da aula" htmlFor="edit-class-start">
              <input id="edit-class-start" className="input" type="time" value={classForm.start_time} onChange={(e) => setClassForm((value) => ({ ...value, start_time: e.target.value }))} />
            </Field>
          </form>
        </Modal>
      )}

      {invite && <StudentInviteModal invite={invite} onClose={() => setInvite(null)} />}
      {bulk && <BulkInviteModal result={bulk} className={klass?.name} onClose={() => setBulk(null)} />}

      {canEnroll && adding && (
        <EnrollStudentsModal
          klass={klass}
          onClose={() => setAdding(false)}
          onDone={(summary) => {
            rosterChanged(null)
            if (summary) {
              setAdding(false)
              setFeedback(summary)
            }
          }}
        />
      )}
      {canEnroll && moving && (
        yearClasses.loading || !yearClasses.data ? null : (
          <TransferModal
            student={moving}
            klass={klass}
            classes={yearClasses.data.items ?? []}
            onClose={() => setMoving(null)}
            onDone={(text) => { setMoving(null); rosterChanged(text) }}
          />
        )
      )}
      {canEnroll && ending && (
        <EndEnrollmentModal
          student={ending}
          klass={klass}
          onClose={() => setEnding(null)}
          onDone={(text) => { setEnding(null); rosterChanged(text) }}
        />
      )}
    </div>
  )
}
