import { Link, useNavigate } from 'react-router-dom'
import { useState } from 'react'

import * as fluency from '../api/fluency.js'
import { IconBookText, IconPlus, IconSearch } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, StatusBadge } from '../components/ui.jsx'
import FluencyScoreLegend from '../components/FluencyScoreLegend.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { useClassNames } from '../hooks/useClassNames.js'
import './ModulePages.css'

const modalityLabel = {
  dictation: 'Ditado',
  passage: 'Texto',
}

export default function FluencyListPage() {
  const classListLabel = useClassNames()
  const navigate = useNavigate()
  const { readOnly, href, isStudent, scopeLabel } = useRole()
  // Letramento por professor: fora da escolha, o professor só consulta.
  const access = useAsync((signal) => (readOnly || isStudent ? Promise.resolve(null) : fluency.getLetramentoAccess(signal)), { deps: [readOnly, isStudent] })
  const blocked = Boolean(access.data?.restricted && !access.data.allowed)
  const canCreate = !readOnly && !isStudent && !blocked
  const [filters, setFilters] = useState({ status: '', modality: '' })
  const { data, error, loading, reload } = useAsync(
    (signal) => fluency.listTasks(filters, signal),
    { deps: [filters.status, filters.modality] },
  )

  const items = data?.items ?? []
  const pager = usePagination(items, [filters.status, filters.modality].join('|'))
  return (
    <div className="module-page fluency-list-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Fluência de leitura</h1>
          <p className="page-head__subtitle">
            {isStudent
              ? 'Leia em voz alta e acompanhe seu nível de fluência.'
              : readOnly
                ? `Consulte as tarefas de fluência ${scopeLabel}.`
                : 'Crie ditados ou textos curtos e acompanhe a leitura dos alunos.'}
          </p>
        </div>
        {canCreate && (
          <button className="btn btn--primary" type="button" onClick={() => navigate(href('/fluencia/novo'))}>
            <IconPlus /> Nova tarefa
          </button>
        )}
      </header>
      {blocked && (
        <Banner tone="info">
          O Letramento não foi liberado para você. Você ainda vê as tarefas que já criou; para criar novas, peça à coordenação ou à direção.
        </Banner>
      )}
      <Banner tone="info">
        A pontuação de fluência é experimental (sem transcrição real) e não deve ser usada como nota oficial.
      </Banner>
      <div className="module-toolbar">
        <div className="plans__search">
          <IconSearch className="plans__search-icon" />
          <select
            className="module-select"
            aria-label="Status"
            value={filters.status}
            onChange={(e) => setFilters((v) => ({ ...v, status: e.target.value }))}
          >
            <option value="">Todos os status</option>
            <option value="draft">Rascunho</option>
            <option value="published">Publicado</option>
          </select>
        </div>
        <select
          className="module-select"
          aria-label="Modalidade"
          value={filters.modality}
          onChange={(e) => setFilters((v) => ({ ...v, modality: e.target.value }))}
        >
          <option value="">Todas as modalidades</option>
          <option value="dictation">Ditado</option>
          <option value="passage">Texto</option>
        </select>
      </div>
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
          <PanelEmpty
            message="Nenhuma tarefa de fluência encontrada."
            actionLabel={canCreate ? 'Criar tarefa' : undefined}
            onAction={canCreate ? () => navigate(href('/fluencia/novo')) : undefined}
          />
        </section>
      )}
      {!loading && !error && items.length > 0 && (
        <>
        <ul className="module-list">
          {pager.items.map((item) => (
            <li className="module-list__item" key={item.id}>
              <IconBookText />
              <div className="module-list__body">
                <Link className="module-list__title" to={href(`/fluencia/${item.id}`)}>
                  {item.title}
                </Link>
                <p className="module-list__meta">
                  {[modalityLabel[item.modality] || item.modality, item.subject, item.grade, classListLabel(item.class_ids)]
                    .filter(Boolean)
                    .join(' • ')}
                </p>
              </div>
              <StatusBadge status={item.status} />
            </li>
          ))}
        </ul>
        <Pagination pager={pager} noun={['atividade', 'atividades']} label="Paginação das atividades de fluência" />
        </>
      )}
      <footer className="card module-card fluency-list-page__footer">
        <FluencyScoreLegend />
      </footer>
    </div>
  )
}
