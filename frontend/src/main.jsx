import { lazy, StrictMode, Suspense } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Route, Routes } from 'react-router-dom'

import Placeholder from './app/Placeholder.jsx'
import { PanelState } from './components/ui'
import './styles/global.css'

// A vitrine só existe no desenvolvimento: o build de produção não a inclui.
const Showcase = import.meta.env.DEV ? lazy(() => import('./dev/Showcase.jsx')) : null

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <BrowserRouter>
      <Suspense fallback={<PanelState kind="loading" />}>
        <Routes>
          {Showcase && <Route path="/_ui" element={<Showcase />} />}
          <Route path="*" element={<Placeholder app="App da escola" />} />
        </Routes>
      </Suspense>
    </BrowserRouter>
  </StrictMode>,
)
