import { useNavigate } from 'react-router-dom'

import { getHome } from '../api/home.js'
import GreetingPanel from '../components/GreetingPanel.jsx'
import UpcomingEvents from '../components/UpcomingEvents.jsx'
import RecentContent from '../components/RecentContent.jsx'
import NextSteps from '../components/NextSteps.jsx'
import ReturnedPlans from '../components/ReturnedPlans.jsx'
import TucoTipBanner from '../components/TucoTip.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import LetramentoShortcut from '../components/LetramentoShortcut.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useModules } from '../hooks/useModules.js'
import { Module } from '../lib/modules.js'
import './HomePage.css'

/**
 * PRD-001 — Home do Professor.
 * Dados de negócio via GET /v1/home.
 */
export default function HomePage() {
  const navigate = useNavigate()
  // Cada bloco é de um recurso (DIDAX-COM-004): recentes são planos e
  // avaliações; o próximo passo, de correção ou intervenções; a dica leva a planos.
  const { hasModule } = useModules()
  const contentOn = hasModule([Module.planejamento, Module.avaliacoes])
  const stepsOn = hasModule([Module.correcao, Module.intervencoes])
  const tipOn = hasModule(Module.planejamento)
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
    <div className={`home home--teacher${stepsOn && contentOn ? ' home--pair' : ''}`}>
      {/* A ordem aqui é a do computador, que é a do Tab. No celular, o CSS põe
          as turmas logo abaixo da saudação (F-03). */}
      <GreetingPanel onAction={onQuickAction} />
      <UpcomingEvents events={data?.upcoming_events ?? []} />
      {/* A análise de uma turma, que ficava aqui, é uma aba de Relatórios (F-03). */}
      <ReturnedPlans plans={data?.returned_plans} />
      {contentOn && <RecentContent items={data?.recent ?? data?.continue_items ?? []} />}
      {stepsOn && <NextSteps />}

      <LetramentoShortcut />

      {tipOn && <TucoTipBanner tip={data?.tip} onCta={onTipCta} />}
    </div>
  )
}
