import { EmptyState, ErrorState, LoadingState } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatDateTime } from '@/utils/format'
import { supportApi } from '../services/api'
import { redact } from '../services/redact'
import { APP_ROLE_LABELS } from '../types'

/** Ocorrências de uma causa, da mais recente para a mais antiga. */
export function ErrorEvents({ fingerprint, hours }: { fingerprint: string; hours: number }) {
  const state = useAsync(() => supportApi.events(fingerprint, hours), [fingerprint, hours])
  if (state.loading && !state.data) return <LoadingState label="Carregando ocorrências…" />
  if (state.error) return <ErrorState message={state.error} onRetry={state.reload} />
  const items = state.data ?? []
  if (!items.length) return <EmptyState title="Sem ocorrências" message="Nenhuma ocorrência desta causa na janela escolhida." />
  return (
    <div className="table-wrap">
      <table className="table" aria-label="Ocorrências da causa">
        <thead>
          <tr>
            <th>Quando</th>
            <th>Código da requisição</th>
            <th>Escola</th>
            <th>Papel</th>
            <th>Causa técnica</th>
          </tr>
        </thead>
        <tbody>
          {items.map((e, i) => (
            <tr key={`${e.request_id}-${e.at}-${i}`}>
              <td style={{ whiteSpace: 'nowrap' }}>{formatDateTime(e.at)}</td>
              <td>
                <code>{e.request_id || '—'}</code>
              </td>
              <td>{e.school_id ? e.school_name || e.school_id : <span className="muted">Sem escola (rota pública ou do operador)</span>}</td>
              <td>{e.role ? (APP_ROLE_LABELS[e.role] ?? e.role) : <span className="muted">—</span>}</td>
              <td>
                {e.cause_detail || e.cause_type ? (
                  <>
                    <code style={{ whiteSpace: 'pre-wrap', wordBreak: 'break-word' }}>{redact(e.cause_detail || e.cause_type)}</code>
                    {e.cause_detail && e.cause_type && <span className="cell-sub">tipo {e.cause_type}</span>}
                  </>
                ) : (
                  <span className="muted">—</span>
                )}
                {e.stack && (
                  <details>
                    <summary>Rastro da pilha</summary>
                    <pre style={{ whiteSpace: 'pre-wrap', fontSize: 12, maxHeight: 280, overflow: 'auto' }}>{redact(e.stack)}</pre>
                  </details>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
