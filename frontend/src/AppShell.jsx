import { useEffect } from 'react'
import { Outlet } from 'react-router-dom'

import Sidebar from './components/Sidebar.jsx'
import Topbar from './components/Topbar.jsx'
import { RoleProvider } from './hooks/useRole.jsx'
import { loadClassesCache } from './lib/format.js'
import './AppShell.css'

/** Casca da aplicação: menu lateral fixo, header fixo e a rota atual no meio. */
export default function AppShell() {
  useEffect(() => {
    const controller = new AbortController()
    loadClassesCache(controller.signal).catch(() => {})
    return () => controller.abort()
  }, [])

  return (
    <RoleProvider>
      <div className="app">
        <Sidebar />
        <div className="app__main">
          <Topbar />
          <main className="app__content">
            <Outlet />
          </main>
        </div>
      </div>
    </RoleProvider>
  )
}
