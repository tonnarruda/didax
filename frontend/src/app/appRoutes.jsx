import { Navigate } from 'react-router-dom'

import AppMobileShell from './AppMobileShell.jsx'
import AppHome from './AppHome.jsx'
import RequireTeacher from './RequireTeacher.jsx'
import LoginPage from '../pages/LoginPage.jsx'
import PlansListPage from '../pages/PlansListPage.jsx'
import PlanEditorPage from '../pages/PlanEditorPage.jsx'
import WizardModal from '../components/WizardModal.jsx'
import AssessmentsListPage from '../pages/AssessmentsListPage.jsx'
import AssessmentEditorPage from '../pages/AssessmentEditorPage.jsx'
import QuestionsListPage from '../pages/QuestionsListPage.jsx'
import CorrectionsPage from '../pages/CorrectionsPage.jsx'
import ScanBatchPage from '../pages/ScanBatchPage.jsx'
import AIChatPage from '../pages/AIChatPage.jsx'

/**
 * Rotas do app do professor (build `--mode app`): plano completo, prova e
 * banco de questões, correção por foto e o Tuco. Link para tela fora do escopo volta
 * ao Início.
 */
export const appRoutes = [
  { path: '/login', element: <LoginPage /> },
  {
    path: '/',
    element: (
      <RequireTeacher>
        <AppMobileShell />
      </RequireTeacher>
    ),
    children: [
      { index: true, element: <AppHome /> },
      { path: 'planos', element: <PlansListPage />, children: [{ path: 'novo', element: <WizardModal /> }] },
      { path: 'planos/:id', element: <PlanEditorPage /> },
      { path: 'avaliacoes', element: <AssessmentsListPage /> },
      { path: 'avaliacoes/:id', element: <AssessmentEditorPage /> },
      { path: 'banco-de-questoes', element: <QuestionsListPage /> },
      { path: 'correcoes', element: <CorrectionsPage /> },
      { path: 'correcoes/lotes/:id', element: <ScanBatchPage /> },
      { path: 'ia-didax', element: <AIChatPage /> },
      { path: '*', element: <Navigate to="/" replace /> },
    ],
  },
]
