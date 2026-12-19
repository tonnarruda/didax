import { Fragment, useState } from 'react'
import { Button } from '@/components'
import { formatDateTime, formatNumber } from '@/utils/format'
import { redact } from '../services/redact'
import { FAILURE_LABELS, type ErrorGroup } from '../types'
import { ErrorEvents } from './ErrorEvents'

/** Falhas 5xx agrupadas por causa; cada linha abre as ocorrências. */
export function ErrorGroupsTable({ groups, hours }: { groups: ErrorGroup[]; hours: number }) {
  const [open, setOpen] = useState('')
  return (
    <div className="table-wrap">
      <table className="table" aria-label="Falhas por causa">
        <thead>
          <tr>
            <th>Rota</th>
            <th>Erro</th>
            <th style={{ textAlign: 'right' }}>Ocorrências</th>
            <th style={{ textAlign: 'right' }}>Escolas afetadas</th>
            <th>Última ocorrência</th>
            <th>Última requisição</th>
            <th />
          </tr>
        </thead>
        <tbody>
          {groups.map((g) => {
            const isOpen = open === g.fingerprint
            return (
              <Fragment key={g.fingerprint}>
                <tr>
                  <td>
                    <code style={{ wordBreak: 'break-all' }}>{g.route.startsWith(g.method) ? g.route : `${g.method} ${g.route}`}</code>
                  </td>
                  <td>
                    <strong>{FAILURE_LABELS[g.code] ?? g.code}</strong> · {g.status}
                    {g.message && <span className="cell-sub">{redact(g.message)}</span>}
                  </td>
                  <td className="num">{formatNumber(g.count)}</td>
                  <td className="num">{formatNumber(g.schools)}</td>
                  <td style={{ whiteSpace: 'nowrap' }}>{formatDateTime(g.last_at)}</td>
                  <td>
                    <code>{g.last_request_id || '—'}</code>
                  </td>
                  <td>
                    <Button variant="ghost" aria-expanded={isOpen} onClick={() => setOpen(isOpen ? '' : g.fingerprint)}>
                      {isOpen ? 'Fechar' : 'Ver ocorrências'}
                    </Button>
                  </td>
                </tr>
                {isOpen && (
                  <tr>
                    <td colSpan={7}>
                      <ErrorEvents fingerprint={g.fingerprint} hours={hours} />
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
