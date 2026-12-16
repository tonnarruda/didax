import { useEffect, useState } from 'react'
import { Navigate, NavLink, Route, Routes, useLocation, useNavigate } from 'react-router-dom'

import Logo from '../components/Logo.jsx'
import { IconClasses, IconClose, IconDocRecent, IconHome, IconMenu, IconReports, IconSettings, IconSparkles } from '../components/icons/Icons.jsx'
import { currentOperator, logout, onSessionChange } from './api.js'
import AIPage from './CreditsPage.jsx'
import BillingPage from './BillingPage.jsx'
import HomePage from './HomePage.jsx'
import SystemPage from './SystemPage.jsx'
import { ConfirmProvider } from './Confirm.jsx'
import LoginView from './LoginView.jsx'
import NewSchoolPage from './NewSchoolPage.jsx'
import ProposalEditor from './ProposalEditor.jsx'
import ProposalsPage from './ProposalsPage.jsx'
import SchoolPage from './SchoolPage.jsx'
import SchoolsPage from './SchoolsPage.jsx'
import StatementPage from './StatementPage.jsx'
import '../components/ui.css'
import '../components/Sidebar.css'
import './backoffice.css'
import './page.css'
import './proposals.css'

/** Itens do menu lateral do backoffice: uma pergunta por item. */
const MENU = [
  { id: 'inicio', to: '/inicio', label: 'Início', Icon: IconHome, end: true },
  { id: 'escolas', to: '/escolas', label: 'Escolas', Icon: IconClasses, end: true },
  { id: 'propostas', to: '/propostas', label: 'Propostas', Icon: IconDocRecent, end: true },
  { id: 'financeiro', to: '/financeiro', label: 'Financeiro', Icon: IconReports, end: true },
  { id: 'ia', to: '/ia', label: 'IA', Icon: IconSparkles, end: true },
  { id: 'sistema', to: '/sistema', label: 'Sistema', Icon: IconSettings, end: true },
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
            <Route index element={<Navigate to="inicio" replace />} />
            <Route path="inicio" element={<HomePage />} />
            <Route path="escolas" element={<SchoolsPage />} />
            <Route path="escolas/nova" element={<NewSchoolPage />} />
            <Route path="escolas/:id/extrato" element={<StatementPage />} />
            <Route path="escolas/:id/*" element={<SchoolPage />} />
            <Route path="propostas" element={<ProposalsPage />} />
            <Route path="propostas/nova" element={<ProposalEditor />} />
            <Route path="propostas/:id" element={<ProposalEditor />} />
            <Route path="ia" element={<AIPage />} />
            <Route path="financeiro" element={<BillingPage />} />
            {/* Módulos saiu do backoffice (SPEC-024): níveis e preços ficam em Propostas. */}
            <Route path="modulos" element={<Navigate to="/propostas" replace />} />
            <Route path="sistema" element={<SystemPage />} />
            {/* Endereços antigos (menu de 7 itens): levam para a tela nova. */}
            <Route path="painel" element={<Navigate to="/inicio" replace />} />
            <Route path="creditos" element={<Navigate to="/ia" replace />} />
            <Route path="qualidade-ia" element={<Navigate to="/ia?aba=qualidade" replace />} />
            <Route path="auditoria" element={<Navigate to="/sistema?aba=auditoria" replace />} />
            <Route path="saude" element={<Navigate to="/sistema" replace />} />
            <Route path="*" element={<Navigate to="inicio" replace />} />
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
  const inSchool = pathname.startsWith('/escolas/')
  const inProposal = pathname.startsWith('/propostas/')
  const signOut = async () => {
    await logout()
    navigate('/', { replace: true })
  }
  return (
    <aside id="bo-sidebar" className="sidebar bo__sidebar">
      <div className="sidebar__brand">
        <button type="button" className="bo__iconbtn bo__menuclose" aria-label="Fechar menu" onClick={onClose}>
          <IconClose aria-hidden="true" />
        </button>
        <NavLink to="/inicio" aria-label="Início do backoffice" className="bo__brand">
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
                className={({ isActive }) => `nav-item${isActive || (id === 'escolas' && inSchool) || (id === 'propostas' && inProposal) ? ' nav-item--active' : ''}`}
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
