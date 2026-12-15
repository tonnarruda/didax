import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Route, Routes } from 'react-router-dom'

import Placeholder from '../app/Placeholder.jsx'
import { SessionProvider } from '../app/session.jsx'
import '../styles/global.css'

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <SessionProvider>
      <BrowserRouter>
      <Routes>
        <Route path="*" element={<Placeholder app="Backoffice" />} />
      </Routes>
      </BrowserRouter>
    </SessionProvider>
  </StrictMode>,
)
