import { useEffect, useState } from 'react'

import { listAudit } from './api.js'
import Pagination from '../components/Pagination.jsx'
import { usePagination } from '../hooks/usePagination.js'
import { ACTION_LABEL, formatDateTime } from './format.js'

/** Auditoria de todas as escolas (BO-06). */
export default function AuditPage() {
  return (
    <section>
      <div className="bo__titlebar">
        <h1 className="bo__title">Auditoria</h1>
      </div>
      <AuditTable />
    </section>
  )
}

export function AuditTable({ schoolId }) {
  const [items, setItems] = useState(null)
  const [error, setError] = useState('')
  const pager = usePagination(items ?? [], schoolId ?? '')
  useEffect(() => {
    listAudit(schoolId)
      .then(setItems)
      .catch((err) => setError(err.message))
  }, [schoolId])

  if (error)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (items === null) return <p className="bo__muted">Carregando…</p>
  if (items.length === 0) return <p className="bo__empty">Nenhuma ação registrada.</p>
  return (
    <>
      <div className="bo__tablewrap">
        <table className="bo__table bo__table--cards" aria-label="Auditoria">
          <thead>
            <tr>
              <th>Quando</th>
              <th>Operador</th>
              <th>Ação</th>
              {!schoolId && <th>Escola</th>}
              <th>Alvo</th>
              <th>Detalhe</th>
            </tr>
          </thead>
          <tbody>
            {pager.items.map((a, i) => (
              <tr key={`${a.at}-${pager.offset + i}`}>
                <td data-primary className="bo__nowrap">
                  {formatDateTime(a.at)}
                </td>
                <td data-label="Operador">{a.operator_email}</td>
                <td data-label="Ação">{ACTION_LABEL[a.action] ?? a.action}</td>
                {!schoolId && (
                  <td data-label="Escola" className="bo__mono">
                    {a.school_id}
                  </td>
                )}
                <td data-label="Alvo" className="bo__mono">
                  {a.target}
                </td>
                <td data-label="Detalhe">{a.detail}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <Pagination pager={pager} noun={['registro', 'registros']} label="Paginação da auditoria" />
    </>
  )
}
