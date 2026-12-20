import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { IconTrendUp } from '../components/icons/Icons.jsx'
import { Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { Banner, FilterSelect, Spinner } from '../components/ui.jsx'

const TABS = [
  { id: 'active', label: 'Em andamento' },
  { id: 'done', label: 'Concluídas' },
  { id: 'canceled', label: 'Canceladas' },
  { id: 'todas', label: 'Todas' },
]

const STATUS = { active: 'Em andamento', done: 'Concluída', canceled: 'Cancelada' }

export default function InterventionsPage({ role }) {
  const [params, setParams] = useSearchParams()
  const status = TABS.some((tab) => tab.id === params.get('situacao')) ? params.get('situacao') : 'active'
  const classId = params.get('turma') ?? ''
  const [classes, setClasses] = useState([])
  const [items, setItems] = useState([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const director = role === 'diretor'
  const lead = role === 'coordenador' || director
    ? 'O que os professores estão fazendo com os alunos em dificuldade, e em que ponto está cada intervenção.'
    : 'O que você está fazendo com os alunos em dificuldade, e o próximo passo de cada intervenção.'

  useEffect(() => {
    request('/v1/classes').then((data) => setClasses(data.items ?? [])).catch(() => setClasses([]))
  }, [])

  useEffect(() => {
    let cancelled = false
    async function load() {
      setLoading(true)
      try {
        const query = new URLSearchParams()
        if (status && status !== 'todas') query.set('status', status)
        if (classId) query.set('class_id', classId)
        const data = await request(`/v1/interventions?${query}`)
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
  }, [status, classId])

  const set = (key, value) => {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    setParams(next, { replace: true })
  }

  const className = (id) => classes.find((item) => item.id === id)?.name ?? ''

  return (
    <div className="pe pl iv">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Intervenções</h1>
          <p className="pl-head__sub">{lead}</p>
        </div>
        {!director ? (
          <div className="iv-head-actions">
            <Link className="pe-btn pe-btn--primary" to="/diagnostico?visao=turma">Registrar pelo diagnóstico</Link>
          </div>
        ) : null}
      </div>
      <div className="pl-tools">
        <div className="pl-filters">
          {classes.length > 0 ? (
            <FilterSelect
              label="Turma"
              value={classId}
              options={classes.map((item) => ({ value: item.id, label: item.name }))}
              onChange={(value) => set('turma', value)}
            />
          ) : null}
        </div>
      </div>
      <div className="pl-tabs-row">
        <Tabs
          tabs={TABS}
          active={status}
          onChange={(id) => set('situacao', id === 'active' ? '' : id)}
          idPrefix="intervencoes"
          label="Filtrar por situação"
          panels={false}
          className="pe-tabs pl-tabs"
        />
      </div>
      {loading ? <p role="status" className="pe-loading pl-loading"><Spinner /> Carregando intervenções…</p> : null}
      {error ? <Banner tone="error">{error}</Banner> : null}
      {!loading && !error && items.length === 0 ? (
        <div className="pl-empty">
          <IconTrendUp className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">{status === 'active' ? 'Nenhuma intervenção em andamento' : 'Nenhuma intervenção neste filtro'}</h2>
            <p className="pl-empty__desc">
              {status === 'active'
                ? 'Quando uma habilidade estiver em dificuldade, registre o que vai ser feito com os alunos pelo Diagnóstico da turma.'
                : 'Troque a situação ou a turma.'}
            </p>
          </div>
          {status === 'active' && !director ? (
            <Link className="pe-btn pe-btn--primary" to="/diagnostico?visao=turma">Abrir o diagnóstico</Link>
          ) : null}
        </div>
      ) : null}
      {items.length > 0 ? (
        <ul className="pl-grid" data-testid="interventions-list">
          {items.map((item) => (
            <li className="plan-card" key={item.id}>
              <div className="plan-card__top">
                <h2 className="plan-card__h">
                  <Link className="plan-card__link" to={`/intervencoes/${item.id}`}>
                    <span className="plan-card__title">{item.title}</span>
                  </Link>
                </h2>
                <Tag tone={item.status === 'done' ? 'success' : item.status === 'canceled' ? 'neutral' : 'warning'}>
                  {STATUS[item.status] ?? item.status}
                </Tag>
              </div>
              <p className="plan-card__meta">
                {['Diagnóstico', className(item.class_id), item.subject, (item.skill_codes ?? []).join(', ')].filter(Boolean).join(' · ')}
              </p>
              <div className="plan-card__foot">
                <p className="plan-card__date">
                  {(item.student_ids ?? []).length} {(item.student_ids ?? []).length === 1 ? 'aluno' : 'alunos'}
                  {' · '}
                  {(item.activity_ids ?? []).length} {(item.activity_ids ?? []).length === 1 ? 'atividade' : 'atividades'}
                </p>
              </div>
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  )
}
