import { useEffect, useState } from 'react'

import Pagination from '../components/Pagination.jsx'
import { usePagination } from '../hooks/usePagination.js'
import { changeText, HISTORY_ACTION, HISTORY_GROUPS, HISTORY_ORIGIN, HISTORY_ROLE, HISTORY_WINDOWS } from '../lib/history.js'
import { getSchoolHistory, listClasses } from './api.js'
import { formatDateTime } from './format.js'

/**
 * Histórico da escola (F0-06), para o suporte: o que os usuários da escola
 * mudaram em nota, publicação de avaliação, fechamento de período e
 * calendário. A aba Auditoria é a das ações dos operadores Didax.
 */
export default function SchoolHistoryTab({ schoolId }) {
  const [group, setGroup] = useState('')
  const [days, setDays] = useState(30)
  const [items, setItems] = useState(null)
  const [classNames, setClassNames] = useState({})
  const [error, setError] = useState('')
  const pager = usePagination(items ?? [], `${group}|${days}`)

  useEffect(() => {
    listClasses(schoolId)
      .then((list) => setClassNames(Object.fromEntries(list.map((c) => [c.id, c.name]))))
      .catch(() => {})
  }, [schoolId])
  useEffect(() => {
    setItems(null)
    setError('')
    getSchoolHistory(schoolId, { group, days })
      .then(setItems)
      .catch((err) => setError(err.message))
  }, [schoolId, group, days])

  return (
    <>
      <div className="bo__filters">
        <select className="select bo__panel-select" aria-label="Tipo de alteração" value={group} onChange={(e) => setGroup(e.target.value)}>
          {HISTORY_GROUPS.map((g) => (
            <option key={g.value} value={g.value}>{g.label}</option>
          ))}
        </select>
        <select className="select bo__panel-select" aria-label="Período" value={days} onChange={(e) => setDays(Number(e.target.value))}>
          {HISTORY_WINDOWS.map((w) => (
            <option key={w.value} value={w.value}>{w.label}</option>
          ))}
        </select>
      </div>
      {error && <p className="bo__alert" role="alert">{error}</p>}
      {!error && items === null && <p className="bo__muted">Carregando…</p>}
      {items && items.length === 0 && <p className="bo__empty">Nenhuma alteração com esses filtros.</p>}
      {items && items.length > 0 && (
        <>
          <div className="bo__tablewrap">
            <table className="bo__table bo__table--cards" aria-label="Histórico da escola">
              <thead>
                <tr>
                  <th>Quando</th>
                  <th>Quem</th>
                  <th>Alteração</th>
                  <th>Onde</th>
                  <th>O que mudou</th>
                </tr>
              </thead>
              <tbody>
                {pager.items.map((e) => {
                  const classes = e.class_ids.map((id) => classNames[id]).filter((name) => name && !e.target_label.startsWith(name))
                  return (
                    <tr key={e.id}>
                      <td data-primary className="bo__nowrap">{formatDateTime(e.at)}</td>
                      <td data-label="Quem">
                        {e.actor_name}
                        <span className="bo__muted bo__block">{HISTORY_ROLE[e.actor_role] ?? e.actor_role}</span>
                      </td>
                      <td data-label="Alteração">
                        {HISTORY_ACTION[e.action] ?? e.action}
                        {e.origin !== 'app' && <span className="bo__muted bo__block">{HISTORY_ORIGIN[e.origin] ?? e.origin}</span>}
                      </td>
                      <td data-label="Onde">
                        {e.target_label}
                        {classes.length > 0 && <span className="bo__muted bo__block">{classes.join(', ')}</span>}
                      </td>
                      <td data-label="O que mudou" className="bo__history-changes">
                        {e.changes.map((c) => (
                          <span key={c.field} className="bo__block">
                            <span className="bo__muted">{c.field}:</span> {changeText(c)}
                          </span>
                        ))}
                        {e.reason && <span className="bo__block">Motivo: {e.reason}</span>}
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
          <Pagination pager={pager} noun={['alteração', 'alterações']} label="Paginação do histórico" />
        </>
      )}
    </>
  )
}
