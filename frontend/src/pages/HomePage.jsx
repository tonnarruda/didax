import { useNavigate } from 'react-router-dom'

import GreetingPanel from '../components/GreetingPanel.jsx'
import UpcomingEvents from '../components/UpcomingEvents.jsx'
import RecentContent from '../components/RecentContent.jsx'
import ClassAnalytics from '../components/ClassAnalytics.jsx'
import TucoTipBanner from '../components/TucoTip.jsx'
import './HomePage.css'

/**
 * PRD-001 — Home do Professor.
 *
 * "Recentes" lê planos reais do backend; os demais painéis (eventos, analytics,
 * dica do Tuco) seguem com dados de exemplo porque os módulos de Calendário,
 * Relatórios e IA conversacional ainda não têm endpoint.
 */
export default function HomePage() {
  const navigate = useNavigate()

  const onQuickAction = (id) => {
    if (id === 'criar-plano') navigate('/planos/novo')
    else if (id === 'gerar-avaliacao') navigate('/avaliacoes')
    else if (id === 'criar-slides') navigate('/materiais')
    else navigate('/biblioteca')
  }

  return (
    <div className="home">
      <div className="home__row home__row--top">
        <GreetingPanel onAction={onQuickAction} />
        <UpcomingEvents />
      </div>

      <div className="home__row home__row--mid">
        <RecentContent />
        <ClassAnalytics />
      </div>

      <TucoTipBanner onCta={() => navigate('/planos/novo')} />
    </div>
  )
}
