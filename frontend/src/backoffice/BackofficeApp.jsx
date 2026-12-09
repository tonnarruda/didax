import { useEffect, useState } from 'react'
import { Navigate, NavLink, Route, Routes, useLocation, useNavigate } from 'react-router-dom'

import Logo from '../components/Logo.jsx'
import { IconAlert, IconBox, IconClasses, IconClose, IconHistory, IconMenu, IconReports, IconSparkles, IconTrendUp } from '../components/icons/Icons.jsx'
import { currentOperator, logout, onSessionChange } from './api.js'
import AuditPage from './AuditPage.jsx'
import AIQualityPage from './AIQualityPage.jsx'
import ModulesPage from './ModulesPage.jsx'
import CreditsPage from './CreditsPage.jsx'
import DashboardPage from './DashboardPage.jsx'
import HealthPage from './HealthPage.jsx'
import { ConfirmProvider } from './Confirm.jsx'
import LoginView from './LoginView.jsx'
import NewSchoolPage from './NewSchoolPage.jsx'
import SchoolPage from './SchoolPage.jsx'
import SchoolsPage from './SchoolsPage.jsx'
import '../components/ui.css'
import '../components/Sidebar.css'
import './backoffice.css'

/** Itens do menu lateral do backoffice. */
const MENU = [
  { id: 'painel', to: '/backoffice/painel', label: 'Painel', Icon: IconReports, end: true },
  { id: 'escolas', to: '/backoffice/escolas', label: 'Escolas', Icon: IconClasses, end: true },
  { id: 'modulos', to: '/backoffice/modulos', label: 'Módulos', Icon: IconBox, end: true },
  { id: 'creditos', to: '/backoffice/creditos', label: 'Créditos de IA', Icon: IconSparkles, end: true },
  { id: 'qualidade-ia', to: '/backoffice/qualidade-ia', label: 'Qualidade da IA', Icon: IconTrendUp, end: true },
  { id: 'auditoria', to: '/backoffice/auditoria', label: 'Auditoria', Icon: IconHistory, end: true },
  { id: 'saude', to: '/backoffice/saude', label: 'Saúde do sistema', Icon: IconAlert, end: true },
]

/**
 * Backoffice da Didax (SPEC-016). Carregado sob demanda: o código não vai no
 * bundle de quem usa o app da escola. Mesmo menu lateral do app.
 */
export default function BackofficeApp() {
  const [operator, setOperator] = useState(currentOperator)
  const [menuOpen, setMenuOpen] = useState(false)
  const { pathname } = useLocation()
  useEffect(() => onSessionChange((s) => setOperator(s?.operator ?? null)), [])
  // Em tela estreita o menu é uma gaveta: fecha ao navegar e com Esc.
  useEffect(() => setMenuOpen(false), [pathname])
  useEffect(() => {
    if (!menuOpen) return undefined
    const onKey = (e) => e.key === 'Escape' && setMenuOpen(false)
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [menuOpen])

  if (!operator) return <LoginView />

  return (
    <ConfirmProvider>
      <div className={`bo${menuOpen ? ' bo--menu-open' : ''}`}>
        <header className="bo__mobilebar">
          <button
            type="button"
            className="bo__iconbtn"
            aria-label="Abrir menu"
            aria-expanded={menuOpen}
            aria-controls="bo-sidebar"
            onClick={() => setMenuOpen(true)}
          >
            <IconMenu aria-hidden="true" />
          </button>
          <span className="bo__brand">
            <Logo />
            <span className="bo__tag">Backoffice</span>
          </span>
        </header>
        {menuOpen && <div className="bo__backdrop" onClick={() => setMenuOpen(false)} aria-hidden="true" />}
        <BackofficeSidebar operator={operator} onClose={() => setMenuOpen(false)} />
        <main className="bo__main">
          <Routes>
            <Route index element={<Navigate to="painel" replace />} />
            <Route path="painel" element={<DashboardPage />} />
            <Route path="escolas" element={<SchoolsPage />} />
            <Route path="escolas/nova" element={<NewSchoolPage />} />
            <Route path="escolas/:id/*" element={<SchoolPage />} />
            <Route path="modulos" element={<ModulesPage />} />
            <Route path="creditos" element={<CreditsPage />} />
            <Route path="qualidade-ia" element={<AIQualityPage />} />
            <Route path="auditoria" element={<AuditPage />} />
            <Route path="saude" element={<HealthPage />} />
            <Route path="*" element={<Navigate to="painel" replace />} />
          </Routes>
        </main>
      </div>
    </ConfirmProvider>
  )
}

function initials(name = '') {
  const parts = name.trim().split(/\s+/).filter(Boolean)
  return ((parts[0]?.[0] ?? '') + (parts.length > 1 ? parts[parts.length - 1][0] : '')).toUpperCase() || '?'
}

function BackofficeSidebar({ operator, onClose }) {
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const inSchool = pathname.startsWith('/backoffice/escolas/')
  const signOut = async () => {
    await logout()
    navigate('/backoffice', { replace: true })
  }
  return (
    <aside id="bo-sidebar" className="sidebar bo__sidebar">
      <div className="sidebar__brand">
        <button type="button" className="bo__iconbtn bo__menuclose" aria-label="Fechar menu" onClick={onClose}>
          <IconClose aria-hidden="true" />
        </button>
        <NavLink to="/backoffice/painel" aria-label="Início do backoffice" className="bo__brand">
          <Logo />
          <span className="bo__tag">Backoffice</span>
        </NavLink>
      </div>

      <nav className="sidebar__nav" aria-label="Backoffice">
        <ul>
          {MENU.map(({ id, to, label, Icon, end }) => (
            <li key={id}>
              <NavLink
                to={to}
                end={end}
                className={({ isActive }) => `nav-item${isActive || (id === 'escolas' && inSchool) ? ' nav-item--active' : ''}`}
              >
                {({ isActive }) => (
                  <>
                    <span className="nav-item__icon">
                      <Icon solid={isActive} />
                    </span>
                    <span className="nav-item__label">{label}</span>
                  </>
                )}
              </NavLink>
            </li>
          ))}
        </ul>
      </nav>

      <div className="sidebar__footer">
        <div className="profile">
          <span className="profile__avatar bo__avatar" aria-hidden="true">
            {initials(operator.name)}
          </span>
          <span className="profile__info">
            <span className="profile__name">
              {operator.name}
            </span>
            <button type="button" className="profile__link" onClick={signOut}>
              Sair
            </button>
          </span>
        </div>
      </div>
    </aside>
  )
}
