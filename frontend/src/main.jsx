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
import PlaceholderPage from './pages/PlaceholderPage.jsx'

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
      { path: 'ia-didax', element: <PlaceholderPage title="IA Didax" /> },
      { path: 'avaliacoes', element: <PlaceholderPage title="Avaliações" /> },
      { path: 'banco-de-questoes', element: <PlaceholderPage title="Banco de Questões" /> },
      { path: 'materiais', element: <PlaceholderPage title="Materiais" /> },
      { path: 'correcoes', element: <PlaceholderPage title="Correções" /> },
      { path: 'relatorios', element: <PlaceholderPage title="Relatórios" /> },
      { path: 'biblioteca', element: <PlaceholderPage title="Biblioteca" /> },
      { path: 'calendario', element: <PlaceholderPage title="Calendário" /> },
      { path: 'configuracoes', element: <PlaceholderPage title="Configurações" /> },
      { path: '*', element: <Navigate to="/" replace /> },
    ],
  },
])

ReactDOM.createRoot(document.getElementById('root')).render(
  <React.StrictMode>
    <RouterProvider router={router} />
  </React.StrictMode>
)
