import { useEffect, useState } from 'react'
import { Outlet, useLocation } from 'react-router-dom'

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

/** A gaveta do menu (até 900px) fecha ao navegar e com Esc. */
function useMenuState() {
  const [open, setOpen] = useState(false)
  const { pathname } = useLocation()
  useEffect(() => setOpen(false), [pathname])
  useEffect(() => {
    if (!open) return undefined
    const onKey = (e) => e.key === 'Escape' && setOpen(false)
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [open])
  return { open, setOpen }
}

/** Casca da aplicação: menu lateral fixo, header fixo e a rota atual no meio. */
export default function AppShell() {
  const nav = useMenuState()
  return (
    <RoleProvider>
      <AICreditsProvider>
        <ClassesCacheSync />
        <div className={`app${nav.open ? ' app--menu-open' : ''}`}>
          {nav.open && <div className="app__backdrop" onClick={() => nav.setOpen(false)} aria-hidden="true" />}
          <Sidebar open={nav.open} onClose={() => nav.setOpen(false)} />
          <div className="app__main">
            <Topbar menuOpen={nav.open} onOpenMenu={() => nav.setOpen(true)} />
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
