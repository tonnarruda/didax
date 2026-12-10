/**
 * Entry do backoffice: build e deploy próprios (didax-backoffice.vercel.app),
 * fora do bundle do app da escola. Rotas na raiz: /inicio, /escolas, /ia...
 */
import React from 'react'
import ReactDOM from 'react-dom/client'
import { BrowserRouter, Route, Routes } from 'react-router-dom'

import BackofficeApp from './BackofficeApp.jsx'
import '../styles/tokens.css'
import '../styles/global.css'

ReactDOM.createRoot(document.getElementById('root')).render(
  <React.StrictMode>
    <BrowserRouter>
      <Routes>
        <Route path="/*" element={<BackofficeApp />} />
      </Routes>
    </BrowserRouter>
  </React.StrictMode>,
)
