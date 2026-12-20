import './PanelState.css'

/**
 * Estados de painel do PRD-001 §17: carregando, erro (com nova tentativa) e
 * vazio (com ação).
 *
 * Ficam num componente só para que todo painel da home se comporte igual — um
 * painel que falha em silêncio é pior que um painel que mostra o problema.
 */

/** Skeleton de linhas, para carregamento de listas. */
export function PanelLoading({ rows = 3, label = 'Carregando…' }) {
  return (
    <div className="panel-state" role="status" aria-live="polite">
      <span className="sr-only">{label}</span>
      <ul className="skeleton" aria-hidden="true">
        {Array.from({ length: rows }, (_, i) => (
          <li key={i} className="skeleton__row">
            <span className="skeleton__tile" />
            <span className="skeleton__lines">
              <span className="skeleton__line skeleton__line--title" />
              <span className="skeleton__line skeleton__line--meta" />
            </span>
          </li>
        ))}
      </ul>
    </div>
  )
}

/**
 * Erro com nova tentativa.
 *
 * O botão só aparece quando repetir a mesma requisição pode dar outro resultado
 * — o backend informa isso em `retryable` (api.md § Erros). Oferecer "tentar de
 * novo" num 403 só faria o professor bater na mesma parede.
 */
export function PanelError({ error, onRetry }) {
  const message = error?.userMessage ?? 'Não foi possível carregar.'
  const canRetry = error?.retryable !== false && typeof onRetry === 'function'

  return (
    <div className="panel-state panel-state--error" role="alert">
      <p className="panel-state__message">{message}</p>
      {canRetry && (
        <button type="button" className="panel-state__action" onClick={onRetry}>
          Tentar novamente
        </button>
      )}
    </div>
  )
}

/** Vazio, com a ação que resolve o vazio. */
export function PanelEmpty({ message, actionLabel, onAction }) {
  return (
    <div className="panel-state panel-state--empty">
      <p className="panel-state__message">{message}</p>
      {actionLabel && onAction && (
        <button type="button" className="panel-state__action" onClick={onAction}>
          {actionLabel}
        </button>
      )}
    </div>
  )
}
