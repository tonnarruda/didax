import { Link } from 'react-router-dom'

import * as fluency from '../api/fluency.js'
import { Banner, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { TIER_LABEL } from '../lib/fluency.js'
import './FluencyPages.css'

export default function FluencyCoordPage() {
  const { href } = useRole()
  const { user } = useAuth()
  const canCurate = user?.role === 'administrador' || user?.role === 'diretor'
  const dash = useAsync((signal) => fluency.dashboard(undefined, signal))
  const data = dash.data || {}
  const tiers = data.tiers || {}

  return (
    <div className="flu-page">
      <h1>Fluência Leitora</h1>
      <p>Cobertura e distribuição nas 4 faixas, sem ranking de alunos.</p>
      {canCurate && (
        <p>
          <Link to={href('/fluencia/textos')}>Curadoria de textos</Link>
        </p>
      )}
      {dash.loading && <Spinner />}
      {data.cost_alert === 'budget_warning' && <Banner tone="warning">O uso de IA passou de 80% do teto da janela.</Banner>}
      {data.cost_alert === 'budget_blocked' && <Banner tone="danger">O teto de créditos de IA da janela foi atingido.</Banner>}
      <div className="flu-metrics">
        <div className="flu-card">Sessões {data.sessions ?? 0}</div>
        <div className="flu-card">Consolidadas {data.consolidated ?? 0}</div>
        {Object.entries(TIER_LABEL).map(([key, label]) => (
          <div className="flu-card" key={key}>{label}: {tiers[key] || 0}</div>
        ))}
      </div>
      <section className="flu-card">
        <h2>Evolução por janela</h2>
        {(data.evolution || []).length === 0 && <p>Ainda não há janelas com leitura.</p>}
        <ul>
          {(data.evolution || []).map((row) => (
            <li key={row.window_id}>
              {row.window_id}: {row.sessions} sessões · {row.consolidated} consolidadas
            </li>
          ))}
        </ul>
      </section>
    </div>
  )
}
