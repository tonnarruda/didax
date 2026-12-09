import { Fragment, useCallback, useEffect, useState } from 'react'

import { IconHistory } from '../components/icons/Icons.jsx'
import { getOpsEvents, getOpsSummary } from './api.js'
import { FAILURE_LABEL, formatCount, formatDateTime, formatUptime, REFUSAL_LABEL, ROLE_LABEL, STATUS_LABEL } from './format.js'

const WINDOWS = [
  { hours: 1, label: 'Última hora' },
  { hours: 24, label: 'Últimas 24 horas' },
  { hours: 168, label: 'Últimos 7 dias' },
]

/**
 * Saúde do sistema (F0-07), aba de Sistema: se a API e o banco respondem, numa
 * linha, e as falhas da API agrupadas por causa. O código da requisição é o
 * que o professor vê na mensagem de erro. Os pedidos recusados (4xx) ficam
 * recolhidos e sem as sessões vencidas: um a um são uso normal, o que importa
 * é o pico.
 */
export default function HealthTab() {
  const [hours, setHours] = useState(24)
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const load = useCallback(() => {
    setLoading(true)
    setError('')
    getOpsSummary(hours)
      .then(setData)
      .catch((err) => {
        // Sem dados velhos na tela: com o banco fora, o resumo antigo diria
        // "API e banco respondendo" logo abaixo do aviso.
        setData(null)
        setError(err.status === 503 ? `Banco fora do ar: ${err.message}.` : err.message)
      })
      .finally(() => setLoading(false))
  }, [hours])
  useEffect(load, [load])

  return (
    <>
      <div className="bo-toolbar">
        <select className="select" aria-label="Janela de tempo" value={hours} onChange={(e) => setHours(Number(e.target.value))}>
          {WINDOWS.map((w) => (
            <option key={w.hours} value={w.hours}>
              {w.label}
            </option>
          ))}
        </select>
        <button type="button" className="btn btn--ghost" onClick={load} disabled={loading}>
          <IconHistory aria-hidden="true" /> {loading ? 'Atualizando…' : 'Atualizar'}
        </button>
      </div>
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      {!data && !error && <p className="bo__muted">Carregando…</p>}
      {data && <HealthBody data={data} hours={hours} />}
    </>
  )
}

function HealthBody({ data, hours }) {
  const db = data.database ?? {}
  const groups = data.groups ?? []
  const window = WINDOWS.find((w) => w.hours === hours)?.label.toLowerCase() ?? ''
  return (
    <>
      <p className={`bo-status ${db.ok ? 'bo-status--ok' : 'bo-status--down'}`} data-testid="health-db">
        <span className="bo-status__dot" aria-hidden="true" />
        <span>
          <strong>{db.ok ? 'API e banco respondendo' : 'O banco não respondeu'}</strong>
          {' · '}no ar há {formatUptime(data.uptime_seconds)}
          {db.ok ? ` · banco em ${formatCount(db.latency_ms)} ms` : db.error ? ` · ${db.error}` : ''}
          {data.version ? ` · versão ${data.version.slice(0, 7)}` : ''}
        </span>
      </p>
      {data.dropped_events > 0 && (
        <p className="bo__alert" role="alert">
          {formatCount(data.dropped_events)} falha(s) não chegaram ao banco desde o último deploy: a lista abaixo está incompleta.
        </p>
      )}

      <section className="bo-section" aria-labelledby="health-failures">
        <div className="bo-section__head">
          <h2 id="health-failures" className="bo-section__title">
            Falhas da API {groups.length > 0 && <span className="bo__muted">· {formatCount(data.errors_total)} {window}</span>}
          </h2>
          {groups.length > 0 && <span className="bo-section__sub">Abra uma linha para ver as ocorrências.</span>}
        </div>
        {groups.length === 0 ? (
          <p className="bo__empty bo__empty--inline">Nenhuma falha da API {window}.</p>
        ) : (
          <FailureTable groups={groups} hours={hours} />
        )}
      </section>

      {data.client_errors && <RefusalPanel rows={data.client_errors} window={window} />}
    </>
  )
}

/** Recusa de sessão (401): o app renova sozinho; um a um, é uso normal. */
const isSessionRefusal = (r) => r.status === 401

function RefusalPanel({ rows, window }) {
  const [showSession, setShowSession] = useState(false)
  const session = rows.filter(isSessionRefusal)
  const shown = showSession ? rows : rows.filter((r) => !isSessionRefusal(r))
  const total = shown.reduce((n, r) => n + r.count, 0)
  return (
    <details className="bo-fold" data-testid="refusals">
      <summary className="bo-fold__summary">
        Pedidos recusados (4xx) <span className="bo__muted">· {formatCount(total)} {window}</span>
      </summary>
      <div className="bo-fold__body">
        <p className="bo-section__sub">Contados por rota e motivo, do mais frequente. Um a um são uso normal (validação, permissão); preocupe-se com picos.</p>
        {session.length > 0 && (
          <label className="bo__check">
            <input type="checkbox" checked={showSession} onChange={(e) => setShowSession(e.target.checked)} />
            Mostrar sessões vencidas ({formatCount(session.reduce((n, r) => n + r.count, 0))})
          </label>
        )}
        {shown.length === 0 ? (
          <p className="bo__empty bo__empty--inline">Nenhum pedido recusado {window}.</p>
        ) : (
          <div className="bo__tablewrap">
            <table className="bo__table bo__table--cards" aria-label="Pedidos recusados">
              <thead>
                <tr>
                  <th>Rota</th>
                  <th>Motivo</th>
                  <th className="num">Pedidos</th>
                  <th className="num">Escolas</th>
                  <th>Último</th>
                </tr>
              </thead>
              <tbody>
                {shown.map((r) => (
                  <tr key={`${r.method}|${r.route}|${r.status}|${r.code}`}>
                    <td data-primary>
                      <code className="bo__mono bo__route">{r.route.startsWith('(') ? `${r.method} ${r.route}` : routeWithBreaks(r.route)}</code>
                    </td>
                    <td data-label="Motivo">
                      <strong>{REFUSAL_LABEL[r.code] ?? STATUS_LABEL[r.status] ?? (r.code || 'Recusado')}</strong> · {r.status}
                    </td>
                    <td data-label="Pedidos" className="num">
                      {formatCount(r.count)}
                    </td>
                    <td data-label="Escolas" className="num">
                      {formatCount(r.schools)}
                    </td>
                    <td data-label="Último" className="bo__nowrap">
                      {formatDateTime(r.last_at)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </details>
  )
}

function FailureTable({ groups, hours }) {
  const [open, setOpen] = useState('')
  return (
    <div className="bo__tablewrap">
      <table className="bo__table bo__table--cards" aria-label="Falhas por causa">
        <thead>
          <tr>
            <th>Rota</th>
            <th>Erro</th>
            <th className="num">Ocorrências</th>
            <th className="num">Escolas afetadas</th>
            <th>Última ocorrência</th>
          </tr>
        </thead>
        <tbody>
          {groups.map((g) => {
            const isOpen = open === g.fingerprint
            return (
              <Fragment key={g.fingerprint}>
                <tr
                  className="bo__row-click"
                  tabIndex={0}
                  aria-expanded={isOpen}
                  onClick={() => setOpen(isOpen ? '' : g.fingerprint)}
                  onKeyDown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), setOpen(isOpen ? '' : g.fingerprint))}
                >
                  <td data-primary><code className="bo__mono bo__route">{routeWithBreaks(g.route)}</code></td>
                  <td data-label="Erro">
                    <strong>{FAILURE_LABEL[g.code] ?? g.code}</strong> · {g.status}
                    {g.message && <span className="bo__muted bo__block">{g.message}</span>}
                  </td>
                  <td data-label="Ocorrências" className="num">{formatCount(g.count)}</td>
                  <td data-label="Escolas afetadas" className="num">{formatCount(g.schools)}</td>
                  <td data-label="Última ocorrência" className="bo__nowrap">{formatDateTime(g.last_at)}</td>
                </tr>
                {isOpen && (
                  <tr className="bo__ops-detail">
                    <td colSpan={5}>
                      <FailureEvents fingerprint={g.fingerprint} hours={hours} />
                    </td>
                  </tr>
                )}
              </Fragment>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}

function FailureEvents({ fingerprint, hours }) {
  const [items, setItems] = useState(null)
  const [error, setError] = useState('')
  useEffect(() => {
    getOpsEvents(fingerprint, hours).then(setItems).catch((err) => setError(err.message))
  }, [fingerprint, hours])
  if (error) return <p className="bo__alert" role="alert">{error}</p>
  if (items === null) return <p className="bo__muted">Carregando ocorrências…</p>
  return (
    <div className="bo__ops-events">
      <h3 className="bo__ops-events-title">
        Ocorrências <span className="bo__muted">({formatCount(items.length)}, da mais recente para a mais antiga)</span>
      </h3>
      <table className="bo__table bo__table--cards bo__ops-events-table" aria-label="Ocorrências da causa">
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
          {items.map((e) => (
            <Fragment key={`${e.request_id}-${e.at}`}>
              <tr>
                <td data-primary className="bo__nowrap">{formatDateTime(e.at)}</td>
                <td data-label="Código da requisição" className="bo__nowrap"><code className="bo__mono bo__reqid">{e.request_id || '—'}</code></td>
                <td data-label="Escola">
                  {e.school_id ? (e.school_name || e.school_id) : <span className="bo__muted">Sem escola (rota pública ou do operador)</span>}
                </td>
                <td data-label="Papel">{e.role ? (ROLE_LABEL[e.role] ?? e.role) : <span className="bo__muted">—</span>}</td>
                <td data-label="Causa técnica" className="bo__ops-cause-cell">
                  {e.cause_detail || e.cause_type ? (
                    <>
                      <code className="bo__mono bo__ops-cause-text">{e.cause_detail || e.cause_type}</code>
                      {e.cause_detail && e.cause_type && <span className="bo__muted bo__block">tipo {e.cause_type}</span>}
                    </>
                  ) : (
                    <span className="bo__muted">—</span>
                  )}
                </td>
              </tr>
              {e.stack && (
                <tr>
                  <td colSpan={5}>
                    <details className="bo__ops-stack">
                      <summary>Rastro da pilha</summary>
                      <pre>{e.stack}</pre>
                    </details>
                  </td>
                </tr>
              )}
            </Fragment>
          ))}
        </tbody>
      </table>
    </div>
  )
}

/** A rota quebra de linha nas barras, nunca no meio de uma palavra. */
function routeWithBreaks(route = '') {
  const parts = route.split('/')
  return parts.map((part, i) => (
    <Fragment key={i}>
      {part}
      {i < parts.length - 1 && <>/<wbr /></>}
    </Fragment>
  ))
}
