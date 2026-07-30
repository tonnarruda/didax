import { useEffect } from 'react'
import { Outlet } from 'react-router-dom'

import Sidebar from './components/Sidebar.jsx'
import Topbar from './components/Topbar.jsx'
import { RoleProvider, useRole } from './hooks/useRole.jsx'
import { loadClassesCache } from './lib/format.js'
import './AppShell.css'

function ClassesCacheSync() {
  const { isCoordinator } = useRole()
  useEffect(() => {
    const controller = new AbortController()
    loadClassesCache(controller.signal).catch(() => {})
    return () => controller.abort()
  }, [isCoordinator])
  return null
}

/** Casca da aplicação: menu lateral fixo, header fixo e a rota atual no meio. */
export default function AppShell() {
  return (
    <RoleProvider>
      <ClassesCacheSync />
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
