import { Link } from 'react-router-dom'
import { PanelEmpty } from './PanelState.jsx'
import './IndicatorsDashboard.css'

/** Painel de indicadores da coordenação e da direção. */
export default function IndicatorsDashboard({ title = 'Indicadores' }) {
  return (
    <section className="card indicators" aria-label={title}>
      <header className="indicators__head">
        <div>
          <h2 className="indicators__title">{title}</h2>
        </div>
        <div className="indicators__tools">
          <Link className="panel-head__link" to="/relatorios">Ver relatórios</Link>
        </div>
      </header>
      <PanelEmpty message="Ainda não há notas neste período." />
    </section>
  )
}
