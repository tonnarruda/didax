import { Button } from './Button'

export function Pagination({ page, pageSize, total, onChange }: { page: number; pageSize: number; total: number; onChange: (page: number) => void }) {
  const pages = Math.max(1, Math.ceil(total / pageSize))
  if (total <= pageSize) return null
  const from = (page - 1) * pageSize + 1
  const to = Math.min(page * pageSize, total)
  return (
    <nav className="pagination" aria-label="Paginação">
      <span className="pagination__info">
        {from}–{to} de {total}
      </span>
      <Button variant="ghost" disabled={page <= 1} onClick={() => onChange(page - 1)} aria-label="Página anterior">
        ‹ Anterior
      </Button>
      <span className="pagination__page">
        Página {page} de {pages}
      </span>
      <Button variant="ghost" disabled={page >= pages} onClick={() => onChange(page + 1)} aria-label="Próxima página">
        Próxima ›
      </Button>
    </nav>
  )
}
