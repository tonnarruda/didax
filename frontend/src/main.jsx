import React, { lazy, Suspense } from 'react'
import ReactDOM from 'react-dom/client'
import { createBrowserRouter, Navigate, Outlet, RouterProvider } from 'react-router-dom'

import AppShell from './AppShell.jsx'
import RequireAuth from './components/RequireAuth.jsx'
import LoginPage from './pages/LoginPage.jsx'
import InviteAcceptPage from './pages/InviteAcceptPage.jsx'
import HomePage from './pages/HomePage.jsx'
import HomeCoordinatorPage from './pages/HomeCoordinatorPage.jsx'
import HomeDirectorPage from './pages/HomeDirectorPage.jsx'
import HomeStudentPage from './pages/HomeStudentPage.jsx'
import PlansListPage from './pages/PlansListPage.jsx'
import WizardModal from './components/WizardModal.jsx'
import PlanEditorPage from './pages/PlanEditorPage.jsx'
import ClassesListPage from './pages/ClassesListPage.jsx'
import ClassDetailPage from './pages/ClassDetailPage.jsx'
import RolloverPage from './pages/RolloverPage.jsx'
import StudentsPage from './pages/StudentsPage.jsx'
import StudentDetailPage from './pages/StudentDetailPage.jsx'
import TeachersPage from './pages/TeachersPage.jsx'
import SettingsPage from './pages/SettingsPage.jsx'
import CalendarPage from './pages/CalendarPage.jsx'
import QuestionsListPage from './pages/QuestionsListPage.jsx'
import AssessmentsListPage from './pages/AssessmentsListPage.jsx'
import AssessmentEditorPage from './pages/AssessmentEditorPage.jsx'
import StudentAssessmentPage from './pages/StudentAssessmentPage.jsx'
import StudentMaterialPage from './pages/StudentMaterialPage.jsx'
import StudentReportCardPage from './pages/StudentReportCardPage.jsx'
import MaterialsListPage from './pages/MaterialsListPage.jsx'
import MaterialEditorPage from './pages/MaterialEditorPage.jsx'
import CorrectionsPage from './pages/CorrectionsPage.jsx'
import ScanBatchPage from './pages/ScanBatchPage.jsx'
import OpenGradingPage from './pages/OpenGradingPage.jsx'
import AssessmentCorrectionPage from './pages/AssessmentCorrectionPage.jsx'
import WritingHomePage from './pages/WritingHomePage.jsx'
import WritingPromptPage from './pages/WritingPromptPage.jsx'
import WritingActivityPage from './pages/WritingActivityPage.jsx'
import LiteracyReviewPage from './pages/LiteracyReviewPage.jsx'
import LiteracyManagementPage from './pages/LiteracyManagementPage.jsx'
import CorrectionWaitPage from './pages/CorrectionWaitPage.jsx'
import ManualCorrectionPage from './pages/ManualCorrectionPage.jsx'
import EnemPage from './pages/EnemPage.jsx'
import LiteracyProgressPage from './pages/LiteracyProgressPage.jsx'
import MyLiteracyProgressPage from './pages/MyLiteracyProgressPage.jsx'
import LetramentoLayout, { LetramentoIndex, LetramentoRedirect } from './components/literacy/LetramentoLayout.jsx'
import ReportsPage from './pages/ReportsPage.jsx'
import DiagnosisPage from './pages/DiagnosisPage.jsx'
import RadarLayout, { RadarRedirect } from './components/radar/RadarLayout.jsx'
import RadarOverviewPage from './pages/RadarOverviewPage.jsx'
import RadarHistoryPage from './pages/RadarHistoryPage.jsx'
import InvestigationsPage from './pages/InvestigationsPage.jsx'
import InvestigationPage from './pages/InvestigationPage.jsx'
import InvestigationKitPage from './pages/InvestigationKitPage.jsx'
import StudentActivityPage from './pages/StudentActivityPage.jsx'
import GuardianPortalPage from './pages/GuardianPortalPage.jsx'
import InterventionsPage from './pages/InterventionsPage.jsx'
import PendingInterventionsPage from './pages/PendingInterventionsPage.jsx'
import InterventionPage from './pages/InterventionPage.jsx'
import LiteracyInterventionPage from './pages/LiteracyInterventionPage.jsx'
import LiteracyInterventionsPage from './pages/LiteracyInterventionsPage.jsx'
import HistoryPage from './pages/HistoryPage.jsx'
import LibraryPage from './pages/LibraryPage.jsx'
// Chat do Tuco escondido (decisão do Ton, 2026-12-16): a página e o backend
// continuam no código, sem rota nem menu. Para voltar, reponha a rota
// 'ia-didax' (professor e coordenação) e o item no menu (data/mock.js).
import QuizEditorPage from './pages/QuizEditorPage.jsx'
import LiveReportPage from './pages/LiveReportPage.jsx'
import LiveHostPage from './pages/LiveHostPage.jsx'
import PlayPage from './pages/PlayPage.jsx'
import FluencyTeacherPage from './pages/FluencyTeacherPage.jsx'
import FluencyActivityPage from './pages/FluencyActivityPage.jsx'
import FluencyStudentProgressPage from './pages/FluencyStudentProgressPage.jsx'
import FluencyReviewPage from './pages/FluencyReviewPage.jsx'
import FluencyStudentPage from './pages/FluencyStudentPage.jsx'
import FluencyCoordPage from './pages/FluencyCoordPage.jsx'
import FluencyCuratePage from './pages/FluencyCuratePage.jsx'

import { ConfirmProvider } from './components/Confirm.jsx'
import RequireModule from './components/RequireModule.jsx'
import { LETRAMENTO, Module } from './lib/modules.js'
import { canRadar, radarOn } from './lib/radar.js'
import RequireFeature from './components/RequireFeature.jsx'
import { AuthProvider } from './hooks/useAuth.jsx'
import { isAdminHost } from './lib/adminSession.js'

import './styles/tokens.css'
import './styles/global.css'

/** Layout aninhado: garante que as rotas `/coordenador/*` e `/aluno/*` renderizem no Outlet do AppShell. */
function AreaLayout() {
  return <Outlet />
}

// Módulo Letramento (SPEC-023): um item no menu e as seções dentro dele. Só
// com alguma parte contratada (DIDAX-COM-004) e a flag da escola ligada no
// backoffice (D-07). As abas de cada parte somem sem ela (LetramentoLayout).
const gateLetramento = (el) => (
  <RequireModule module={LETRAMENTO}>
    <RequireFeature feature="literacy_writing">{el}</RequireFeature>
  </RequireModule>
)
// Endereços de antes do módulo único continuam valendo (notificações antigas).
const letramentoLegacy = ['producao-textual/*', 'redacao-enem/*', 'evolucao/*'].map((path) => ({ path, element: <LetramentoRedirect /> }))
const letramentoStaff = {
  path: 'letramento',
  element: gateLetramento(<LetramentoLayout />),
  children: [
    { index: true, element: <LetramentoIndex /> },
    { path: 'visao-geral', element: <LiteracyManagementPage /> },
    { path: 'producao-textual', element: <WritingHomePage /> },
    { path: 'producao-textual/propostas/:id', element: <WritingPromptPage /> },
    { path: 'producao-textual/atividades/:id', element: <WritingActivityPage /> },
    { path: 'producao-textual/correcoes/aluno/:submissionId', element: <CorrectionWaitPage /> },
    { path: 'producao-textual/correcoes/manual/:submissionId', element: <ManualCorrectionPage /> },
    { path: 'producao-textual/correcoes/:id', element: <LiteracyReviewPage /> },
    { path: 'redacao-enem', element: <EnemPage /> },
    { path: 'redacao-enem/alunos/:studentId', element: <EnemPage /> },
    // Tudo do ENEM fica na seção Redação ENEM: as mesmas telas, com links da seção.
    { path: 'redacao-enem/propostas/:id', element: <WritingPromptPage /> },
    { path: 'redacao-enem/atividades/:id', element: <WritingActivityPage /> },
    { path: 'redacao-enem/correcoes/aluno/:submissionId', element: <CorrectionWaitPage /> },
    { path: 'redacao-enem/correcoes/manual/:submissionId', element: <ManualCorrectionPage /> },
    { path: 'redacao-enem/correcoes/:id', element: <LiteracyReviewPage /> },
    { path: 'evolucao', element: <LiteracyProgressPage /> },
    { path: 'evolucao/alunos/:studentId', element: <LiteracyProgressPage /> },
    { path: 'intervencoes', element: <LiteracyInterventionsPage /> },
    { path: 'intervencoes/:id', element: <LiteracyInterventionPage /> },
  ],
}

// Radar: um item no menu no lugar de Gestão, Diagnóstico e Intervenções. Cada
// seção vale para quem tem o recurso e o papel (lib/radar.js).
const gateRadar = (section, el) => <RequireModule when={(user) => canRadar(user, section)}>{el}</RequireModule>
const radarStaff = {
  path: 'radar',
  element: <RequireModule when={radarOn}><RadarLayout /></RequireModule>,
  children: [
    { index: true, element: <RadarOverviewPage /> },
    { path: 'diagnostico', element: gateRadar('diagnostico', <DiagnosisPage />) },
    { path: 'investigacoes', element: gateRadar('investigacoes', <InvestigationsPage />) },
    { path: 'investigacoes/questoes/:id', element: gateRadar('investigacoes', <InvestigationKitPage />) },
    { path: 'investigacoes/:id', element: gateRadar('investigacoes', <InvestigationPage />) },
    { path: 'intervencoes', element: gateRadar('intervencoes', <InterventionsPage />) },
    { path: 'intervencoes/sem-intervencao', element: gateRadar('intervencoes', <PendingInterventionsPage />) },
    { path: 'intervencoes/:id', element: gateRadar('intervencoes', <InterventionPage />) },
    { path: 'evolucao', element: gateRadar('evolucao', <RadarHistoryPage />) },
  ],
}
// Endereços de antes do módulo único (avisos e links salvos), com os filtros.
const radarLegacy = ['gestao', 'diagnostico', 'intervencoes/*'].map((path) => ({ path, element: <RadarRedirect /> }))
const letramentoStudent = {
  path: 'letramento',
  element: gateLetramento(<LetramentoLayout />),
  children: [
    { index: true, element: <LetramentoIndex /> },
    { path: 'producao-textual', element: <WritingHomePage /> },
    { path: 'producao-textual/atividades/:id', element: <WritingActivityPage /> },
    { path: 'redacao-enem', element: <EnemPage /> },
    { path: 'redacao-enem/atividades/:id', element: <WritingActivityPage /> },
    { path: 'evolucao', element: <MyLiteracyProgressPage /> },
  ],
}

const professorRoutes = [
  letramentoStaff,
  ...letramentoLegacy,
  { index: true, element: <HomePage /> },
  {
    path: 'planos',
    element: <RequireModule module={Module.planejamento}><PlansListPage /></RequireModule>,
    children: [{ path: 'novo', element: <WizardModal /> }],
  },
  { path: 'planos/:id', element: <RequireModule module={Module.planejamento}><PlanEditorPage /></RequireModule> },
  { path: 'turmas', element: <ClassesListPage /> },
  { path: 'turmas/virada', element: <RolloverPage /> },
  { path: 'turmas/:id', element: <ClassDetailPage /> },
  { path: 'alunos', element: <StudentsPage /> },
  { path: 'alunos/:id', element: <StudentDetailPage /> },
  { path: 'professores', element: <TeachersPage /> },
  { path: 'avaliacoes', element: <RequireModule module={Module.avaliacoes}><AssessmentsListPage /></RequireModule> },
  { path: 'avaliacoes/:id', element: <RequireModule module={Module.avaliacoes}><AssessmentEditorPage /></RequireModule> },
  // Quiz ao vivo (SPEC-020): editor, configuração da partida e relatório.
  { path: 'quizzes/:id', element: <RequireModule module={Module.quizAoVivo}><QuizEditorPage /></RequireModule> },
  { path: 'quizzes/:id/partidas/:sessionId', element: <RequireModule module={Module.quizAoVivo}><LiveReportPage /></RequireModule> },
  { path: 'banco-de-questoes', element: <RequireModule module={Module.avaliacoes}><QuestionsListPage /></RequireModule> },
  { path: 'materiais', element: <RequireModule module={Module.materiais}><MaterialsListPage /></RequireModule> },
  { path: 'materiais/:id', element: <RequireModule module={Module.materiais}><MaterialEditorPage /></RequireModule> },
  { path: 'correcoes', element: <RequireModule module={Module.correcao}><CorrectionsPage /></RequireModule> },
  { path: 'correcoes/por-questao', element: <RequireModule module={Module.correcao}><OpenGradingPage /></RequireModule> },
  { path: 'correcoes/:id', element: <RequireModule module={Module.correcao}><AssessmentCorrectionPage /></RequireModule> },
  { path: 'correcoes/lotes/:id', element: <RequireModule module={Module.correcao}><ScanBatchPage /></RequireModule> },
  { path: 'relatorios', element: <RequireModule module={Module.paineis}><ReportsPage /></RequireModule> },
  radarStaff,
  ...radarLegacy,
  { path: 'biblioteca', element: <LibraryPage /> },
  { path: 'calendario', element: <CalendarPage /> },
  { path: 'historico', element: <HistoryPage /> },
  { path: 'configuracoes', element: <SettingsPage /> },
  { path: 'fluencia', element: <RequireModule module={Module.fluenciaLeitora}><FluencyTeacherPage /></RequireModule> },
  { path: 'fluencia/alunos/:studentId', element: <RequireModule module={Module.fluenciaLeitora}><FluencyStudentProgressPage /></RequireModule> },
  { path: 'fluencia/sessoes/:id', element: <RequireModule module={Module.fluenciaLeitora}><FluencyReviewPage /></RequireModule> },
  { path: 'fluencia/atividades', element: <RequireModule module={Module.fluenciaLeitora}><FluencyActivityPage /></RequireModule> },
  { path: 'fluencia/textos', element: <RequireModule module={Module.fluenciaLeitora}><FluencyCuratePage /></RequireModule> },
]

const coordinatorRoutes = [
  letramentoStaff,
  ...letramentoLegacy,
  { index: true, element: <HomeCoordinatorPage /> },
  { path: 'planos', element: <RequireModule module={Module.planejamento}><PlansListPage /></RequireModule> },
  { path: 'planos/:id', element: <RequireModule module={Module.planejamento}><PlanEditorPage /></RequireModule> },
  { path: 'turmas', element: <ClassesListPage /> },
  { path: 'turmas/:id', element: <ClassDetailPage /> },
  { path: 'alunos', element: <StudentsPage /> },
  { path: 'alunos/:id', element: <StudentDetailPage /> },
  { path: 'professores', element: <TeachersPage /> },
  { path: 'avaliacoes', element: <RequireModule module={Module.avaliacoes}><AssessmentsListPage /></RequireModule> },
  { path: 'avaliacoes/:id', element: <RequireModule module={Module.avaliacoes}><AssessmentEditorPage /></RequireModule> },
  { path: 'quizzes/:id', element: <RequireModule module={Module.quizAoVivo}><QuizEditorPage /></RequireModule> },
  { path: 'quizzes/:id/partidas/:sessionId', element: <RequireModule module={Module.quizAoVivo}><LiveReportPage /></RequireModule> },
  { path: 'materiais', element: <RequireModule module={Module.materiais}><MaterialsListPage /></RequireModule> },
  { path: 'materiais/:id', element: <RequireModule module={Module.materiais}><MaterialEditorPage /></RequireModule> },
  { path: 'correcoes', element: <RequireModule module={Module.correcao}><CorrectionsPage /></RequireModule> },
  { path: 'correcoes/por-questao', element: <RequireModule module={Module.correcao}><OpenGradingPage /></RequireModule> },
  { path: 'correcoes/:id', element: <RequireModule module={Module.correcao}><AssessmentCorrectionPage /></RequireModule> },
  { path: 'relatorios', element: <RequireModule module={Module.paineis}><ReportsPage /></RequireModule> },
  radarStaff,
  ...radarLegacy,
  { path: 'biblioteca', element: <LibraryPage /> },
  { path: 'calendario', element: <CalendarPage /> },
  { path: 'historico', element: <HistoryPage /> },
  { path: 'configuracoes', element: <SettingsPage /> },
  { path: 'fluencia', element: <RequireModule module={Module.fluenciaLeitora}><FluencyCoordPage /></RequireModule> },
  { path: '*', element: <Navigate to="/coordenador" replace /> },
]

// Direção (F1-01): as telas de consulta, sem criação. A tela inicial é a
// própria da direção (mínima; o painel estratégico completo é a F1-11).
const directorRoutes = [
  letramentoStaff,
  ...letramentoLegacy,
  { index: true, element: <HomeDirectorPage /> },
  { path: 'turmas', element: <ClassesListPage /> },
  { path: 'turmas/:id', element: <ClassDetailPage /> },
  { path: 'alunos', element: <StudentsPage /> },
  { path: 'alunos/:id', element: <StudentDetailPage /> },
  { path: 'avaliacoes', element: <RequireModule module={Module.avaliacoes}><AssessmentsListPage /></RequireModule> },
  { path: 'avaliacoes/:id', element: <RequireModule module={Module.avaliacoes}><AssessmentEditorPage /></RequireModule> },
  { path: 'quizzes/:id', element: <RequireModule module={Module.quizAoVivo}><QuizEditorPage /></RequireModule> },
  { path: 'quizzes/:id/partidas/:sessionId', element: <RequireModule module={Module.quizAoVivo}><LiveReportPage /></RequireModule> },
  { path: 'planos', element: <RequireModule module={Module.planejamento}><PlansListPage /></RequireModule> },
  { path: 'planos/:id', element: <RequireModule module={Module.planejamento}><PlanEditorPage /></RequireModule> },
  { path: 'relatorios', element: <RequireModule module={Module.paineis}><ReportsPage /></RequireModule> },
  radarStaff,
  ...radarLegacy,
  { path: 'calendario', element: <CalendarPage /> },
  { path: 'historico', element: <HistoryPage /> },
  { path: 'configuracoes', element: <SettingsPage /> },
  { path: 'fluencia', element: <RequireModule module={Module.fluenciaLeitora}><FluencyCoordPage /></RequireModule> },
  { path: 'fluencia/textos', element: <RequireModule module={Module.fluenciaLeitora}><FluencyCuratePage /></RequireModule> },
  { path: '*', element: <Navigate to="/diretor" replace /> },
]

const studentRoutes = [
  letramentoStudent,
  ...letramentoLegacy,
  { index: true, element: <HomeStudentPage /> },
  { path: 'turmas', element: <ClassesListPage /> },
  { path: 'turmas/:id', element: <ClassDetailPage /> },
  { path: 'avaliacoes', element: <RequireModule module={Module.avaliacoes}><AssessmentsListPage /></RequireModule> },
  { path: 'avaliacoes/:id', element: <RequireModule module={Module.avaliacoes}><StudentAssessmentPage /></RequireModule> },
  { path: 'atividades/:id', element: <RequireModule module={Module.radar}><StudentActivityPage /></RequireModule> },
  { path: 'materiais/:id', element: <RequireModule module={Module.materiais}><StudentMaterialPage /></RequireModule> },
  { path: 'correcoes', element: <RequireModule module={Module.correcao}><CorrectionsPage /></RequireModule> },
  { path: 'boletim', element: <RequireModule module={Module.familiaBoletim}><StudentReportCardPage /></RequireModule> },
  { path: 'calendario', element: <CalendarPage /> },
  { path: 'configuracoes', element: <SettingsPage /> },
  { path: 'fluencia', element: <RequireModule module={Module.fluenciaLeitora}><FluencyStudentPage /></RequireModule> },
  { path: '*', element: <Navigate to="/aluno" replace /> },
]

const router = createBrowserRouter([
  { path: '/login', element: <LoginPage /> },
  { path: '/convite', element: <InviteAcceptPage /> },
  // Quiz ao vivo (SPEC-020). /jogar é pública (o QR Code do telão abre aqui);
  // o telão fica fora da casca do app: tela inteira para o projetor.
  { path: '/jogar', element: <PlayPage /> },
  { path: '/jogar/:code', element: <PlayPage /> },
  { path: '/telao/:sessionId', element: <RequireAuth><RequireModule module={Module.quizAoVivo}><LiveHostPage /></RequireModule></RequireAuth> },
  // Portal dos responsáveis (F4-02): fora da casca da escola, que carrega
  // turmas e notificações (o token do responsável não alcança).
  {
    path: '/responsavel/*',
    element: (
      <RequireAuth>
        <GuardianPortalPage />
      </RequireAuth>
    ),
  },
  {
    path: '/',
    element: (
      <RequireAuth>
        <AppShell />
      </RequireAuth>
    ),
    children: [
      ...professorRoutes,
      {
        path: 'coordenador',
        element: <AreaLayout />,
        children: coordinatorRoutes,
      },
      {
        path: 'aluno',
        element: <AreaLayout />,
        children: studentRoutes,
      },
      {
        path: 'diretor',
        element: <AreaLayout />,
        children: directorRoutes,
      },
      { path: '*', element: <Navigate to="/" replace /> },
    ],
  },
])

// Admin da Didax: as mesmas telas, com a escolha de escola e pessoa antes. Só o
// endereço dele baixa este código.
const AdminApp = lazy(() => import('./admin/AdminApp.jsx'))

function SchoolApp({ onLogout }) {
  return (
    <AuthProvider onLogout={onLogout}>
      <ConfirmProvider>
        <RouterProvider router={router} />
      </ConfirmProvider>
    </AuthProvider>
  )
}

ReactDOM.createRoot(document.getElementById('root')).render(
  <React.StrictMode>
    {isAdminHost(window.location.hostname) ? (
      <Suspense fallback={<div className="auth-boot" aria-busy="true" />}>
        <AdminApp renderApp={(props) => <SchoolApp {...props} />} />
      </Suspense>
    ) : (
      <SchoolApp />
    )}
  </React.StrictMode>
)
