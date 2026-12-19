import { useAuth } from '../hooks/useAuth.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { hasFeature } from '../lib/modules.js'
import '../pages/ModulePages.css'

/**
 * Rota atrás de uma feature flag da escola (SPEC-023 D-07). Sem a flag, o link
 * direto avisa que o recurso ainda não foi liberado. O bloqueio de verdade é
 * do backend (403 literacy_writing_disabled).
 */
export default function RequireFeature({ feature, children }) {
  const { user } = useAuth()
  if (hasFeature(user, feature)) return children
  return <FeatureUnavailablePage />
}

function FeatureUnavailablePage() {
  useDocumentTitle('Ainda não liberado')
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Ainda não liberado para a sua escola</h1>
          <p className="page-head__subtitle">Este recurso está sendo liberado escola por escola. Quando chegar a vez da sua, ele aparece no menu.</p>
        </div>
      </header>
    </div>
  )
}
