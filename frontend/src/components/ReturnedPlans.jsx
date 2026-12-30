import { Link } from 'react-router-dom'

import { useRole } from '../hooks/useRole.jsx'
import { Banner } from './ui.jsx'
import './NextSteps.css'

const SHOWN = 3

/** Planos que a coordenação devolveu, até o professor reenviar (F-03). */
export default function ReturnedPlans({ plans = [] }) {
  const { href } = useRole()
  if (plans.length === 0) return null
  const more = plans.length - SHOWN
  return (
    <div className="returned" data-testid="returned-plans">
      {plans.slice(0, SHOWN).map((p) => (
        <Banner key={p.id} tone="warning">
          <p>A coordenação devolveu o plano “{p.title || 'Sem título'}”. <Link className="banner__inline" to={href(`/planos/${p.id}`)}>Ajustar o plano</Link></p>
          {p.comment && <p className="returned__comment">{p.comment}</p>}
        </Banner>
      ))}
      {more > 0 && <p><Link className="panel-head__link" to={href('/planos')}>{more === 1 ? 'Mais 1 plano devolvido' : `Mais ${more} planos devolvidos`}</Link></p>}
    </div>
  )
}
