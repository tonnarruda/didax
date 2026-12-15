import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Route, Routes } from 'react-router-dom'

import { SessionProvider } from '../app/session.jsx'
import SignedInHome from '../app/SignedInHome.jsx'
import LoginPage from '../pages/LoginPage.jsx'
import '../styles/global.css'
import { RequirePlatformAdmin } from './RequirePlatformAdmin.jsx'

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <SessionProvider>
      <BrowserRouter>
        <Routes>
          <Route path="/entrar" element={<LoginPage backoffice />} />
          <Route
            path="*"
            element={
              <RequirePlatformAdmin>
                <SignedInHome app="Backoffice" />
              </RequirePlatformAdmin>
            }
          />
        </Routes>
      </BrowserRouter>
    </SessionProvider>
  </StrictMode>,
)
