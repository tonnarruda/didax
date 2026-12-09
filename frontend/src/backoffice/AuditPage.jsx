import { useEffect, useMemo, useState } from 'react'

import Pagination from '../components/Pagination.jsx'
import { IconSearch } from '../components/icons/Icons.jsx'
import { usePagination } from '../hooks/usePagination.js'
import { listAudit, listSchools } from './api.js'
import { ACTION_LABEL, auditDetail, formatDateTime } from './format.js'

/** Auditoria de todas as escolas (BO-06), aba de Sistema. */
export default function AuditTab() {
  return <AuditTable />
}

const actionLabel = (a) => ACTION_LABEL[a] ?? a

/**
 * O que a equipe Didax fez (BO-06): de todas as escolas ou de uma. Busca por
 * quem, escola ou detalhe e filtro por ação. A escola aparece pelo nome.
 */
export function AuditTable({ schoolId }) {
  const [items, setItems] = useState(null)
  const [schools, setSchools] = useState({})
  const [error, setError] = useState('')
  const [q, setQ] = useState('')
  const [action, setAction] = useState('')
  // Entrar no backoffice é o registro mais comum e o menos útil: fica escondido.
  const [logins, setLogins] = useState(false)

  useEffect(() => {
    listAudit(schoolId)
      .then(setItems)
      .catch((err) => setError(err.message))
  }, [schoolId])
  useEffect(() => {
    if (schoolId) return
    listSchools()
      .then((list) => setSchools(Object.fromEntries(list.map((s) => [s.id, s.name]))))
      .catch(() => {})
  }, [schoolId])

  const actions = useMemo(() => [...new Set((items ?? []).map((a) => a.action))].sort((x, y) => actionLabel(x).localeCompare(actionLabel(y))), [items])
  const shown = useMemo(() => {
    const t = q.trim().toLowerCase()
    return (items ?? []).filter((a) => {
      if (action && a.action !== action) return false
      if (!logins && !action && a.action === 'login') return false
      if (!t) return true
      return [a.operator_email, schools[a.school_id], a.school_id, a.target, a.detail, actionLabel(a.action)].some((v) => String(v ?? '').toLowerCase().includes(t))
    })
  }, [items, q, action, schools, logins])
  const pager = usePagination(shown, `${schoolId ?? ''}|${q}|${action}|${logins}`)
  const loginCount = (items ?? []).filter((a) => a.action === 'login').length

  if (error)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (items === null) return <p className="bo__muted">Carregando…</p>
  if (items.length === 0) return <p className="bo__empty bo__empty--inline">Nenhuma ação da equipe Didax registrada{schoolId ? ' nesta escola' : ''}.</p>

  return (
    <>
      <div className="bo-toolbar">
        <div className="bo-search">
          <IconSearch className="bo-search__icon" aria-hidden="true" />
          <input
            className="input bo-search__input"
            type="search"
            placeholder={schoolId ? 'Buscar por quem ou detalhe' : 'Buscar por quem, escola ou detalhe'}
            aria-label="Buscar na auditoria"
            value={q}
            onChange={(e) => setQ(e.target.value)}
          />
        </div>
        <select className="select" aria-label="Filtrar por ação" value={action} onChange={(e) => setAction(e.target.value)}>
          <option value="">Todas as ações</option>
          {actions.map((a) => (
            <option key={a} value={a}>
              {actionLabel(a)}
            </option>
          ))}
        </select>
        {loginCount > 0 && !action && (
          <label className="bo__check">
            <input type="checkbox" checked={logins} onChange={(e) => setLogins(e.target.checked)} />
            Mostrar entradas no backoffice ({loginCount})
          </label>
        )}
      </div>
      {shown.length === 0 ? (
        <p className="bo__empty bo__empty--inline">Nada com essa busca e esse filtro.</p>
      ) : (
        <>
          <div className="bo__tablewrap">
            <table className="bo__table bo__table--cards" aria-label="Auditoria">
              <thead>
                <tr>
                  <th>Quando</th>
                  <th>Quem</th>
                  <th>O que</th>
                  {!schoolId && <th>Escola</th>}
                  <th>Detalhe</th>
                </tr>
              </thead>
              <tbody>
                {pager.items.map((a, i) => (
                  <tr key={`${a.at}-${pager.offset + i}`}>
                    <td data-label="Quando" className="bo__nowrap">
                      {formatDateTime(a.at)}
                    </td>
                    <td data-label="Quem">{a.operator_email}</td>
                    <td data-primary>{actionLabel(a.action)}</td>
                    {!schoolId && <td data-label="Escola">{a.school_id ? (schools[a.school_id] ?? a.school_id) : '—'}</td>}
                    <td data-label="Detalhe">{auditDetail(a) || '—'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <Pagination pager={pager} noun={['registro', 'registros']} label="Paginação da auditoria" />
        </>
      )}
    </>
  )
}
