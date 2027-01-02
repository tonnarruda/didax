import { Link, useSearchParams } from 'react-router-dom'

import { filterByModule, Module } from '../lib/modules.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { searchLibrary } from '../api/library.js'
import { ContentTypeIcon } from '../components/ContentTypeIcon.jsx'
import { GRADES, SUBJECTS } from '../components/GenerateExamForm.jsx'
import { IconLibrary, IconSearch } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { Banner, FilterSelect, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { useSeenValues } from '../hooks/useSeenValues.js'
import { contentHref, typeLabel } from '../lib/contentPath.js'
import { filterOptions } from '../lib/filterOptions.js'
import { relativeDate } from '../lib/format.js'
import { assessmentStatus, planStatus } from '../lib/planStatus.js'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './LibraryPage.css'

/** O servidor devolve no máximo isto; acima, a tela avisa em vez de esconder. */
const LIMIT = 100

const TYPES = [
  { id: '', label: 'Tudo' },
  { id: 'plan', label: 'Planos', module: Module.planejamento },
  { id: 'assessment', label: 'Avaliações', module: Module.avaliacoes },
  { id: 'material', label: 'Materiais', module: Module.materiais },
]

const CREATE = [
  { to: '/planos/novo', label: 'Novo plano' },
  { to: '/avaliacoes/novo?gerar=1', label: 'Nova avaliação' },
  { to: '/materiais/novo', label: 'Novo material', module: Module.materiais },
]

function itemStatus(item) {
  if (!item.status) return null
  if (item.type === 'assessment') return assessmentStatus(item)
  const status = planStatus(item)
  // Material e plano dividem os rótulos (Rascunho, Publicado, Arquivado).
  return status.label ? status : null
}

/**
 * Biblioteca: o lugar para achar qualquer conteúdo, de qualquer módulo. É
 * também onde cai a busca do topo (⌘K). A aba é o tipo; busca e filtros
 * ficam na URL, para o "voltar" de um conteúdo cair na mesma busca.
 */
export default function LibraryPage() {
  const { readOnly, href, scopeLabel } = useRole()
  const { user } = useAuth()
  // Tipo e atalho de módulo desligado somem; ?type=material de um link
  // antigo vira "Tudo" (SPEC-022 MD-21).
  const types = filterByModule(TYPES, user)
  const creates = filterByModule(CREATE, user)
  const [params, setParams] = useSearchParams()
  const rawType = params.get('type') ?? ''
  const filters = {
    q: params.get('q') ?? '',
    type: types.some((t) => t.id === rawType) ? rawType : '',
    subject: params.get('subject') ?? '',
    grade: params.get('grade') ?? '',
  }
  const setParam = (key) => (value) => {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    setParams(next, { replace: true })
  }
  const clear = () => setParams(filters.type ? { type: filters.type } : {}, { replace: true })

  const key = [filters.q, filters.type, filters.subject, filters.grade].join('|')
  const { data, error, loading, reload } = useAsync(
    (signal) => searchLibrary({ ...filters, limit: LIMIT }, signal),
    { deps: [key] },
  )
  const items = data?.items ?? []
  const seenSubjects = useSeenValues(items, 'subject')
  const seenGrades = useSeenValues(items, 'grade')
  const pager = usePagination(items, key)
  const narrowed = Boolean(filters.q || filters.subject || filters.grade)
  const typeName = types.find((t) => t.id === filters.type)?.label.toLowerCase()

  return (
    <div className="pe pl lib">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Biblioteca</h1>
          <p className="pl-head__sub">
            {readOnly
              ? `Ache qualquer plano, avaliação ou material ${scopeLabel}.`
              : 'Ache qualquer plano, avaliação ou material seu, sem lembrar em que módulo está.'}
          </p>
        </div>
      </div>

      <div className="pl-tabs-row">
        <Tabs
          idPrefix="library"
          label="Tipo de conteúdo"
          active={filters.type}
          onChange={setParam('type')}
          tabs={types}
          panels={false}
          className="pe-tabs pl-tabs"
        />
      </div>

      <div className="pl-tools">
        <div className="pl-search">
          <IconSearch className="pl-search__icon" />
          <input
            className="pe-input pl-search__input"
            type="search"
            placeholder="Buscar pelo título"
            aria-label="Buscar na biblioteca"
            value={filters.q}
            onChange={(e) => setParam('q')(e.target.value)}
          />
        </div>
        <div className="pl-filters">
          <FilterSelect label="Disciplina" value={filters.subject} options={filterOptions(SUBJECTS, seenSubjects)} onChange={setParam('subject')} />
          <FilterSelect label="Série" value={filters.grade} options={filterOptions(GRADES, seenGrades)} onChange={setParam('grade')} />
        </div>
      </div>

      {loading && (
        <p role="status" className="pe-loading pl-loading">
          <Spinner /> Buscando…
        </p>
      )}

      {!loading && error && (
        <Banner tone="error" autoCloseMs={0}>
          {error.userMessage || 'Não foi possível buscar na biblioteca.'}{' '}
          <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>
        </Banner>
      )}

      {!loading && !error && items.length === 0 && (
        <div className="pl-empty" data-testid="library-empty">
          <IconLibrary className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">
              {narrowed
                ? filters.q ? `Nada encontrado para “${filters.q}”` : 'Nada com esses filtros'
                : filters.type ? `Nenhum conteúdo em ${typeName}` : 'A biblioteca ainda está vazia'}
            </h2>
            <p className="pl-empty__desc">
              {narrowed
                ? 'A busca olha o título. Tente outra palavra, ou limpe a busca e os filtros.'
                : readOnly
                  ? 'Quando os professores criarem planos, avaliações e materiais, eles aparecem aqui.'
                  : 'Tudo o que você criar nos planos, nas avaliações e nos materiais aparece aqui.'}
            </p>
          </div>
          {narrowed ? (
            <button type="button" className="pe-btn pe-btn--secondary" onClick={clear}>Limpar busca e filtros</button>
          ) : !readOnly && (
            <div className="lib-create">
              {creates.map((c) => (
                <Link key={c.to} className="pe-btn pe-btn--secondary" to={href(c.to)}>{c.label}</Link>
              ))}
            </div>
          )}
        </div>
      )}

      {!loading && !error && items.length > 0 && (
        <>
          {items.length >= LIMIT && (
            <p className="lib-cap" role="note">
              Mostrando os {LIMIT} atualizados mais recentemente. Para achar um mais antigo, busque pelo título ou use os filtros.
            </p>
          )}
          <ul className="pl-grid" data-testid="library-list">
            {pager.items.map((item) => {
              const status = itemStatus(item)
              return (
                <li key={`${item.type}-${item.id}`} className="plan-card lib-card">
                  {/* Tipo e selo na mesma linha: o título fica com a largura toda. */}
                  <div className="lib-kind">
                    <span className="lib-kind__type">
                      <ContentTypeIcon type={item.type} size="sm" />
                      {typeLabel[item.type] || item.type}
                    </span>
                    {status && <Tag tone={status.tone}>{status.label}</Tag>}
                  </div>
                  <h2 className="plan-card__h">
                    {/* O link cobre o cartão inteiro (::after), mas o leitor de tela lê só o título. */}
                    <Link className="plan-card__link" to={href(contentHref(item))}>
                      <span className="plan-card__title">{item.title || 'Sem título'}</span>
                    </Link>
                  </h2>
                  <p className="plan-card__meta">{[item.subject, item.grade].filter(Boolean).join(' · ') || 'Sem disciplina e série'}</p>
                  <div className="plan-card__foot">
                    <p className="plan-card__date">{item.updated_at ? `Atualizado ${relativeDate(item.updated_at)}` : ''}</p>
                  </div>
                </li>
              )
            })}
          </ul>
          <Pagination pager={pager} noun={['conteúdo', 'conteúdos']} label="Paginação da biblioteca" />
        </>
      )}
    </div>
  )
}
