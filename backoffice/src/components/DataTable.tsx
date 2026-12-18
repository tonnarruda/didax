import { useMemo, useState, type ReactNode } from 'react'
import { Pagination } from './Pagination'
import { EmptyState, ErrorState, LoadingState } from './States'

export interface Column<T> {
  key: string
  header: string
  render: (row: T) => ReactNode
  /** Valor para ordenar; sem ele a coluna não ordena. */
  sortValue?: (row: T) => string | number
  align?: 'left' | 'right'
  width?: string
}

export interface DataTableProps<T> {
  columns: Column<T>[]
  rows: T[] | undefined
  rowKey: (row: T) => string
  loading?: boolean
  error?: ReactNode
  onRetry?: () => void
  empty?: ReactNode
  onRowClick?: (row: T) => void
  /** Paginação no cliente (para endpoints que ainda devolvem tudo). */
  pageSize?: number
  /** Paginação no servidor: total e página vêm de fora. */
  serverPage?: { page: number; pageSize: number; total: number; onChange: (p: number) => void }
}

export function DataTable<T>({ columns, rows, rowKey, loading, error, onRetry, empty, onRowClick, pageSize = 25, serverPage }: DataTableProps<T>) {
  const [sort, setSort] = useState<{ key: string; dir: 1 | -1 } | null>(null)
  const [page, setPage] = useState(1)

  const sorted = useMemo(() => {
    const list = rows ?? []
    if (!sort) return list
    const col = columns.find((c) => c.key === sort.key)
    if (!col?.sortValue) return list
    const sv = col.sortValue
    return [...list].sort((a, b) => {
      const va = sv(a)
      const vb = sv(b)
      if (va < vb) return -sort.dir
      if (va > vb) return sort.dir
      return 0
    })
  }, [rows, sort, columns])

  if (loading && !rows) return <LoadingState />
  if (error) return <ErrorState message={error} onRetry={onRetry} />
  if (!sorted.length) return typeof empty === 'string' || !empty ? <EmptyState message={empty as string} /> : <>{empty}</>

  const clientPaged = !serverPage
  const lastPage = Math.max(1, Math.ceil(sorted.length / pageSize))
  const current = Math.min(page, lastPage)
  const visible = clientPaged ? sorted.slice((current - 1) * pageSize, current * pageSize) : sorted

  function toggleSort(c: Column<T>) {
    if (!c.sortValue) return
    setSort((s) => (s?.key === c.key ? { key: c.key, dir: s.dir === 1 ? -1 : 1 } : { key: c.key, dir: 1 }))
    setPage(1)
  }

  return (
    <div className="table-wrap">
      <table className="table">
        <thead>
          <tr>
            {columns.map((c) => (
              <th
                key={c.key}
                style={{ width: c.width, textAlign: c.align }}
                aria-sort={sort?.key === c.key ? (sort.dir === 1 ? 'ascending' : 'descending') : undefined}
              >
                {c.sortValue ? (
                  <button type="button" className="table__sort" onClick={() => toggleSort(c)}>
                    {c.header}
                    {sort?.key === c.key ? (sort.dir === 1 ? ' ▲' : ' ▼') : ''}
                  </button>
                ) : (
                  c.header
                )}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {visible.map((row) => (
            <tr
              key={rowKey(row)}
              className={onRowClick ? 'is-clickable' : undefined}
              onClick={onRowClick ? () => onRowClick(row) : undefined}
              tabIndex={onRowClick ? 0 : undefined}
              onKeyDown={onRowClick ? (e) => e.key === 'Enter' && onRowClick(row) : undefined}
            >
              {columns.map((c) => (
                <td key={c.key} style={{ textAlign: c.align }}>
                  {c.render(row)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      {clientPaged ? (
        <Pagination page={current} pageSize={pageSize} total={sorted.length} onChange={setPage} />
      ) : (
        <Pagination page={serverPage.page} pageSize={serverPage.pageSize} total={serverPage.total} onChange={serverPage.onChange} />
      )}
    </div>
  )
}
