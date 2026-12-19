import { Link } from 'react-router-dom'

import { useAuth } from '../hooks/useAuth.jsx'
import { useModules } from '../hooks/useModules.js'
import { useRole } from '../hooks/useRole.jsx'
import { MODULE_DISABLED_MESSAGE } from '../lib/modules.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import '../pages/ModulePages.css'

/**
 * Rota de módulo pago (SPEC-022 MD-33). Sem o módulo, o link direto mostra
 * que o recurso não é do plano da escola, sem texto de venda. O bloqueio de
 * verdade é do backend; isto evita uma tela cheia de erros.
 */
export default function RequireModule({ module, when, children }) {
  const { hasModule } = useModules()
  const { user } = useAuth()
  // `when`: regra além do módulo (ex.: interventionsOn, módulo + flag).
  if (when ? when(user) : hasModule(module)) return children
  return <ModuleUnavailablePage />
}

export function ModuleUnavailablePage() {
  useDocumentTitle('Fora do plano da escola')
  const { basePath } = useRole()
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Recurso fora do plano da escola</h1>
          <p className="page-head__subtitle">{MODULE_DISABLED_MESSAGE}</p>
        </div>
      </header>
      <p>
        <Link to={basePath || '/'}>Voltar ao início</Link>
      </p>
    </div>
  )
}
