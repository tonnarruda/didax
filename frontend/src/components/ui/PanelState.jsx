import { Button } from './Button.jsx'
import { Icon } from './Icon.jsx'
import { Spinner } from './Spinner.jsx'
import './PanelState.css'

/**
 * Estado de uma área sem conteúdo útil: loading, empty, error ou forbidden.
 * Diz o que aconteceu e o que fazer; action é o próximo passo (uma só).
 */
export function PanelState({ kind, title, children, action }) {
  return (
    <div className="panel-state" role={kind === 'error' ? 'alert' : undefined}>
      {kind === 'loading' ? (
        <Spinner size="lg" label={title ?? 'Carregando'} />
      ) : (
        <span className={`panel-state__icon panel-state__icon--${kind}`}>
          <Icon name={kind === 'empty' ? 'sparkle' : kind === 'forbidden' ? 'info' : 'alert'} size={24} />
        </span>
      )}
      {kind !== 'loading' && title && <p className="panel-state__title">{title}</p>}
      {children && <div className="panel-state__body">{children}</div>}
      {action}
    </div>
  )
}

/** "Carregar mais" da paginação por cursor (SPEC-004 FR-75): some quando não há próxima página. */
export function LoadMore({ hasMore, loading, onLoad }) {
  if (!hasMore) return null
  return (
    <div className="load-more">
      <Button onClick={onLoad} loading={loading}>
        Carregar mais
      </Button>
    </div>
  )
}
