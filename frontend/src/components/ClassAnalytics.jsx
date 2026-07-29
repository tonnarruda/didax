import Sparkline from './Sparkline.jsx'
import { analytics } from '../data/mock.js'
import './ClassAnalytics.css'

/** 6.8 Analytics — cada card abre o relatório detalhado. */
export default function ClassAnalytics() {
  return (
    <section className="card analytics">
      <header className="panel-head">
        <h2 className="panel-head__title">
          Análise da turma {analytics.turma}
        </h2>
        <button type="button" className="panel-head__link">
          Ver relatório completo
        </button>
      </header>

      <div className="analytics__grid">
        {analytics.cards.map((c) => (
          <button key={c.id} type="button" className="stat">
            <span className="stat__label">{c.label}</span>

            <span className="stat__row">
              <span
                className={[
                  'stat__value',
                  c.valorPequeno ? 'stat__value--sm' : '',
                  c.tone === 'negative' ? 'stat__value--negative' : '',
                ]
                  .filter(Boolean)
                  .join(' ')}
              >
                {c.valor}
              </span>
              {c.serie && (
                <Sparkline
                  serie={c.serie}
                  tone={c.tone === 'negative' ? 'negative' : 'positive'}
                />
              )}
            </span>

            <span className="stat__foot">{c.rodape}</span>
          </button>
        ))}
      </div>
    </section>
  )
}
