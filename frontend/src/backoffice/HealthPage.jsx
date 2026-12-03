import { Fragment, useCallback, useEffect, useState } from 'react'

import { IconHistory } from '../components/icons/Icons.jsx'
import { getOpsEvents, getOpsSummary } from './api.js'
import { FAILURE_LABEL, formatCount, formatDateTime, formatUptime, REFUSAL_LABEL, ROLE_LABEL, STATUS_LABEL } from './format.js'
import Kpi from './Kpi.jsx'

const WINDOWS = [
  { hours: 1, label: 'Última hora' },
  { hours: 24, label: 'Últimas 24 horas' },
  { hours: 168, label: 'Últimos 7 dias' },
]

/**
 * Saúde do sistema (F0-07): a operação acompanha aqui, sem ferramenta externa,
 * se a API e o banco respondem e quais falhas a API teve, agrupadas por causa.
 * O código da requisição é o que o professor vê na mensagem de erro. Os
 * pedidos recusados (4xx) vêm à parte, só contados: um a um são uso normal
 * (sessão vencida, validação), e o que importa é o pico.
 */
export default function HealthPage() {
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
    <section>
      <div className="bo__titlebar">
        <h1 className="bo__title">Saúde do sistema</h1>
        <div className="bo__pagebar-actions">
          <select className="select bo__panel-select" aria-label="Janela de tempo" value={hours} onChange={(e) => setHours(Number(e.target.value))}>
            {WINDOWS.map((w) => (
              <option key={w.hours} value={w.hours}>{w.label}</option>
            ))}
          </select>
          <button type="button" className="btn btn--ghost" onClick={load} disabled={loading}>
            <IconHistory aria-hidden="true" /> {loading ? 'Atualizando…' : 'Atualizar'}
          </button>
        </div>
      </div>

      {error && <p className="bo__alert" role="alert">{error}</p>}
      {!data && !error && <p className="bo__muted">Carregando…</p>}
      {data && <HealthBody data={data} hours={hours} />}
    </section>
  )
}

function HealthBody({ data, hours }) {
  const db = data.database ?? {}
  const groups = data.groups ?? []
  const window = WINDOWS.find((w) => w.hours === hours)?.label.toLowerCase() ?? ''
  return (
    <>
      <div className="bo__card bo__panel">
        <div className="bo__panel-head">
          <h2 className="bo__panel-title">Estado agora</h2>
          <span className={`bo__pill ${db.ok ? 'bo__pill--active' : 'bo__pill--suspended'}`} data-testid="health-db">
            {db.ok ? 'API e banco respondendo' : 'Banco não respondeu'}
          </span>
        </div>
        <div className="bo__kpi-tiles bo__kpi-tiles--3">
          <Kpi testid="kpi-uptime" label="API no ar há" value={formatUptime(data.uptime_seconds)} sub={`desde ${formatDateTime(data.started_at)}`} />
          <Kpi testid="kpi-db" label="Resposta do banco" value={db.ok ? `${formatCount(db.latency_ms)} ms` : 'sem resposta'} sub={db.ok ? 'ping agora' : db.error} />
          <Kpi testid="kpi-version" label="Versão no ar" value={data.version || 'desconhecida'} sub="commit do build" />
          <Kpi testid="kpi-failures" label="Falhas da API (5xx)" value={formatCount(data.errors_total)} sub={window} />
          <Kpi testid="kpi-causes" label="Causas diferentes" value={formatCount(groups.length)} sub="falhas agrupadas por rota e erro" />
          <Kpi
            testid="kpi-dropped"
            label="Registros perdidos"
            value={formatCount(data.dropped_events)}
            sub={data.dropped_events > 0 ? 'falhas que não chegaram ao banco desde o último deploy' : 'nenhum desde o último deploy'}
          />
        </div>
      </div>

      <div className="bo__card bo__panel">
        <div className="bo__panel-head">
          <h2 className="bo__panel-title">Falhas por causa (5xx)</h2>
          <span className="bo__muted">Clique numa linha para ver as ocorrências.</span>
        </div>
        {groups.length === 0 ? (
          <p className="bo__empty">Nenhuma falha da API {window}.</p>
        ) : (
          <FailureTable groups={groups} hours={hours} />
        )}
      </div>

      {data.client_errors && <RefusalPanel rows={data.client_errors} total={data.client_errors_total} window={window} />}
    </>
  )
}

function RefusalPanel({ rows, total, window }) {
  return (
    <div className="bo__card bo__panel" data-testid="refusals">
      <div className="bo__panel-head">
        <h2 className="bo__panel-title">
          Pedidos recusados (4xx) <span className="bo__muted">· {formatCount(total)} {window}</span>
        </h2>
        <span className="bo__muted">Contados por rota e motivo, do mais frequente. Sem código de requisição: um a um, são uso normal.</span>
      </div>
      {rows.length === 0 ? (
        <p className="bo__empty">Nenhum pedido recusado {window}.</p>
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
              {rows.map((r) => (
                <tr key={`${r.method}|${r.route}|${r.status}|${r.code}`}>
                  <td data-primary>
                    <code className="bo__mono bo__route">
                      {r.route.startsWith('(') ? `${r.method} ${r.route}` : routeWithBreaks(r.route)}
                    </code>
                  </td>
                  <td data-label="Motivo">
                    <strong>{REFUSAL_LABEL[r.code] ?? STATUS_LABEL[r.status] ?? (r.code || 'Recusado')}</strong> · {r.status}
                    {r.code && <span className="bo__muted bo__block">{r.code}</span>}
                  </td>
                  <td data-label="Pedidos" className="num">{formatCount(r.count)}</td>
                  <td data-label="Escolas" className="num">{formatCount(r.schools)}</td>
                  <td data-label="Último" className="bo__nowrap">{formatDateTime(r.last_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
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
