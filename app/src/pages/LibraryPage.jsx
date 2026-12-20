import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { ContentTypeIcon } from '../components/ContentTypeIcon.jsx'
import { IconLibrary, IconSearch } from '../components/icons/Icons.jsx'
import { Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { Banner, FilterSelect, Spinner } from '../components/ui.jsx'
import { assessmentStatusLabel } from '../lib/assessments.js'
import { contentHref, relativeDate, typeLabel } from '../lib/contentPath.js'
import { materialStatusLabel } from '../lib/materials.js'
import { planStatusLabel } from '../lib/plans.js'

const LIMIT = 100
const SUBJECTS = ['Matemática', 'Português', 'História', 'Ciências', 'Geografia', 'Inglês', 'Arte']
const GRADES = ['1º ano', '2º ano', '3º ano', '4º ano', '5º ano', '6º ano', '7º ano', '8º ano', '9º ano']
const TYPES = [
  { id: '', label: 'Tudo' },
  { id: 'plan', label: 'Planos' },
  { id: 'assessment', label: 'Avaliações' },
  { id: 'material', label: 'Materiais' },
]
const CREATE = [
  { to: '/planos/novo', label: 'Novo plano' },
  { to: '/avaliacoes/novo?gerar=1', label: 'Nova avaliação' },
  { to: '/materiais/novo', label: 'Novo material', module: 'gestao' },
]

function itemStatus(item) {
  if (!item.status) return null
  if (item.awaiting_review) return { label: 'Em aprovação', tone: 'warning' }
  if (item.type === 'assessment') return { label: assessmentStatusLabel(item.status), tone: item.status === 'published' ? 'success' : 'neutral' }
  if (item.type === 'material') return { label: materialStatusLabel(item.status), tone: item.status === 'published' ? 'success' : 'neutral' }
  return { label: planStatusLabel(item.status), tone: item.status === 'published' ? 'success' : 'neutral' }
}

/** Biblioteca: o lugar da busca do topo, como no legado. */
export default function LibraryPage({ modules = [], role, support }) {
  const readOnly = role === 'diretor'
  const [params, setParams] = useSearchParams()
  const types = TYPES.filter((item) => item.id !== 'material' || modules.includes('gestao'))
  const creates = CREATE.filter((item) => !item.module || modules.includes(item.module))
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
  const [items, setItems] = useState([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [tick, setTick] = useState(0)

  useEffect(() => {
    let cancelled = false
    async function load() {
      setLoading(true)
      try {
        const query = new URLSearchParams({ limit: String(LIMIT) })
        if (filters.q) query.set('q', filters.q)
        if (filters.type) query.set('type', filters.type)
        if (filters.subject) query.set('subject', filters.subject)
        if (filters.grade) query.set('grade', filters.grade)
        const data = await request(`/v1/library?${query}`)
        if (!cancelled) {
          setItems(data.items ?? [])
          setError('')
        }
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    load()
    return () => { cancelled = true }
  }, [filters.q, filters.type, filters.subject, filters.grade, tick])

  const narrowed = Boolean(filters.q || filters.subject || filters.grade)
  const typeName = types.find((t) => t.id === filters.type)?.label.toLowerCase()
  const canCreate = !readOnly && (support || role === 'professor' || role === 'coordenador' || role === 'administrador' || !role)

  return (
    <div className="pe pl lib">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Biblioteca</h1>
          <p className="pl-head__sub">
            {readOnly
              ? 'Ache qualquer plano, avaliação ou material da escola.'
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
          <FilterSelect label="Disciplina" value={filters.subject} options={SUBJECTS.map((item) => ({ value: item, label: item }))} onChange={setParam('subject')} />
          <FilterSelect label="Série" value={filters.grade} options={GRADES.map((item) => ({ value: item, label: item }))} onChange={setParam('grade')} />
        </div>
      </div>

      {loading && (
        <p role="status" className="pe-loading pl-loading">
          <Spinner /> Buscando…
        </p>
      )}

      {!loading && error && (
        <Banner tone="error">
          {error}{' '}
          <button type="button" className="banner__inline" onClick={() => setTick((n) => n + 1)}>Tentar de novo</button>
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
          ) : canCreate && (
            <div className="lib-create">
              {creates.map((c) => (
                <Link key={c.to} className="pe-btn pe-btn--secondary" to={c.to}>{c.label}</Link>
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
            {items.map((item) => {
              const status = itemStatus(item)
              return (
                <li key={`${item.type}-${item.id}`} className="plan-card lib-card">
                  <div className="lib-kind">
                    <span className="lib-kind__type">
                      <ContentTypeIcon type={item.type} size="sm" />
                      {typeLabel[item.type] || item.type}
                    </span>
                    {status && <Tag tone={status.tone}>{status.label}</Tag>}
                  </div>
                  <h2 className="plan-card__h">
                    <Link className="plan-card__link" to={item.path || contentHref(item)}>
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
        </>
      )}
    </div>
  )
}
