import { NavLink, Outlet } from 'react-router-dom'

import AIQuotaBanner from '../components/AIQuotaBanner.jsx'
import { IconAssessment, IconCorrections, IconHome, IconLessonPlan, IconQuestionBank } from '../components/icons/Icons.jsx'
import { useConfirm } from '../components/Confirm.jsx'
import { AICreditsProvider } from '../hooks/useAICredits.jsx'
import { useAuth } from '../hooks/useAuth.jsx'
import { RoleProvider } from '../hooks/useRole.jsx'
import './AppMobile.css'

/** Abas do app do professor, na ordem da barra. */
export const APP_TABS = [
  { to: '/', label: 'Início', Icon: IconHome, end: true },
  { to: '/planos', label: 'Planos', Icon: IconLessonPlan },
  { to: '/avaliacoes', label: 'Provas', Icon: IconAssessment },
  { to: '/banco-de-questoes', label: 'Questões', Icon: IconQuestionBank },
  { to: '/correcoes', label: 'Correção', Icon: IconCorrections },
]

/**
 * Casca do app do professor (Capacitor): barra de abas embaixo no celular e
 * trilho lateral no tablet (CSS, a partir de 768px). Só as telas do escopo do
 * app; o resto do Didax segue no navegador.
 */
export default function AppMobileShell() {
  const { user, logout } = useAuth()
  const confirm = useConfirm()
  const leave = async () => {
    const ok = await confirm({ title: 'Sair do Didax?', message: 'Você vai precisar entrar de novo neste aparelho.', confirmLabel: 'Sair' })
    if (ok) await logout()
  }
  return (
    <RoleProvider>
      <AICreditsProvider>
        <div className="mapp">
          <header className="mapp__top">
            <img className="mapp__logo" src="/didax-logo.png" alt="Didax" />
            <span className="mapp__who">{user?.display_name || user?.name}</span>
            <button type="button" className="mapp__leave" onClick={leave}>Sair</button>
          </header>
          <nav className="mapp__nav" aria-label="Navegação do app">
            {APP_TABS.map(({ to, label, Icon, end }) => (
              <NavLink key={to} to={to} end={end} className={({ isActive }) => `mapp__tab${isActive ? ' is-active' : ''}`}>
                <Icon aria-hidden="true" />
                <span>{label}</span>
              </NavLink>
            ))}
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
