import { lazy, StrictMode, Suspense } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Route, Routes } from 'react-router-dom'

import Placeholder from './app/Placeholder.jsx'
import { SessionProvider } from './app/session.jsx'
import { PanelState } from './components/ui'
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
            <Route path="*" element={<Placeholder app="App da escola" />} />
          </Routes>
        </Suspense>
      </BrowserRouter>
    </SessionProvider>
  </StrictMode>,
)
