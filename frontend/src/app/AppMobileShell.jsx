import { useState } from 'react'
import { NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'

import AIQuotaBanner from '../components/AIQuotaBanner.jsx'
import { IconAssessment, IconCorrections, IconHome, IconLessonPlan, IconPlus } from '../components/icons/Icons.jsx'
import { AICreditsProvider } from '../hooks/useAICredits.jsx'
import { RoleProvider } from '../hooks/useRole.jsx'
import AppProfileButton from './AppProfileButton.jsx'
import AppSheet from './AppSheet.jsx'
import './AppMobile.css'
import './AppScreens.css'

/** Abas do app, na ordem da barra; o Criar fica no meio (CREATE_AT). */
export const APP_TABS = [
  { to: '/', label: 'Início', Icon: IconHome, end: true },
  { to: '/planos', label: 'Planos', Icon: IconLessonPlan },
  { to: '/avaliacoes', label: 'Provas', Icon: IconAssessment },
  { to: '/correcoes', label: 'Correção', Icon: IconCorrections },
]
const CREATE_AT = 2

/** O que o botão Criar oferece: as três criações do app. */
export const CREATE_ACTIONS = [
  { to: '/planos/novo', label: 'Plano de aula', desc: 'A IA monta o plano alinhado à BNCC.', Icon: IconLessonPlan, tone: 'violet' },
  { to: '/avaliacoes/novo?gerar=1', label: 'Prova com IA', desc: 'Questões prontas para revisar.', Icon: IconAssessment, tone: 'teal' },
  { to: '/correcoes?fotografar=1', label: 'Corrigir por foto', desc: 'Fotografe as folhas com QR Code.', Icon: IconCorrections, tone: 'amber' },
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
 * Casca do app do professor (Capacitor): abas embaixo com o Criar no meio no
 * celular, trilho lateral no tablet (a partir de 768px). No Início o topo é o
 * próprio painel de boas-vindas; nas outras telas, uma barra com logo e perfil.
 */
export default function AppMobileShell() {
  const { pathname } = useLocation()
  const navigate = useNavigate()
  const [creating, setCreating] = useState(false)
  const home = pathname === '/'

  const create = (to) => {
    setCreating(false)
    navigate(to)
  }

  return (
    <RoleProvider>
      <AICreditsProvider>
        <div className={`mapp${home ? ' mapp--home' : ''}`}>
          {!home && (
            <header className="mapp__top">
              <img className="mapp__logo" src="/didax-logo.png" alt="Didax" />
              <span className="mapp__spacer" />
              <AppProfileButton />
            </header>
          )}
          <nav className="mapp__nav" aria-label="Navegação do app">
            {APP_TABS.slice(0, CREATE_AT).map((t) => <Tab key={t.to} {...t} />)}
            <button type="button" className="mapp__create" aria-haspopup="dialog" onClick={() => setCreating(true)}>
              <span className="mapp__create-btn"><IconPlus aria-hidden="true" /></span>
              <span>Criar</span>
            </button>
            {APP_TABS.slice(CREATE_AT).map((t) => <Tab key={t.to} {...t} />)}
          </nav>
          <main className="mapp__content">
            <AIQuotaBanner />
            <Outlet />
          </main>
          {creating && (
            <AppSheet title="O que vamos criar?" onClose={() => setCreating(false)}>
              <ul className="mapp-create">
                {CREATE_ACTIONS.map(({ to, label, desc, Icon, tone }) => (
                  <li key={to}>
                    <button type="button" className="mapp-sheet__item" onClick={() => create(to)}>
                      <span className={`mapp-space__tile mapp-space__tile--${tone}`}><Icon aria-hidden="true" /></span>
                      <span className="mapp-space__text">
                        <strong>{label}</strong>
                        <span>{desc}</span>
                      </span>
                    </button>
                  </li>
                ))}
              </ul>
            </AppSheet>
          )}
        </div>
      </AICreditsProvider>
    </RoleProvider>
  )
}
