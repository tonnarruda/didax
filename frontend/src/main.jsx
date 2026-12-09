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
import FluencyListPage from './pages/FluencyListPage.jsx'
import FluencyTaskPage from './pages/FluencyTaskPage.jsx'
import FluencyAttemptPage from './pages/FluencyAttemptPage.jsx'
import ReportsPage from './pages/ReportsPage.jsx'
import DiagnosisPage from './pages/DiagnosisPage.jsx'
import ManagementPage from './pages/ManagementPage.jsx'
import GuardianPortalPage from './pages/GuardianPortalPage.jsx'
import InterventionsPage from './pages/InterventionsPage.jsx'
import InterventionPage from './pages/InterventionPage.jsx'
import HistoryPage from './pages/HistoryPage.jsx'
import LibraryPage from './pages/LibraryPage.jsx'
import AIChatPage from './pages/AIChatPage.jsx'
import QuizEditorPage from './pages/QuizEditorPage.jsx'
import LiveReportPage from './pages/LiveReportPage.jsx'
import LiveHostPage from './pages/LiveHostPage.jsx'
import PlayPage from './pages/PlayPage.jsx'

import { ConfirmProvider } from './components/Confirm.jsx'
import RequireModule from './components/RequireModule.jsx'
import { AuthProvider } from './hooks/useAuth.jsx'

/** Backoffice Didax (SPEC-016): chunk separado, fora do bundle do app da escola. */
const BackofficeApp = lazy(() => import('./backoffice/BackofficeApp.jsx'))
import './styles/tokens.css'
import './styles/global.css'

/** Layout aninhado: garante que as rotas `/coordenador/*` e `/aluno/*` renderizem no Outlet do AppShell. */
function AreaLayout() {
  return <Outlet />
}

const professorRoutes = [
  { index: true, element: <HomePage /> },
  {
    path: 'planos',
    element: <PlansListPage />,
    children: [{ path: 'novo', element: <WizardModal /> }],
  },
  { path: 'planos/:id', element: <PlanEditorPage /> },
  { path: 'turmas', element: <ClassesListPage /> },
  { path: 'turmas/virada', element: <RolloverPage /> },
  { path: 'turmas/:id', element: <ClassDetailPage /> },
  { path: 'ia-didax', element: <AIChatPage /> },
  { path: 'avaliacoes', element: <AssessmentsListPage /> },
  { path: 'avaliacoes/:id', element: <AssessmentEditorPage /> },
  // Quiz ao vivo (SPEC-020): editor, configuração da partida e relatório.
  { path: 'quizzes/:id', element: <RequireModule module="engajamento"><QuizEditorPage /></RequireModule> },
  { path: 'quizzes/:id/partidas/:sessionId', element: <RequireModule module="engajamento"><LiveReportPage /></RequireModule> },
  { path: 'banco-de-questoes', element: <QuestionsListPage /> },
  { path: 'materiais', element: <RequireModule module="engajamento"><MaterialsListPage /></RequireModule> },
  { path: 'materiais/:id', element: <RequireModule module="engajamento"><MaterialEditorPage /></RequireModule> },
  { path: 'fluencia', element: <RequireModule module="fluencia"><FluencyListPage /></RequireModule> },
  { path: 'fluencia/:id/envios/:attemptId', element: <RequireModule module="fluencia"><FluencyAttemptPage /></RequireModule> },
  { path: 'fluencia/:id', element: <RequireModule module="fluencia"><FluencyTaskPage /></RequireModule> },
  { path: 'correcoes', element: <CorrectionsPage /> },
  { path: 'correcoes/lotes/:id', element: <ScanBatchPage /> },
  { path: 'relatorios', element: <ReportsPage /> },
  { path: 'diagnostico', element: <RequireModule module="engajamento"><DiagnosisPage /></RequireModule> },
  { path: 'gestao', element: <ManagementPage /> },
  { path: 'intervencoes', element: <RequireModule module="engajamento"><InterventionsPage /></RequireModule> },
  { path: 'intervencoes/:id', element: <RequireModule module="engajamento"><InterventionPage /></RequireModule> },
  { path: 'biblioteca', element: <LibraryPage /> },
  { path: 'calendario', element: <CalendarPage /> },
  { path: 'historico', element: <HistoryPage /> },
  { path: 'configuracoes', element: <SettingsPage /> },
]

const coordinatorRoutes = [
  { index: true, element: <HomeCoordinatorPage /> },
  { path: 'ia-didax', element: <AIChatPage /> },
  { path: 'planos', element: <PlansListPage /> },
  { path: 'planos/:id', element: <PlanEditorPage /> },
  { path: 'turmas', element: <ClassesListPage /> },
  { path: 'turmas/:id', element: <ClassDetailPage /> },
  { path: 'avaliacoes', element: <AssessmentsListPage /> },
  { path: 'avaliacoes/:id', element: <AssessmentEditorPage /> },
  { path: 'quizzes/:id', element: <RequireModule module="engajamento"><QuizEditorPage /></RequireModule> },
  { path: 'quizzes/:id/partidas/:sessionId', element: <RequireModule module="engajamento"><LiveReportPage /></RequireModule> },
  { path: 'materiais', element: <RequireModule module="engajamento"><MaterialsListPage /></RequireModule> },
  { path: 'materiais/:id', element: <RequireModule module="engajamento"><MaterialEditorPage /></RequireModule> },
  { path: 'correcoes', element: <CorrectionsPage /> },
  { path: 'relatorios', element: <ReportsPage /> },
  { path: 'diagnostico', element: <RequireModule module="engajamento"><DiagnosisPage /></RequireModule> },
  { path: 'gestao', element: <ManagementPage /> },
  { path: 'intervencoes', element: <RequireModule module="engajamento"><InterventionsPage /></RequireModule> },
  { path: 'intervencoes/:id', element: <RequireModule module="engajamento"><InterventionPage /></RequireModule> },
  { path: 'biblioteca', element: <LibraryPage /> },
  { path: 'calendario', element: <CalendarPage /> },
  { path: 'historico', element: <HistoryPage /> },
  { path: 'configuracoes', element: <SettingsPage /> },
  { path: '*', element: <Navigate to="/coordenador" replace /> },
]

// Direção (F1-01): as telas de consulta, sem criação. A tela inicial é a
// própria da direção (mínima; o painel estratégico completo é a F1-11).
const directorRoutes = [
  { index: true, element: <HomeDirectorPage /> },
  { path: 'turmas', element: <ClassesListPage /> },
  { path: 'turmas/:id', element: <ClassDetailPage /> },
  { path: 'avaliacoes', element: <AssessmentsListPage /> },
  { path: 'avaliacoes/:id', element: <AssessmentEditorPage /> },
  { path: 'quizzes/:id', element: <RequireModule module="engajamento"><QuizEditorPage /></RequireModule> },
  { path: 'quizzes/:id/partidas/:sessionId', element: <RequireModule module="engajamento"><LiveReportPage /></RequireModule> },
  { path: 'planos', element: <PlansListPage /> },
  { path: 'planos/:id', element: <PlanEditorPage /> },
  { path: 'relatorios', element: <ReportsPage /> },
  { path: 'diagnostico', element: <RequireModule module="engajamento"><DiagnosisPage /></RequireModule> },
  { path: 'gestao', element: <ManagementPage /> },
  { path: 'intervencoes', element: <RequireModule module="engajamento"><InterventionsPage /></RequireModule> },
  { path: 'intervencoes/:id', element: <RequireModule module="engajamento"><InterventionPage /></RequireModule> },
  { path: 'calendario', element: <CalendarPage /> },
  { path: 'historico', element: <HistoryPage /> },
  { path: 'configuracoes', element: <SettingsPage /> },
  { path: '*', element: <Navigate to="/diretor" replace /> },
]

const studentRoutes = [
  { index: true, element: <HomeStudentPage /> },
  { path: 'turmas', element: <ClassesListPage /> },
  { path: 'turmas/:id', element: <ClassDetailPage /> },
  { path: 'avaliacoes', element: <AssessmentsListPage /> },
  { path: 'avaliacoes/:id', element: <StudentAssessmentPage /> },
  { path: 'materiais/:id', element: <RequireModule module="engajamento"><StudentMaterialPage /></RequireModule> },
  { path: 'fluencia', element: <RequireModule module="fluencia"><FluencyListPage /></RequireModule> },
  { path: 'fluencia/:id', element: <RequireModule module="fluencia"><FluencyTaskPage /></RequireModule> },
  { path: 'correcoes', element: <CorrectionsPage /> },
  { path: 'boletim', element: <RequireModule module="vida_escolar"><StudentReportCardPage /></RequireModule> },
  { path: 'calendario', element: <CalendarPage /> },
  { path: 'configuracoes', element: <SettingsPage /> },
  { path: '*', element: <Navigate to="/aluno" replace /> },
]

const router = createBrowserRouter([
  { path: '/login', element: <LoginPage /> },
  { path: '/convite', element: <InviteAcceptPage /> },
  // Quiz ao vivo (SPEC-020). /jogar é pública (o QR Code do telão abre aqui);
  // o telão fica fora da casca do app: tela inteira para o projetor.
  { path: '/jogar', element: <PlayPage /> },
  { path: '/jogar/:code', element: <PlayPage /> },
  { path: '/telao/:sessionId', element: <RequireAuth><RequireModule module="engajamento"><LiveHostPage /></RequireModule></RequireAuth> },
  {
    path: '/backoffice/*',
    element: (
      <Suspense fallback={<div className="auth-boot" />}>
        <BackofficeApp />
      </Suspense>
    ),
  },
  // Portal dos responsáveis (F4-02): fora da casca da escola, que carrega
  // turmas, créditos e notificações (o token do responsável não alcança).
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

ReactDOM.createRoot(document.getElementById('root')).render(
  <React.StrictMode>
    <AuthProvider>
      <ConfirmProvider>
        <RouterProvider router={router} />
      </ConfirmProvider>
    </AuthProvider>
  </React.StrictMode>
)
