import { useEffect, useMemo, useState } from 'react'
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { ListEmpty } from '../components/ListPage.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { IconLessonPlan, IconPlus, IconSearch, IconSparkles, IconStar, IconTrash } from '../components/icons/Icons.jsx'
import { Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Banner, FilterSelect, Menu, Modal, Spinner } from '../components/ui.jsx'
import WizardModal from '../components/WizardModal.jsx'
import { canEditPlans, canReadPlans, canReviewPlans, filterPlans, planCardMeta, planListTabs, planSkillCodes, planStatus, planSummary } from '../lib/plans.js'
import { relativeDate } from '../lib/contentPath.js'
import { ALL_GRADES } from '../lib/schoolStage.js'
import { WIZARD_SUBJECTS } from '../lib/wizard.js'

const DATE_FMT = new Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: 'short', year: 'numeric' })
const PAGE_SIZE = 12

export default function PlansPage({ role, support }) {
  const navigate = useNavigate()
  const location = useLocation()
  const creating = location.pathname.endsWith('/novo')
  const [params, setParams] = useSearchParams()
  const [items, setItems] = useState([])
  const [classes, setClasses] = useState([])
  const [userId, setUserId] = useState('')
  const [error, setError] = useState('')
  const [feedback, setFeedback] = useState(null)
  const [loading, setLoading] = useState(true)
  const [busyId, setBusyId] = useState(null)
  const [confirm, setConfirm] = useState(null)
  const edit = canEditPlans(role, support)
  const read = canReadPlans(role, support)
  const review = canReviewPlans(role, support)
  const tabs = planListTabs(role, support)
  const tab = tabs.find((item) => item.id === params.get('tab'))?.id ?? 'todos'
  const q = params.get('q') ?? ''
  const subjects = params.getAll('subject')
  const grades = params.getAll('grade')
  const classIds = params.getAll('class_id')
  const favorite = params.get('favorite') === 'true'
  const page = Math.max(1, Number(params.get('page')) || 1)

  useEffect(() => {
    const flash = location.state?.flash
    if (!flash) return
    setFeedback({ tone: 'success', text: flash })
    navigate(location.pathname + location.search, { replace: true, state: {} })
  }, [location.pathname, location.search, location.state, navigate])

  useEffect(() => {
    if (!read) {
      setLoading(false)
      return undefined
    }
    let cancelled = false
    async function boot() {
      setLoading(true)
      try {
        const [data, classData, me] = await Promise.all([
          request('/v1/lesson-plans'),
          request('/v1/classes').catch(() => ({ items: [] })),
          request('/v1/auth/me').catch(() => ({})),
        ])
        if (!cancelled) {
          setItems(data.items ?? [])
          setClasses(classData.items ?? [])
          setUserId(me.user?.id ?? '')
          setError('')
        }
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    boot()
    return () => { cancelled = true }
  }, [read])

  const visible = useMemo(
    () => filterPlans(items, {
      tab,
      q,
      subject: subjects,
      grade: grades,
      favorite,
      origin: params.get('origin') ?? '',
      kind: params.get('kind') ?? '',
      class_id: classIds,
    }),
    [items, tab, q, subjects, grades, favorite, classIds, params],
  )
  const summary = planSummary(visible)
  const pageCount = Math.max(1, Math.ceil(visible.length / PAGE_SIZE))
  const currentPage = Math.min(page, pageCount)
  const paged = visible.slice((currentPage - 1) * PAGE_SIZE, currentPage * PAGE_SIZE)
  const filtered = Boolean(q || subjects.length || grades.length || classIds.length || favorite || params.get('origin') || params.get('kind'))
  const className = (id) => classes.find((item) => item.id === id)?.name ?? ''
  const canStar = (plan) => edit && plan.owner_id === userId

  function update(mutate) {
    const next = new URLSearchParams(params)
    mutate(next)
    next.delete('page')
    setParams(next, { replace: true })
  }

  async function reload() {
    const data = await request('/v1/lesson-plans')
    setItems(data.items ?? [])
  }

  async function run(plan, label, fn) {
    setBusyId(plan.id)
    setFeedback(null)
    try {
      await fn()
      await reload()
      setFeedback({ tone: 'success', text: `${label}: “${plan.title}”.` })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.message })
    } finally {
      setBusyId(null)
    }
  }

  async function exportPlan(plan, format) {
    const data = await request(`/v1/lesson-plans/${plan.id}/export?format=${format}`)
    const blob = new Blob([data.body ?? ''], { type: format === 'html' ? 'text/html' : 'text/markdown' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `${plan.title || 'plano'}.${format === 'html' ? 'html' : 'md'}`
    link.click()
    URL.revokeObjectURL(url)
  }

  if (!read) {
    return <ListEmpty icon={IconLessonPlan} title="Sem permissão" text="Planos de aula ficam com professor, coordenação e direção." />
  }

  return (
    <div className="pe pl">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Planos de aula</h1>
          <p className="pl-head__sub">
            {edit ? 'Crie com o Tuco a partir do tema, da BNCC ou de um livro.' : 'Consulte os planos de aula da escola.'}
          </p>
        </div>
        {edit ? (
          <Link className="pe-btn pe-btn--primary" to="/planos/novo">
            <IconPlus /> Novo plano
          </Link>
        ) : null}
      </div>

      {feedback ? <Banner tone={feedback.tone}>{feedback.text}</Banner> : null}
      {error ? (
        <Banner tone="error">
          {error}{' '}
          <button type="button" className="banner__inline" onClick={() => window.location.reload()}>Tentar de novo</button>
        </Banner>
      ) : null}

      <div className="pl-tools">
        <div className="pl-search">
          <IconSearch className="pl-search__icon" />
          <input
            className="pe-input pl-search__input"
            type="search"
            value={q}
            placeholder="Buscar por tema ou código BNCC"
            aria-label="Buscar planos"
            onChange={(e) => update((p) => { if (e.target.value) p.set('q', e.target.value); else p.delete('q') })}
          />
        </div>
        <div className="pl-filters">
          <FilterSelect
            label="Disciplinas"
            multiple
            value={subjects}
            options={WIZARD_SUBJECTS.map((item) => ({ value: item, label: item }))}
            onChange={(next) => update((p) => { p.delete('subject'); next.forEach((value) => p.append('subject', value)) })}
          />
          <FilterSelect
            label="Séries"
            multiple
            value={grades}
            options={ALL_GRADES.map((item) => ({ value: item, label: item }))}
            onChange={(next) => update((p) => { p.delete('grade'); next.forEach((value) => p.append('grade', value)) })}
          />
          <FilterSelect
            label="Turmas"
            multiple
            value={classIds}
            options={classes.map((item) => ({ value: item.id, label: item.name }))}
            onChange={(next) => update((p) => { p.delete('class_id'); next.forEach((value) => p.append('class_id', value)) })}
          />
          <FilterSelect
            label="Origem"
            value={params.get('origin') ?? ''}
            options={[
              { value: 'ai', label: 'Gerado com IA' },
              { value: 'manual', label: 'Manual' },
              { value: 'duplicate', label: 'Cópia' },
            ]}
            onChange={(v) => update((p) => { if (v) p.set('origin', v); else p.delete('origin') })}
          />
          <FilterSelect
            label="Tipo"
            value={params.get('kind') ?? ''}
            options={[
              { value: 'aula', label: 'Plano de aula' },
              { value: 'anual', label: 'Bimestre, trimestre, semestre ou ano' },
            ]}
            onChange={(v) => update((p) => { if (v) p.set('kind', v); else p.delete('kind') })}
          />
          <button type="button" className="filter__trigger pl-fav" aria-pressed={favorite} onClick={() => update((p) => { if (favorite) p.delete('favorite'); else p.set('favorite', 'true') })}>
            <IconStar filled={favorite} /> Favoritos
          </button>
        </div>
      </div>

      <div className="pl-tabs-row">
        <Tabs
          tabs={tabs.map((item) => ({ id: item.id, label: item.label, count: item.id === tab ? visible.length : undefined }))}
          active={tab}
          onChange={(id) => update((p) => { if (id === 'todos') p.delete('tab'); else p.set('tab', id) })}
          idPrefix="situacao"
          label="Filtrar por situação"
          panels={false}
          className="pe-tabs pl-tabs"
        />
        {tab === 'lixeira' && visible.length > 0 && edit ? (
          <button type="button" className="pe-btn pe-btn--ghost pl-danger" onClick={() => setConfirm({ kind: 'trash', count: visible.length })}>
            <IconTrash /> Esvaziar lixeira
          </button>
        ) : null}
      </div>

      {!loading && !error && visible.length > 0 ? (
        <p className="pl-summary">
          {summary.total} plano{summary.total === 1 ? '' : 's'} · {summary.createdThisMonth} criado{summary.createdThisMonth === 1 ? '' : 's'} neste mês · {summary.byAI} gerado
          {summary.byAI === 1 ? '' : 's'} com IA nesta página
        </p>
      ) : null}

      {loading ? (
        <p role="status" className="pe-loading pl-loading">
          <Spinner /> Carregando planos…
        </p>
      ) : null}

      {!loading && !error && visible.length === 0 ? (
        <ListEmpty
          icon={IconLessonPlan}
          title={filtered ? 'Nenhum plano com esses filtros' : tab === 'lixeira' ? 'A lixeira está vazia' : 'Nenhum plano ainda'}
          text={filtered ? 'Tente outro termo ou limpe os filtros.' : tab === 'lixeira' ? 'Planos movidos para a lixeira aparecem aqui.' : 'Conte o tema da aula e o Tuco monta o plano com objetivos, etapas, atividades e habilidades da BNCC.'}
          action={!filtered && tab !== 'lixeira' && edit ? <Link className="pe-btn pe-btn--primary" to="/planos/novo"><IconPlus /> Criar o primeiro plano</Link> : null}
        />
      ) : null}

      {!loading && !error && paged.length > 0 ? (
        <ul className="pl-grid">
          {paged.map((plan) => {
            const status = planStatus(plan)
            const codes = planSkillCodes(plan)
            const meta = planCardMeta(plan, className)
            const trashed = plan.status === 'trashed'
            return (
              <li key={plan.id} className={`plan-card${busyId === plan.id ? ' plan-card--busy' : ''}`}>
                <div className="plan-card__top">
                  <h2 className="plan-card__h">
                    {trashed ? (
                      <span className="plan-card__title">{plan.title}</span>
                    ) : (
                      <Link className="plan-card__link" to={`/planos/${plan.id}`}>
                        <span className="plan-card__title">{plan.title}</span>
                      </Link>
                    )}
                  </h2>
                  <Tag tone={status.tone}>{status.label}</Tag>
                </div>
                <p className="plan-card__meta">{meta.join(' · ')}</p>
                {codes.length > 0 ? (
                  <ul className="plan-card__codes" aria-label="Habilidades BNCC">
                    {codes.slice(0, 4).map((code) => <li key={code} className="plan-card__code">{code}</li>)}
                    {codes.length > 4 ? <li className="plan-card__code">+{codes.length - 4}</li> : null}
                  </ul>
                ) : null}
                <div className="plan-card__foot">
                  <p className="plan-card__date">
                    {plan.status === 'published' && plan.updated_at
                      ? `Publicado em ${DATE_FMT.format(new Date(plan.updated_at))}`
                      : plan.updated_at ? `Atualizado ${relativeDate(plan.updated_at)}` : ''}
                  </p>
                  <div className="plan-card__tools">
                    {plan.origin === 'ai' ? <span className="plan-card__ai" title="Gerado com IA" aria-label="Gerado com IA"><IconSparkles /></span> : null}
                    {canStar(plan) ? (
                      <button type="button" className="pe-icon-btn plan-card__star" aria-label={plan.favorite ? 'Remover dos favoritos' : 'Marcar como favorito'} aria-pressed={plan.favorite} onClick={() => run(plan, plan.favorite ? 'Removido dos favoritos' : 'Adicionado aos favoritos', () => request(`/v1/lesson-plans/${plan.id}/favorite`, { method: plan.favorite ? 'DELETE' : 'PUT' }))}>
                        <IconStar filled={plan.favorite} />
                      </button>
                    ) : plan.favorite ? (
                      <span className="plan-card__star plan-card__star--static" aria-label="Favorito"><IconStar filled /></span>
                    ) : null}
                    <Menu
                      label={`Ações de ${plan.title}`}
                      items={[
                        { label: 'Abrir', disabled: trashed, onSelect: () => navigate(`/planos/${plan.id}`) },
                        { label: 'Aprovar', hidden: !review || !plan.awaiting_review, onSelect: () => run(plan, 'Plano aprovado e publicado', () => request(`/v1/lesson-plans/${plan.id}/approve`, { method: 'POST', body: {} })) },
                        { label: 'Duplicar', hidden: !edit, disabled: trashed, onSelect: () => run(plan, 'Plano duplicado', async () => {
                          const copy = await request(`/v1/lesson-plans/${plan.id}/duplicate`, { method: 'POST', body: {} })
                          navigate(`/planos/${copy.id}`, { state: { flash: 'Plano duplicado.' } })
                        }) },
                        { label: 'Exportar Markdown', disabled: trashed, onSelect: () => run(plan, 'Plano exportado', () => exportPlan(plan, 'markdown')) },
                        { label: 'Exportar HTML', disabled: trashed, onSelect: () => run(plan, 'Plano exportado', () => exportPlan(plan, 'html')) },
                        { label: plan.status === 'archived' ? 'Desarquivar' : 'Arquivar', hidden: !edit || trashed, onSelect: () => run(plan, plan.status === 'archived' ? 'Plano desarquivado' : 'Plano arquivado', () => request(`/v1/lesson-plans/${plan.id}/${plan.status === 'archived' ? 'unarchive' : 'archive'}`, { method: 'POST', body: {} })) },
                        { label: trashed ? 'Restaurar da lixeira' : 'Mover para a lixeira', hidden: !edit, danger: !trashed, onSelect: () => run(plan, trashed ? 'Plano restaurado' : 'Plano movido para a lixeira', () => request(trashed ? `/v1/lesson-plans/${plan.id}/restore` : `/v1/lesson-plans/${plan.id}`, { method: trashed ? 'POST' : 'DELETE' })) },
                        { label: 'Excluir definitivamente', hidden: !edit || !trashed, danger: true, onSelect: () => setConfirm({ kind: 'plan', plan }) },
                      ]}
                    />
                  </div>
                </div>
              </li>
            )
          })}
        </ul>
      ) : null}

      {!loading && visible.length > PAGE_SIZE ? (
        <footer className="plans__foot pl-foot">
          <span className="pl-foot__count">Mostrando {paged.length} de {visible.length} plano{visible.length === 1 ? '' : 's'}</span>
          <div className="pl-foot__pager">
            <button type="button" className="pe-btn pe-btn--secondary" disabled={currentPage <= 1} onClick={() => { const next = new URLSearchParams(params); next.delete('page'); setParams(next) }}>Primeira</button>
            <button type="button" className="pe-btn pe-btn--secondary" disabled={currentPage >= pageCount} onClick={() => { const next = new URLSearchParams(params); next.set('page', String(currentPage + 1)); setParams(next) }}>Próxima</button>
          </div>
        </footer>
      ) : null}

      {confirm ? (
        <PurgeConfirm
          confirm={confirm}
          onCancel={() => setConfirm(null)}
          onDone={async (message) => {
            setConfirm(null)
            await reload()
            setFeedback({ tone: 'success', text: message })
          }}
          onError={(err) => {
            setConfirm(null)
            setFeedback({ tone: 'error', text: err.message })
          }}
        />
      ) : null}

      {creating && edit ? <WizardModal onClose={() => navigate('/planos')} /> : null}
    </div>
  )
}

function PurgeConfirm({ confirm, onCancel, onDone, onError }) {
  const [busy, setBusy] = useState(false)
  const isPlan = confirm.kind === 'plan'

  async function run() {
    setBusy(true)
    try {
      if (isPlan) {
        await request(`/v1/lesson-plans/${confirm.plan.id}/purge`, { method: 'DELETE' })
        onDone(`"${confirm.plan.title}" foi excluído em definitivo.`)
      } else {
        const data = await request('/v1/lesson-plans')
        const trashed = (data.items ?? []).filter((item) => item.status === 'trashed')
        for (const item of trashed) {
          await request(`/v1/lesson-plans/${item.id}/purge`, { method: 'DELETE' })
        }
        onDone(trashed.length === 0 ? 'Nada foi excluído — a lixeira já estava vazia.' : `${trashed.length} plano${trashed.length === 1 ? '' : 's'} excluído${trashed.length === 1 ? '' : 's'} em definitivo.`)
      }
    } catch (err) {
      onError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title={isPlan ? 'Excluir definitivamente?' : 'Esvaziar a lixeira?'}
      onClose={busy ? () => {} : onCancel}
      footer={(
        <>
          <button type="button" className="btn btn--ghost" onClick={onCancel} disabled={busy}>Cancelar</button>
          <button type="button" className="btn btn--danger" onClick={run} disabled={busy}>
            {busy ? <Spinner /> : <IconTrash />}
            {isPlan ? 'Excluir para sempre' : 'Esvaziar para sempre'}
          </button>
        </>
      )}
    >
      <p className="purge-warn">
        {isPlan ? <>O plano <strong>“{confirm.plan.title}”</strong> e todo o seu histórico de versões serão apagados.</> : <>Todos os planos na lixeira e o histórico de versões deles serão apagados.{confirm.count > 0 ? ` Hoje há ${confirm.count} na lixeira.` : ''}</>}
      </p>
      <p className="purge-warn purge-warn--strong">Esta ação não pode ser desfeita.</p>
    </Modal>
  )
}
