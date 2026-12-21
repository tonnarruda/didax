import { useMemo, useState, type ReactNode } from 'react'
import { Button } from './Button'
import { downloadCSV, type CsvColumn } from './csv'
import { EmptyState, ErrorState, LoadingState } from './States'

export interface Column<T> {
  key: string
  header: string
  render: (row: T) => ReactNode
  /** Valor para ordenar; sem ele, a coluna não ordena. */
  sort?: (row: T) => string | number
  /** Valor para o CSV; sem ele, a coluna fica fora da exportação. */
  csv?: (row: T) => string | number | null | undefined
  align?: 'left' | 'right'
  /** Coluna principal: no celular vira o título do card. */
  primary?: boolean
  /** Esconde no celular (coluna secundária). */
  hideOnMobile?: boolean
}

export interface DataTableProps<T> {
  columns: Column<T>[]
  rows: T[] | undefined
  rowKey: (row: T) => string
  loading?: boolean
  error?: string
  onRetry?: () => void
  emptyTitle?: string
  emptyMessage?: ReactNode
  onRowClick?: (row: T) => void
  pageSize?: number
  /** Nome do arquivo; com ele aparece o botão "Exportar CSV". */
  exportName?: string
  /** Conteúdo à esquerda da barra (filtros). */
  toolbar?: ReactNode
  caption?: string
}

/**
 * Tabela padrão do backoffice. No celular, cada linha vira um card com a
 * coluna principal como título e as demais como rótulo: valor (padrão único
 * para todas as listagens; skill §4).
 */
export function DataTable<T>({
  columns, rows, rowKey, loading, error, onRetry, emptyTitle, emptyMessage, onRowClick, pageSize = 25, exportName, toolbar, caption,
}: DataTableProps<T>) {
  const [sort, setSort] = useState<{ key: string; dir: 1 | -1 } | null>(null)
  const [page, setPage] = useState(1)

  const sorted = useMemo(() => {
    const list = rows ?? []
    const col = sort && columns.find((c) => c.key === sort.key)
    if (!sort || !col?.sort) return list
    const sv = col.sort
    return [...list].sort((a, b) => {
      const va = sv(a)
      const vb = sv(b)
      if (va < vb) return -sort.dir
      if (va > vb) return sort.dir
      return 0
    })
  }, [rows, sort, columns])

  const last = Math.max(1, Math.ceil(sorted.length / pageSize))
  const current = Math.min(page, last)
  const visible = sorted.slice((current - 1) * pageSize, current * pageSize)
  const csvCols: CsvColumn<T>[] = columns.filter((c) => c.csv).map((c) => ({ header: c.header, value: c.csv! }))

  const bar = (toolbar || exportName) && (
    <div className="table-bar">
      <div className="table-bar__filters">{toolbar}</div>
      {exportName && csvCols.length > 0 && (
        <Button size="sm" variant="ghost" disabled={!sorted.length} onClick={() => downloadCSV(exportName, sorted, csvCols)}>
          Exportar CSV
        </Button>
      )}
    </div>
  )

  let body: ReactNode
  if (error) body = <ErrorState message={error} onRetry={onRetry} />
  else if (loading && !rows) body = <LoadingState />
  else if (!sorted.length) body = <EmptyState title={emptyTitle ?? 'Nenhum registro'} message={emptyMessage} />
  else
    body = (
      <>
        <div className="table-wrap">
          <table className="table">
            {caption && <caption className="sr-only">{caption}</caption>}
            <thead>
              <tr>
                {columns.map((c) => (
                  <th key={c.key} className={`${c.align === 'right' ? 'num' : ''} ${c.hideOnMobile ? 'hide-m' : ''}`} aria-sort={sort?.key === c.key ? (sort.dir === 1 ? 'ascending' : 'descending') : undefined}>
                    {c.sort ? (
                      <button
                        type="button"
                        className="table__sort"
                        onClick={() => {
                          setSort((s) => (s?.key === c.key ? { key: c.key, dir: s.dir === 1 ? -1 : 1 } : { key: c.key, dir: 1 }))
                          setPage(1)
                        }}
                      >
                        {c.header}
                        <span aria-hidden>{sort?.key === c.key ? (sort.dir === 1 ? ' ↑' : ' ↓') : ''}</span>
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
                    <td key={c.key} data-label={c.header} className={`${c.align === 'right' ? 'num' : ''} ${c.primary ? 'is-primary' : ''} ${c.hideOnMobile ? 'hide-m' : ''}`}>
                      {c.render(row)}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        {last > 1 && (
          <nav className="pager" aria-label="Paginação">
            <span className="pager__info">
              {(current - 1) * pageSize + 1}–{Math.min(current * pageSize, sorted.length)} de {sorted.length}
            </span>
            <Button size="sm" variant="ghost" disabled={current <= 1} onClick={() => setPage(current - 1)}>
              Anterior
            </Button>
            <Button size="sm" variant="ghost" disabled={current >= last} onClick={() => setPage(current + 1)}>
              Próxima
            </Button>
          </nav>
        )}
      </>
    )
  return (
    <div className="data-table">
      {bar}
      {body}
    </div>
  )
}
