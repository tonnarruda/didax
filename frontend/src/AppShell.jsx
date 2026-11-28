import { useEffect } from 'react'
import { Outlet } from 'react-router-dom'

import Sidebar from './components/Sidebar.jsx'
import Topbar from './components/Topbar.jsx'
import AIQuotaBanner from './components/AIQuotaBanner.jsx'
import { AICreditsProvider } from './hooks/useAICredits.jsx'
import { RoleProvider, useRole } from './hooks/useRole.jsx'
import { loadClassesCache } from './lib/format.js'
import './AppShell.css'

function ClassesCacheSync() {
  const { area } = useRole()
  useEffect(() => {
    const controller = new AbortController()
    loadClassesCache(controller.signal).catch(() => {})
    return () => controller.abort()
  }, [area])
  return null
}

/** Casca da aplicação: menu lateral fixo, header fixo e a rota atual no meio. */
export default function AppShell() {
  return (
    <RoleProvider>
      <AICreditsProvider>
        <ClassesCacheSync />
        <div className="app">
          <Sidebar />
          <div className="app__main">
            <Topbar />
            <main className="app__content">
              <AIQuotaBanner />
              <Outlet />
            </main>
          </div>
        </div>
      </AICreditsProvider>
    </RoleProvider>
  )
}
