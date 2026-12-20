import { useEffect, useState } from 'react'
import { Navigate, Route, Routes } from 'react-router-dom'
import { request } from './api/client.js'
import { parseHost } from './lib/host.js'
import { menuFor, supportMenu, supportViews } from './lib/nav.js'
import LoginPage from './pages/LoginPage.jsx'
import InvitePage from './pages/InvitePage.jsx'
import UnknownHost from './pages/UnknownHost.jsx'
import HomePage from './pages/HomePage.jsx'
import ClassesPage from './pages/ClassesPage.jsx'
import ClassDetailPage from './pages/ClassDetailPage.jsx'
import StudentsPage from './pages/StudentsPage.jsx'
import StudentDetailPage from './pages/StudentDetailPage.jsx'
import TeachersPage from './pages/TeachersPage.jsx'
import TermPage from './pages/TermPage.jsx'
import RolloverPage from './pages/RolloverPage.jsx'
import PlansPage from './pages/PlansPage.jsx'
import PlanEditorPage from './pages/PlanEditorPage.jsx'
import QuestionsPage from './pages/QuestionsPage.jsx'
import AssessmentsPage from './pages/AssessmentsPage.jsx'
import AssessmentEditorPage from './pages/AssessmentEditorPage.jsx'
import CorrectionsPage from './pages/CorrectionsPage.jsx'
import CorrectionDetailPage from './pages/CorrectionDetailPage.jsx'
import MaterialsPage from './pages/MaterialsPage.jsx'
import MaterialEditorPage from './pages/MaterialEditorPage.jsx'
import SettingsPage from './pages/SettingsPage.jsx'
import LibraryPage from './pages/LibraryPage.jsx'
import CalendarPage from './pages/CalendarPage.jsx'
import ReportsPage from './pages/ReportsPage.jsx'
import DiagnosisPage from './pages/DiagnosisPage.jsx'
import HistoryPage from './pages/HistoryPage.jsx'
import ManagementPage from './pages/ManagementPage.jsx'
import ReportCardPage from './pages/ReportCardPage.jsx'
import LiteracyPage from './pages/LiteracyPage.jsx'
import InterventionsPage from './pages/InterventionsPage.jsx'
import InterventionDetailPage from './pages/InterventionDetailPage.jsx'
import QuizEditorPage from './pages/QuizEditorPage.jsx'
import LiveHostPage from './pages/LiveHostPage.jsx'
import LiveReportPage from './pages/LiveReportPage.jsx'
import PlayPage from './pages/PlayPage.jsx'
import GuardianPortalPage from './pages/GuardianPortalPage.jsx'
import { sessionDropNotice } from './lib/loginError.js'
import { searchPlaceholder } from './lib/desk.js'
import AppShell from './shell/AppShell.jsx'
import { Empty, ErrorState, Loading } from './components/ui.jsx'

export default function App() {
  const hostGuess = parseHost(window.location.host)
  const [status, setStatus] = useState(hostGuess.kind === 'unknown' ? 'unknown' : 'loading')
  const [host, setHost] = useState(null)
  const [me, setMe] = useState(null)
  const [schools, setSchools] = useState([])
  const [supportView, setSupportView] = useState(() => {
    const saved = window.sessionStorage.getItem('didax_support_view')
    return supportViews.some((item) => item.id === saved) ? saved : 'professor'
  })
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const invitePath = window.location.pathname === '/convite'
  const playPath = window.location.pathname === '/jogar'

  async function loadSession() {
    const hostInfo = await request('/v1/host')
    setHost(hostInfo)
    try {
      const session = await request('/v1/auth/me')
      setMe(session)
      if (hostInfo.kind === 'admin') {
        const list = await request('/v1/admin/schools')
        setSchools(list.items ?? [])
      }
      setStatus('ready')
    } catch (err) {
      if (err.status === 401 || err.status === 403) {
        setMe(null)
        setNotice((current) => sessionDropNotice(err, current))
        setStatus('login')
        return
      }
      setError(err.message)
      setStatus('error')
    }
  }

  useEffect(() => {
    if (hostGuess.kind === 'unknown') return
    loadSession().catch((err) => {
      if (err.status === 404) {
        setStatus('unknown')
        return
      }
      setError(err.message)
      setStatus('error')
    })
  }, [hostGuess.kind])

  async function logout() {
    await request('/v1/auth/logout', { method: 'POST', body: {} })
    setMe(null)
    setStatus('login')
  }

  async function selectSchool(id) {
    await request(`/v1/admin/schools/${id}/select`, { method: 'POST', body: {} })
    await loadSession()
  }

  if (status === 'unknown') return <UnknownHost />
  if (status === 'loading') return <Loading />
  if (status === 'error') return <ErrorState text={error} />
  if (invitePath) return <InvitePage host={host} />
  if (playPath) return <PlayPage />
  if (status === 'login') return <LoginPage host={host} onLogged={loadSession} notice={notice} />

  if (host.kind === 'admin') {
    const school = me.school
    const modules = me.modules ?? school?.modules ?? []
    const items = school ? supportMenu(modules, supportView) : []
    return (
      <AppShell
        items={items}
        searchPlaceholder={school ? searchPlaceholder(supportView, true) : ''}
        role={supportView}
        support
        userName={me.user?.name ?? 'Suporte Didax'}
        onLogout={logout}
        extra={(
          <>
            <label className="field school-select">
              <span>Escola</span>
              <select
                aria-label="Escolher escola"
                value={school?.id ?? ''}
                onChange={(event) => {
                  if (event.target.value) selectSchool(event.target.value)
                }}
              >
                <option value="">Escolha a escola</option>
                {schools.map((item) => (
                  <option key={item.id} value={item.id}>{item.name}</option>
                ))}
              </select>
            </label>
            {school ? (
              <label className="field school-select">
                <span>Visão</span>
                <select aria-label="Visão da escola" value={supportView} onChange={(event) => {
                  const next = event.target.value
                  setSupportView(next)
                  window.sessionStorage.setItem('didax_support_view', next)
                }}>
                  {supportViews.map((item) => (
                    <option key={item.id} value={item.id}>{item.label}</option>
                  ))}
                </select>
              </label>
            ) : null}
          </>
        )}
      >
        {!school ? (
          <Empty title="Escolha uma escola" text="O seletor fica sempre visível. Depois disso você vê uma escola por vez." />
        ) : (
          <Routes>
            <Route path="/" element={<HomePage name={school.name} role={supportView} support modules={modules} />} />
            <Route path="/turmas" element={<ClassesPage role={supportView} support />} />
            <Route path="/turmas/virada" element={<RolloverPage />} />
            <Route path="/turmas/:id" element={<ClassDetailPage role={supportView} support modules={modules} />} />
            <Route path="/alunos" element={<StudentsPage role={supportView} support />} />
            <Route path="/alunos/:id" element={<StudentDetailPage role={supportView} support />} />
            <Route path="/professores" element={<TeachersPage role={supportView} support />} />
            <Route path="/periodo" element={<TermPage role={supportView} support />} />
            <Route path="/virada" element={<RolloverPage />} />
            <Route path="/planos" element={<PlansPage role={supportView} support />} />
            <Route path="/planos/novo" element={<PlansPage role={supportView} support />} />
            <Route path="/planos/:id" element={<PlanEditorPage role={supportView} support />} />
            <Route path="/banco-de-questoes" element={<QuestionsPage role={supportView} support />} />
            <Route path="/avaliacoes" element={<AssessmentsPage role={supportView} support />} />
            <Route path="/avaliacoes/novo" element={<AssessmentsPage role={supportView} support />} />
            <Route path="/avaliacoes/:id" element={<AssessmentEditorPage role={supportView} support />} />
            <Route path="/correcoes" element={<CorrectionsPage role={supportView} support />} />
            <Route path="/correcoes/:id" element={<CorrectionDetailPage role={supportView} support />} />
            <Route path="/materiais" element={<MaterialsPage role={supportView} support />} />
            <Route path="/materiais/novo" element={<MaterialEditorPage role={supportView} support />} />
            <Route path="/materiais/:id" element={<MaterialEditorPage role={supportView} support />} />
            <Route path="/quizzes/:id" element={<QuizEditorPage role={supportView} />} />
            <Route path="/quizzes/:id/partidas/:sessionId" element={<LiveHostPage />} />
            <Route path="/quizzes/:id/partidas/:sessionId/relatorio" element={<LiveReportPage />} />
            <Route path="/configuracoes" element={<SettingsPage role={supportView} support userName={me.user?.name ?? 'Suporte Didax'} />} />
            <Route path="/letramento" element={<LiteracyPage role={supportView} />} />
            <Route path="/relatorios" element={<ReportsPage />} />
            <Route path="/diagnostico" element={<DiagnosisPage role={supportView} />} />
            <Route path="/intervencoes" element={<InterventionsPage role={supportView} />} />
            <Route path="/intervencoes/:id" element={<InterventionDetailPage role={supportView} />} />
            <Route path="/gestao" element={<ManagementPage role={supportView} />} />
            <Route path="/biblioteca" element={<LibraryPage modules={modules} role={supportView} support />} />
            <Route path="/calendario" element={<CalendarPage role={supportView} support />} />
            <Route path="/historico" element={<HistoryPage role={supportView} />} />
            <Route path="/boletim" element={<ReportCardPage />} />
            <Route path="*" element={<Placeholder />} />
          </Routes>
        )}
      </AppShell>
    )
  }

  const role = me.user?.role
  const modules = me.modules ?? me.school?.modules ?? []
  const items = menuFor({ role, modules })
  return (
    <AppShell
      items={items}
      searchPlaceholder={searchPlaceholder(role)}
      role={role}
      userName={me.user?.name ?? ''}
      onLogout={logout}
    >
      <Routes>
        <Route path="/" element={role === 'responsavel' ? <GuardianPortalPage /> : <HomePage name={me.user?.name} role={role} modules={modules} />} />
        <Route path="/turmas" element={<ClassesPage role={role} />} />
        <Route path="/turmas/virada" element={<RolloverPage />} />
        <Route path="/turmas/:id" element={<ClassDetailPage role={role} modules={modules} />} />
        <Route path="/alunos" element={<StudentsPage role={role} />} />
        <Route path="/alunos/:id" element={<StudentDetailPage role={role} />} />
        <Route path="/professores" element={<TeachersPage role={role} />} />
        <Route path="/periodo" element={<TermPage role={role} />} />
        <Route path="/virada" element={<RolloverPage />} />
        <Route path="/planos" element={<PlansPage role={role} />} />
        <Route path="/planos/novo" element={<PlansPage role={role} />} />
        <Route path="/planos/:id" element={<PlanEditorPage role={role} />} />
        <Route path="/banco-de-questoes" element={<QuestionsPage role={role} />} />
        <Route path="/avaliacoes" element={<AssessmentsPage role={role} />} />
        <Route path="/avaliacoes/novo" element={<AssessmentsPage role={role} />} />
        <Route path="/avaliacoes/:id" element={<AssessmentEditorPage role={role} />} />
        <Route path="/correcoes" element={<CorrectionsPage role={role} />} />
        <Route path="/correcoes/:id" element={<CorrectionDetailPage role={role} />} />
        <Route path="/materiais" element={<MaterialsPage role={role} />} />
        <Route path="/materiais/novo" element={<MaterialEditorPage role={role} />} />
        <Route path="/materiais/:id" element={<MaterialEditorPage role={role} />} />
        <Route path="/quizzes/:id" element={<QuizEditorPage role={role} />} />
        <Route path="/quizzes/:id/partidas/:sessionId" element={<LiveHostPage />} />
        <Route path="/quizzes/:id/partidas/:sessionId/relatorio" element={<LiveReportPage />} />
        <Route path="/jogar" element={<PlayPage />} />
        <Route path="/configuracoes" element={<SettingsPage role={role} userName={me.user?.name ?? ''} />} />
        <Route path="/letramento" element={<LiteracyPage role={role} />} />
        <Route path="/relatorios" element={<ReportsPage />} />
        <Route path="/diagnostico" element={<DiagnosisPage role={role} />} />
        <Route path="/intervencoes" element={<InterventionsPage role={role} />} />
        <Route path="/intervencoes/:id" element={<InterventionDetailPage role={role} />} />
        <Route path="/gestao" element={<ManagementPage role={role} />} />
        <Route path="/biblioteca" element={<LibraryPage modules={modules} role={role} />} />
        <Route path="/calendario" element={<CalendarPage role={role} />} />
        <Route path="/historico" element={<HistoryPage role={role} />} />
        <Route path="/boletim" element={<ReportCardPage />} />
        <Route path="*" element={<Placeholder />} />
        <Route path="/sair" element={<Navigate to="/" />} />
      </Routes>
    </AppShell>
  )
}

function Placeholder() {
  return <Empty title="Em construção" text="Esta área entra nas próximas fases." />
}
