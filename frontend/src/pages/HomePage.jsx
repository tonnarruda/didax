import { useNavigate } from 'react-router-dom'

import { getHome } from '../api/home.js'
import GreetingPanel from '../components/GreetingPanel.jsx'
import UpcomingEvents from '../components/UpcomingEvents.jsx'
import RecentContent from '../components/RecentContent.jsx'
import ClassAnalysis from '../components/ClassAnalysis.jsx'
import TucoTipBanner from '../components/TucoTip.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import './HomePage.css'

/**
 * PRD-001 — Home do Professor.
 * Dados de negócio via GET /v1/home.
 */
export default function HomePage() {
  const navigate = useNavigate()
  const { data, error, loading, reload } = useAsync((signal) => getHome(signal))

  const onQuickAction = (id) => {
    if (id === 'criar-plano') navigate('/planos/novo')
    else if (id === 'gerar-avaliacao') navigate('/avaliacoes/novo?gerar=1')
    else if (id === 'criar-slides') navigate('/materiais')
    else navigate('/biblioteca')
  }

  const onTipCta = () => {
    const path = data?.tip?.cta_path
    if (path?.startsWith('/')) navigate(path)
    else navigate('/planos/novo')
  }

  if (loading) {
    return (
      <div className="home">
        <section className="card" style={{ padding: 24 }}>
          <PanelLoading rows={6} label="Carregando início" />
        </section>
      </div>
    )
  }

  if (error) {
    return (
      <div className="home">
        <section className="card" style={{ padding: 24 }}>
          <PanelError error={error} onRetry={reload} />
        </section>
      </div>
    )
  }

  return (
    <div className="home">
      <div className="home__row home__row--top">
        <GreetingPanel onAction={onQuickAction} />
        <UpcomingEvents events={data?.upcoming_events ?? []} />
      </div>

      {/* Recentes | Análise de uma turma (desempenho, atenção, conteúdo com mais erro, evolução). */}
      <div className="home__row home__row--mid">
        <RecentContent items={(data?.recent ?? data?.continue_items ?? []).slice(0, 3)} />
        <ClassAnalysis />
      </div>

      <TucoTipBanner tip={data?.tip} onCta={onTipCta} />
    </div>
  )
}
