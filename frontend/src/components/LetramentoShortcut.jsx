import { Link } from 'react-router-dom'

import { useAuth } from '../hooks/useAuth.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { letramentoOn } from '../lib/modules.js'

/**
 * Atalho para o Letramento na tela inicial (DIDAX-COM-004). Escola com plano
 * avulso (só Redação ENEM, por exemplo) não tem painéis nem planos: sem este
 * cartão, a tela inicial ficaria só com a saudação.
 */
export default function LetramentoShortcut() {
  const { user } = useAuth()
  const { href, isStudent } = useRole()
  if (!letramentoOn(user)) return null
  return (
    <section className="card coord-panel" aria-label="Letramento">
      <header className="panel-head">
        <h2 className="panel-head__title">Letramento</h2>
        <Link className="panel-head__link" to={href('/letramento')}>
          Abrir o Letramento
        </Link>
      </header>
      <p className="coord-panel__empty">
        {isStudent ? 'Suas redações, leituras e a preparação para o ENEM ficam aqui.' : 'Redações, leituras e a evolução das turmas ficam no Letramento.'}
      </p>
    </section>
  )
}
