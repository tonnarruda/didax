import { opsApi, type ErrorGroup } from '@/api/ops'
import { useAsync } from '@/hooks/useAsync'
import { Async, Badge, EmptyState, Modal } from '@/ui'
import { formatDateTime, formatNumber } from '@/utils/format'
import { codeLabel } from './labels'
import { redact } from './redact'
import { RequestId } from './RequestId'

const APP_ROLE_LABELS: Record<string, string> = {
  administrador: 'Administração da escola',
  diretor: 'Direção',
  coordenador: 'Coordenação',
  professor: 'Professor',
  aluno: 'Aluno',
}

/** Detalhe de um grupo de erro: ocorrências da janela, da mais recente para a mais antiga. Só leitura. */
export function ErrorGroupPanel({ group, hours, onClose }: { group: ErrorGroup; hours: number; onClose: () => void }) {
  const state = useAsync(() => opsApi.events(group.fingerprint, hours), [group.fingerprint, hours])
  return (
    <Modal side title={`${group.method} ${group.route}`} onClose={onClose}>
      <div className="stack">
        <dl className="dl">
          <dt>Status</dt>
          <dd>
            <Badge tone="danger">{group.status}</Badge> {codeLabel(group.code)}
          </dd>
          <dt>Mensagem</dt>
          <dd className="cell-message">{redact(group.message) || '—'}</dd>
          <dt>Ocorrências</dt>
          <dd>{formatNumber(group.count)}</dd>
          <dt>Escolas afetadas</dt>
          <dd>{formatNumber(group.schools)}</dd>
          <dt>Primeira</dt>
          <dd>{formatDateTime(group.first_at)}</dd>
          <dt>Última</dt>
          <dd>{formatDateTime(group.last_at)}</dd>
          <dt>Última requisição</dt>
          <dd>
            <RequestId id={group.last_request_id} />
          </dd>
        </dl>
        <h3 className="card__title">Ocorrências</h3>
        <Async state={state}>
          {(items) =>
            items.length ? (
              <ul className="event-list" aria-label="Ocorrências do grupo">
                {items.map((e, i) => (
                  <li key={`${e.request_id}-${e.at}-${i}`} className="event-item">
                    <div className="row row--between">
                      <strong>{formatDateTime(e.at)}</strong>
                      <RequestId id={e.request_id} />
                    </div>
                    <span className="small">
                      {e.school_id ? e.school_name || e.school_id : <span className="muted">Sem escola (rota pública ou do operador)</span>}
                      {e.role && ` · ${APP_ROLE_LABELS[e.role] ?? e.role}`}
                    </span>
                    {(e.cause_detail || e.cause_type) && (
                      <code className="mono small event-item__cause">
                        {redact(e.cause_detail || e.cause_type)}
                        {e.cause_detail && e.cause_type && <span className="cell-sub">tipo {e.cause_type}</span>}
                      </code>
                    )}
                    {e.stack && (
                      <details>
                        <summary>Rastro da pilha</summary>
                        <pre className="mono event-item__stack">{redact(e.stack)}</pre>
                      </details>
                    )}
                  </li>
                ))}
              </ul>
            ) : (
              <EmptyState title="Sem ocorrências" message="Nenhuma ocorrência deste grupo na janela escolhida." />
            )
          }
        </Async>
      </div>
    </Modal>
  )
}
