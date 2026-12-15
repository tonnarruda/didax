import { lazy, StrictMode, Suspense } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Route, Routes } from 'react-router-dom'

import { RequireSession } from './app/RequireSession.jsx'
import { SessionProvider } from './app/session.jsx'
import SignedInHome from './app/SignedInHome.jsx'
import { PanelState } from './components/ui'
import ChooseSchoolPage from './pages/ChooseSchoolPage.jsx'
import InvitePage from './pages/InvitePage.jsx'
import LoginPage from './pages/LoginPage.jsx'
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
              path="*"
              element={
                <RequireSession>
                  <SignedInHome app="App da escola" />
                </RequireSession>
              }
            />
          </Routes>
        </Suspense>
      </BrowserRouter>
    </SessionProvider>
  </StrictMode>,
)
