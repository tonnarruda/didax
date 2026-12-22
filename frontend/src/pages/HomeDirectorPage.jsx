import AIBudgetCard from '../components/AIBudgetCard.jsx'
import GreetingPanel from '../components/GreetingPanel.jsx'
import IndicatorsDashboard from '../components/IndicatorsDashboard.jsx'
import './HomePage.css'
import './HomeCoordinatorPage.css'

/**
 * Tela inicial da direção (F1-11): visão estratégica da escola, só leitura.
 * Visão geral, evolução por bimestre, desempenho por série e por disciplina,
 * comparação entre turmas e conteúdos difíceis, todos do serviço único de
 * indicadores (F1-08), no período atual ou no ano todo.
 */
export default function HomeDirectorPage() {
  return (
    <div className="home home--coordinator">
      <GreetingPanel actions={[]} subtitle="A escola em números: evolução no ano, séries, disciplinas e turmas que precisam de atenção." />
      <AIBudgetCard />
      <IndicatorsDashboard variant="director" title="Visão da escola" />
    </div>
  )
}
