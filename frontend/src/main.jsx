import React from 'react'
import ReactDOM from 'react-dom/client'
import { createBrowserRouter, Navigate, RouterProvider } from 'react-router-dom'

import AppShell from './AppShell.jsx'
import HomePage from './pages/HomePage.jsx'
import PlansListPage from './pages/PlansListPage.jsx'
import WizardModal from './components/WizardModal.jsx'
import PlanEditorPage from './pages/PlanEditorPage.jsx'
import ClassesListPage from './pages/ClassesListPage.jsx'
import ClassDetailPage from './pages/ClassDetailPage.jsx'
import SettingsPage from './pages/SettingsPage.jsx'
import CalendarPage from './pages/CalendarPage.jsx'
import QuestionsListPage from './pages/QuestionsListPage.jsx'
import AssessmentsListPage from './pages/AssessmentsListPage.jsx'
import AssessmentEditorPage from './pages/AssessmentEditorPage.jsx'
import MaterialsListPage from './pages/MaterialsListPage.jsx'
import MaterialEditorPage from './pages/MaterialEditorPage.jsx'
import CorrectionsPage from './pages/CorrectionsPage.jsx'
import ReportsPage from './pages/ReportsPage.jsx'
import LibraryPage from './pages/LibraryPage.jsx'
import AIChatPage from './pages/AIChatPage.jsx'

import './styles/tokens.css'
import './styles/global.css'

// A rota do editor carrega o ID na URL de propósito: o professor precisa poder
// recarregar a página, voltar no histórico e compartilhar o link do plano.
const router = createBrowserRouter([
  {
    path: '/',
    element: <AppShell />,
    children: [
      { index: true, element: <HomePage /> },
      {
        path: 'planos',
        element: <PlansListPage />,
        // O wizard é filho da lista: o modal abre sobre ela, e a URL continua
        // compartilhável.
        children: [{ path: 'novo', element: <WizardModal /> }],
      },
      { path: 'planos/:id', element: <PlanEditorPage /> },
      { path: 'turmas', element: <ClassesListPage /> },
      { path: 'turmas/:id', element: <ClassDetailPage /> },
      { path: 'ia-didax', element: <AIChatPage /> },
      { path: 'avaliacoes', element: <AssessmentsListPage /> },
      { path: 'avaliacoes/:id', element: <AssessmentEditorPage /> },
      { path: 'banco-de-questoes', element: <QuestionsListPage /> },
      { path: 'materiais', element: <MaterialsListPage /> },
      { path: 'materiais/:id', element: <MaterialEditorPage /> },
      { path: 'correcoes', element: <CorrectionsPage /> },
      { path: 'relatorios', element: <ReportsPage /> },
      { path: 'biblioteca', element: <LibraryPage /> },
      { path: 'calendario', element: <CalendarPage /> },
      { path: 'configuracoes', element: <SettingsPage /> },
      { path: '*', element: <Navigate to="/" replace /> },
    ],
  },
])

ReactDOM.createRoot(document.getElementById('root')).render(
  <React.StrictMode>
    <RouterProvider router={router} />
  </React.StrictMode>
)
