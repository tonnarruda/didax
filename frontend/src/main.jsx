import { lazy, StrictMode, Suspense } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Route, Routes } from 'react-router-dom'

import { RequireSession } from './app/RequireSession.jsx'
import { SessionProvider } from './app/session.jsx'
import { AppShell } from './components/shell/AppShell.jsx'
import { PanelState } from './components/ui'
import ChooseSchoolPage from './pages/ChooseSchoolPage.jsx'
import ClassDetailPage from './pages/ClassDetailPage.jsx'
import ClassesPage from './pages/ClassesPage.jsx'
import HomePage from './pages/HomePage.jsx'
import InvitePage from './pages/InvitePage.jsx'
import LoginPage from './pages/LoginPage.jsx'
import PlanEditorPage from './pages/PlanEditorPage.jsx'
import PlansListPage from './pages/PlansListPage.jsx'
import SchoolPage from './pages/SchoolPage.jsx'
import SoonPage, { NotFoundPage } from './pages/SoonPage.jsx'
import TeamPage from './pages/TeamPage.jsx'
import './styles/global.css'

// Páginas só do desenvolvimento: o build de produção não as inclui.
const Showcase = import.meta.env.DEV ? lazy(() => import('./dev/Showcase.jsx')) : null
const SessionDebug = import.meta.env.DEV ? lazy(() => import('./dev/SessionDebug.jsx')) : null

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <SessionProvider>
      <BrowserRouter>
        <Suspense fallback={<PanelState kind="loading" />}>
          <Routes>
            {Showcase && <Route path="/_ui" element={<Showcase />} />}
            {SessionDebug && <Route path="/_sessao" element={<SessionDebug />} />}
            <Route path="/entrar" element={<LoginPage />} />
            <Route path="/convite/:token" element={<InvitePage />} />
            <Route path="/escolas" element={<ChooseSchoolPage />} />
            <Route
              element={
                <RequireSession>
                  <AppShell />
                </RequireSession>
              }
            >
              <Route index element={<HomePage />} />
              <Route path="planos" element={<PlansListPage />} />
              <Route path="planos/novo" element={<SoonPage title="Gerar plano com IA" task="T-08" />} />
              <Route path="planos/:id" element={<PlanEditorPage />} />
              <Route path="turmas" element={<ClassesPage />} />
              <Route path="turmas/:id" element={<ClassDetailPage />} />
              <Route path="equipe" element={<TeamPage />} />
              <Route path="escola" element={<SchoolPage />} />
              <Route path="escola/anos" element={<SchoolPage />} />
              <Route path="creditos" element={<SoonPage title="Créditos de IA" task="T-10" />} />
              <Route path="*" element={<NotFoundPage />} />
            </Route>
          </Routes>
        </Suspense>
      </BrowserRouter>
    </SessionProvider>
  </StrictMode>,
)
