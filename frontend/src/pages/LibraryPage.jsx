import { useNavigate, useSearchParams } from 'react-router-dom'
import { useState } from 'react'

import { searchLibrary } from '../api/library.js'
import { IconLibrary, IconSearch } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { contentHref, typeLabel } from '../lib/contentPath.js'
import { shortDate } from '../lib/format.js'
import './ModulePages.css'

export default function LibraryPage() {
  const navigate = useNavigate()
  const { href } = useRole()
  const [params, setParams] = useSearchParams()
  const [q, setQ] = useState(params.get('q') || '')
  const [type, setType] = useState(params.get('type') || '')
  const filters = { q: params.get('q') || '', type: params.get('type') || '', subject: '', grade: '', limit: 100 }

  const { data, error, loading, reload } = useAsync(
    (signal) => searchLibrary(filters, signal),
    { deps: [filters.q, filters.type] },
  )

  const apply = (e) => {
    e?.preventDefault()
    const next = new URLSearchParams()
    if (q.trim()) next.set('q', q.trim())
    if (type) next.set('type', type)
    setParams(next, { replace: true })
  }

  const items = data?.items ?? []
  const pager = usePagination(items, [filters.q, filters.type].join('|'))

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Biblioteca</h1>
          <p className="page-head__subtitle">Planos, avaliações e materiais em um só lugar.</p>
        </div>
      </header>

      <form className="module-toolbar" onSubmit={apply}>
        <div className="plans__search">
          <IconSearch className="plans__search-icon" />
          <input
            className="plans__search-input"
            type="search"
            placeholder="Buscar conteúdos"
            value={q}
            onChange={(e) => setQ(e.target.value)}
          />
        </div>
        <select className="module-select" value={type} onChange={(e) => setType(e.target.value)}>
          <option value="">Todos os tipos</option>
          <option value="plan">Planos</option>
          <option value="assessment">Avaliações</option>
          <option value="material">Materiais</option>
        </select>
        <button type="submit" className="btn btn--primary">
          Buscar
        </button>
      </form>

      {loading && (
        <section className="card module-card">
          <PanelLoading rows={5} />
        </section>
      )}
      {!loading && error && (
        <section className="card module-card">
          <PanelError error={error} onRetry={reload} />
        </section>
      )}
      {!loading && !error && items.length === 0 && (
        <section className="card module-card">
          <PanelEmpty message="Nenhum conteúdo encontrado." />
        </section>
      )}
      {!loading && !error && items.length > 0 && (
        <>
        <ul className="module-list">
          {pager.items.map((item) => (
            <li key={`${item.type}-${item.id}`} className="module-list__row">
              <button type="button" className="module-list__main" onClick={() => navigate(href(contentHref(item)))}>
                <span className="module-list__icon" aria-hidden="true">
                  <IconLibrary />
                </span>
                <span>
                  <strong>{item.title || 'Sem título'}</strong>
                  <span className="module-list__meta">
                    {typeLabel[item.type] || item.type}
                    {item.subject ? ` • ${item.subject}` : ''}
                    {item.grade ? ` • ${item.grade}` : ''}
                    {item.updated_at ? ` • ${shortDate(item.updated_at)}` : ''}
                  </span>
                </span>
              </button>
            </li>
          ))}
        </ul>
        <Pagination pager={pager} noun={['conteúdo', 'conteúdos']} label="Paginação da biblioteca" />
        </>
      )}
    </div>
  )
}
