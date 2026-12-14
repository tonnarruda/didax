import { useEffect } from 'react'
import { App as NativeApp } from '@capacitor/app'
import { NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'

import AIQuotaBanner from '../components/AIQuotaBanner.jsx'
import { IconAssessment, IconChevronLeft, IconCorrections, IconHome, IconLessonPlan } from '../components/icons/Icons.jsx'
import { AICreditsProvider } from '../hooks/useAICredits.jsx'
import { RoleProvider } from '../hooks/useRole.jsx'
import { appDetail, backAction } from '../lib/appNav.js'
import { popBack } from '../lib/native/backStack.js'
import { isNativeApp } from '../lib/native/platform.js'
import { paintStatusBar } from '../lib/native/statusBar.js'
import AppProfileButton from './AppProfileButton.jsx'
import './AppMobile.css'
import './AppScreens.css'
import './AppWizard.css'

/** Abas do app, na ordem da barra (embaixo, no celular e no tablet). */
export const APP_TABS = [
  { to: '/', label: 'Início', Icon: IconHome, end: true },
  { to: '/planos', label: 'Planos', Icon: IconLessonPlan },
  { to: '/avaliacoes', label: 'Provas', Icon: IconAssessment },
  { to: '/correcoes', label: 'Correção', Icon: IconCorrections },
]

function Tab({ to, label, Icon, end }) {
  return (
    <NavLink to={to} end={end} className={({ isActive }) => `mapp__tab${isActive ? ' is-active' : ''}`}>
      <Icon aria-hidden="true" />
      <span>{label}</span>
    </NavLink>
  )
}

/**
 * Casca do app do professor (Capacitor): abas embaixo, no celular e no
 * tablet. No Início o topo é o
 * próprio painel de boas-vindas; nas outras telas, uma barra com logo e perfil.
 */
export default function AppMobileShell() {
  const { pathname } = useLocation()
  const navigate = useNavigate()
  const home = pathname === '/'
  const detail = appDetail(pathname)

  useEffect(() => {
    paintStatusBar({ dark: home })
  }, [home])

  // Voltar: o do topo e o botão do Android seguem a mesma regra (lib/appNav).
  const goBack = () => {
    const act = backAction(pathname, window.history.state?.idx ?? 0)
    if (act.type === 'history') navigate(-1)
    else if (act.type === 'go') navigate(act.to, { replace: true })
  }
  useEffect(() => {
    if (!isNativeApp()) return undefined
    const sub = NativeApp.addListener('backButton', () => {
      if (popBack()) return
      const act = backAction(window.location.pathname, window.history.state?.idx ?? 0)
      if (act.type === 'exit') NativeApp.exitApp()
      else if (act.type === 'history') navigate(-1)
      else navigate(act.to, { replace: true })
    })
    return () => {
      sub.then((h) => h.remove())
    }
  }, [navigate])

  return (
    <RoleProvider>
      <AICreditsProvider>
        <div className={`mapp${home ? ' mapp--home' : ''}`}>
          {!home && (
            <header className={`mapp__top${detail ? ' mapp__top--detail' : ''}`}>
              {detail ? (
                <>
                  <button type="button" className="mapp__back" onClick={goBack} aria-label="Voltar">
                    <IconChevronLeft aria-hidden="true" />
                  </button>
                  <span className="mapp__title">{detail.title}</span>
                </>
              ) : (
                <>
                  <img className="mapp__logo" src="/didax-logo.png" alt="Didax" />
                  <span className="mapp__spacer" />
                </>
              )}
              <AppProfileButton />
            </header>
          )}
          <nav className="mapp__nav" aria-label="Navegação do app">
            {APP_TABS.map((t) => <Tab key={t.to} {...t} />)}
          </nav>
          <main className="mapp__content">
            <AIQuotaBanner />
            <Outlet />
          </main>
        </div>
      </AICreditsProvider>
    </RoleProvider>
  )
}
