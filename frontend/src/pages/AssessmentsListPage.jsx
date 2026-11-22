import { Link, useNavigate } from 'react-router-dom'
import { useState } from 'react'

import * as assessments from '../api/assessments.js'
import { IconAssessment, IconPlus, IconSearch, IconTrash } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, StatusBadge } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { classListLabel } from '../lib/format.js'
import './ModulePages.css'

export default function AssessmentsListPage() {
  const navigate = useNavigate()
  const { readOnly, href, isStudent } = useRole()
  const [filters, setFilters] = useState({ q: '', subject: '', grade: '', status: '' })
  const [feedback, setFeedback] = useState(null)
  const { data, error, loading, reload } = useAsync(
    (signal) => assessments.list(filters, signal),
    { deps: [filters.q, filters.subject, filters.grade, filters.status] },
  )

  const remove = async (item) => {
    if (!window.confirm(`Excluir a avaliação “${item.title}”?`)) return
    try {
      await assessments.remove(item.id)
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const items = data?.items ?? []
  const pager = usePagination(items, [filters.q, filters.subject, filters.grade, filters.status].join('|'))
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Avaliações</h1>
          <p className="page-head__subtitle">
            {isStudent
              ? 'Faça suas provas e acompanhe o envio.'
              : readOnly
                ? 'Consulte as avaliações da escola.'
                : 'Crie, edite e publique avaliações.'}
          </p>
        </div>
        {!readOnly && (
          <button className="btn btn--primary" type="button" onClick={() => navigate(href('/avaliacoes/novo'))}>
            <IconPlus /> Nova avaliação
          </button>
        )}
      </header>
      <div className="module-toolbar">
        <div className="plans__search"><IconSearch className="plans__search-icon" /><input className="plans__search-input" type="search" placeholder="Buscar avaliações" value={filters.q} onChange={(e) => setFilters((value) => ({ ...value, q: e.target.value }))} /></div>
        <input className="module-input" placeholder="Disciplina" value={filters.subject} onChange={(e) => setFilters((value) => ({ ...value, subject: e.target.value }))} />
        <input className="module-input" placeholder="Série" value={filters.grade} onChange={(e) => setFilters((value) => ({ ...value, grade: e.target.value }))} />
        <select className="module-select" value={filters.status} onChange={(e) => setFilters((value) => ({ ...value, status: e.target.value }))}><option value="">Todos os status</option><option value="draft">Rascunho</option><option value="published">Publicado</option><option value="archived">Arquivado</option></select>
      </div>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {loading && <section className="card module-card"><PanelLoading rows={5} /></section>}
      {!loading && error && <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>}
      {!loading && !error && items.length === 0 && (
        <section className="card module-card">
          <PanelEmpty
            message="Nenhuma avaliação encontrada."
            actionLabel={readOnly ? undefined : 'Criar avaliação'}
            onAction={readOnly ? undefined : () => navigate(href('/avaliacoes/novo'))}
          />
        </section>
      )}
      {!loading && !error && items.length > 0 && (
        <>
        <ul className="module-list">
          {pager.items.map((item) => (
            <li className="module-list__item" key={item.id}>
              <IconAssessment />
              <div className="module-list__body">
                <Link className="module-list__title" to={href(`/avaliacoes/${item.id}`)}>{item.title}</Link>
                <p className="module-list__meta">{[item.subject, item.grade, classListLabel(item.class_ids)].filter(Boolean).join(' • ')} • {item.items.length} {item.items.length === 1 ? 'questão' : 'questões'}</p>
              </div>
              <StatusBadge status={item.status} />
              {!readOnly && (
                <button className="module-icon-button" type="button" aria-label="Excluir avaliação" onClick={() => remove(item)}><IconTrash /></button>
              )}
            </li>
          ))}
        </ul>
        <Pagination pager={pager} noun={['avaliação', 'avaliações']} label="Paginação das avaliações" />
        </>
      )}
    </div>
  )
}
