import AIBudgetCard from '../components/AIBudgetCard.jsx'
import GreetingPanel from '../components/GreetingPanel.jsx'
import IndicatorsDashboard from '../components/IndicatorsDashboard.jsx'
import LetramentoShortcut from '../components/LetramentoShortcut.jsx'
import PendingInterventions from '../components/PendingInterventions.jsx'
import { useModules } from '../hooks/useModules.js'
import { Module } from '../lib/modules.js'
import './HomePage.css'
import './HomeCoordinatorPage.css'

/**
 * Tela inicial da direção (F1-11): visão estratégica da escola, só leitura.
 * Visão geral, evolução por bimestre, desempenho por série e por disciplina,
 * comparação entre turmas e conteúdos difíceis, todos do serviço único de
 * indicadores (F1-08), no período atual ou no ano todo.
 */
export default function HomeDirectorPage() {
  // Sem Painéis (plano avulso, DIDAX-COM-004), a visão da escola não existe.
  const panelsOn = useModules().hasModule(Module.paineis)
  return (
    <div className="home home--coordinator">
      <GreetingPanel actions={[]} subtitle="A escola em números: evolução no ano, séries, disciplinas e turmas com mais alunos abaixo da média mínima." />
      <AIBudgetCard />
      <PendingInterventions />
      {panelsOn && <IndicatorsDashboard variant="director" title="Visão da escola" />}
      <LetramentoShortcut />
    </div>
  )
}
