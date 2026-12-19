import { useRef } from 'react'

import { PAGE_SIZES, pageButtons } from '../lib/pagination.js'
import './Pagination.css'

function scrollToListTop(el) {
  el?.parentElement?.scrollIntoView?.({ block: 'start', behavior: 'smooth' })
}

/**
 * Rodapé de paginação das listas: "Mostrando 11–20 de 57", páginas e
 * "Itens por página" (10, 20, 50). Some quando tudo cabe na menor página.
 *
 * `noun` é o par [singular, plural] do que está sendo listado.
 */
export default function Pagination({ pager, noun = ['item', 'itens'], label = 'Paginação' }) {
  const ref = useRef(null)
  const { page, pages, from, to, total, size, setPage, setSize } = pager
  if (total <= PAGE_SIZES[0]) return null

  const go = (p) => {
    setPage(p)
    scrollToListTop(ref.current)
  }

  return (
    <nav className="pager" aria-label={label} ref={ref}>
      <span className="pager__count" aria-live="polite">
        Mostrando {from}–{to} de {total} {total === 1 ? noun[0] : noun[1]}
      </span>
      <div className="pager__pages">
        <button type="button" className="pager__btn" aria-label="Anterior" disabled={page <= 1} onClick={() => go(page - 1)}>
          <span className="pager__word">Anterior</span>
          <span className="pager__arrow" aria-hidden="true">‹</span>
        </button>
        {pageButtons(page, pages).map((p, i) =>
          p === '…' ? (
            <span key={`gap-${i}`} className="pager__gap" aria-hidden="true">…</span>
          ) : (
            <button
              key={p}
              type="button"
              className={`pager__btn pager__num${p === page ? ' is-current' : ''}`}
              aria-label={`Página ${p}`}
              aria-current={p === page ? 'page' : undefined}
              onClick={() => p !== page && go(p)}
            >
              {p}
            </button>
          ),
        )}
        <button type="button" className="pager__btn" aria-label="Próxima" disabled={page >= pages} onClick={() => go(page + 1)}>
          <span className="pager__word">Próxima</span>
          <span className="pager__arrow" aria-hidden="true">›</span>
        </button>
      </div>
      <PageSizeSelect value={size} onChange={setSize} />
    </nav>
  )
}

/** Seletor "Itens por página", também usado na lista de planos (paginada no servidor). */
export function PageSizeSelect({ value, onChange }) {
  return (
    <label className="pager__size">
      Itens por página
      <select className="pager__select" value={value} onChange={(e) => onChange(Number(e.target.value))}>
        {PAGE_SIZES.map((n) => (
          <option key={n} value={n}>{n}</option>
        ))}
      </select>
    </label>
  )
}
