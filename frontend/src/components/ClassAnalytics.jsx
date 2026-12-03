import { useNavigate } from 'react-router-dom'

import Sparkline from './Sparkline.jsx'
import { PanelEmpty } from './PanelState.jsx'
import { useRole } from '../hooks/useRole.jsx'
import './ClassAnalytics.css'
import { scoreLabel } from '../lib/format.js'

/** Analytics de turmas — Home do professor e do coordenador. */
export default function ClassAnalytics({ analytics, title = 'Análise das turmas' }) {
  const navigate = useNavigate()
  const { href } = useRole()
  const atRisk = analytics?.at_risk_students ?? []
  const hard = analytics?.hard_topics ?? []
  const evolution = analytics?.class_evolution ?? []
  const serie = evolution.map((p) => p.value)
  const reportsPath = href('/relatorios')

  const cards = [
    {
      id: 'avg',
      label: 'Desempenho médio',
      valor: scoreLabel(analytics?.avg_score),
      rodape: 'Média dos alunos no ano letivo',
      serie: serie.length > 1 ? serie : null,
      tone: 'positive',
    },
    {
      id: 'risk',
      label: 'Alunos em atenção',
      valor: String(atRisk.length),
      rodape: atRisk.length ? `Média abaixo de ${scoreLabel(analytics?.min_grade ?? 6)}` : 'Nenhum no momento',
      tone: atRisk.length ? 'negative' : 'positive',
    },
    {
      id: 'hard',
      label: 'Conteúdos difíceis',
      valor: hard[0] || '—',
      valorPequeno: true,
      rodape: hard.length > 1 ? `+${hard.length - 1} temas` : 'Com base nas notas',
      tone: hard.length ? 'negative' : 'positive',
    },
  ]

  return (
    <section className="card analytics">
      <header className="panel-head">
        <h2 className="panel-head__title">{title}</h2>
        <button type="button" className="panel-head__link" onClick={() => navigate(reportsPath)}>
          Ver relatório completo
        </button>
      </header>

      {!analytics ? (
        <PanelEmpty message="Sem dados de desempenho ainda." />
      ) : (
        <div className="analytics__grid">
          {cards.map((c) => (
            <button
              key={c.id}
              type="button"
              className="stat"
              onClick={() => navigate(reportsPath)}
            >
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
      )}
    </section>
  )
}
