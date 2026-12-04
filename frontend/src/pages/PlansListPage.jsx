import { useCallback, useEffect, useMemo, useState } from 'react'
import { Outlet, useNavigate, useSearchParams } from 'react-router-dom'

import {
  archivePlan,
  approvePlan,
  duplicatePlan,
  emptyTrash,
  exportPlan,
  listPlans,
  purgePlan,
  restorePlan,
  setFavorite,
  trashPlan,
  unarchivePlan,
} from '../api/lessonPlans.js'
import { useAsync } from '../hooks/useAsync.js'
import { usePageSize } from '../hooks/usePagination.js'
import { PageSizeSelect } from '../components/Pagination.jsx'
import { useAuth } from '../hooks/useAuth.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { showApproveAction } from '../lib/rolePath.js'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, FilterSelect, Menu, Modal, Spinner, StatusBadge, Chip } from '../components/ui.jsx'
import {
  IconCalendarEvent,
  IconClock,
  IconReports,
  IconSearch,
  IconSparkles,
  IconStar,
  IconTrash,
  IconTrendUp,
  IconViewGrid,
  IconViewList,
  IconViewRows,
} from '../components/icons/Icons.jsx'
import { PlanIcon } from '../components/PlanIcon.jsx'
import { listClasses } from '../api/classes.js'
import {
  durationLabel,
  relativeDate,
  setClassNames,
} from '../lib/format.js'
import { annualCardFact, annualSkills, scopeChip } from '../lib/annual.js'
import { useClassNames } from '../hooks/useClassNames.js'
import './PlansListPage.css'

/**
 * Lista de Planos de Aula.
 *
 * Todo estado de consulta vive na URL: recarregar a página, voltar no histórico
 * e mandar o link para alguém devolvem a mesma lista.
 */

const TABS = [
  { id: 'todos', label: 'Todos', params: {} },
  { id: 'rascunhos', label: 'Rascunhos', params: { status: 'draft' } },
  { id: 'publicados', label: 'Publicados', params: { status: 'published' } },
  { id: 'compartilhados', label: 'Compartilhados comigo', params: { shared: 'true' } },
  { id: 'arquivados', label: 'Arquivados', params: { status: 'archived' } },
  { id: 'lixeira', label: 'Lixeira', params: { status: 'trashed' } },
]

const SUBJECTS = [
  'Matemática',
  'Português',
  'História',
  'Ciências',
  'Geografia',
  'Inglês',
  'Arte',
]

const GRADES = ['6º ano', '7º ano', '8º ano', '9º ano', '1º ano EM', '2º ano EM', '3º ano EM']


export default function PlansListPage() {
  const classListLabel = useClassNames()
  const navigate = useNavigate()
  const { readOnly, href, isCoordinator, scopeLabel } = useRole()
  const { user } = useAuth()
  // Só o autor favorita: o favorito é do plano, não de cada usuário (M8).
  const canStar = (plan) => !readOnly && plan.owner_id === user?.id
  const [params, setParams] = useSearchParams()
  const [feedback, setFeedback] = useState(null)
  const [busyId, setBusyId] = useState(null)
  const [view, setView] = useState('rows')
  const [confirm, setConfirm] = useState(null)

  const tab = params.get('tab') ?? 'todos'
  const q = params.get('q') ?? ''
  const subjects = params.getAll('subject')
  const grades = params.getAll('grade')
  const classes = params.getAll('class_id')
  const cursor = params.get('cursor') ?? ''
  const [pageSize, setPageSize] = usePageSize()
  const activeTab = TABS.find((t) => t.id === tab) ?? TABS[0]
  const { data: classesData } = useAsync((signal) => listClasses(signal, { year: 'all' }))
  useEffect(() => {
    if (Array.isArray(classesData?.items)) setClassNames(classesData.items)
  }, [classesData])
  const classFilterOptions = useMemo(() => {
    const items = Array.isArray(classesData?.items) ? classesData.items : []
    return items.map((c) => ({ value: c.id, label: c.name }))
  }, [classesData])

  // O filtro enviado ao backend combina a aba com os filtros suspensos. Aba e
  // filtro de status são a mesma dimensão, então a aba manda.
  const filters = useMemo(
    () => ({
      q: q || undefined,
      status: activeTab.params.status,
      shared: activeTab.params.shared === 'true',
      // O backend aceita um valor por dimensão; com mais de um selecionado,
      // filtramos no cliente (ver `visible` abaixo) e mandamos só o primeiro
      // para o banco continuar usando índice.
      subject: subjects.length === 1 ? subjects[0] : undefined,
      grade: grades.length === 1 ? grades[0] : undefined,
      classId: classes.length === 1 ? classes[0] : undefined,
      // O filtro Origem gravava ?origin= mas nunca chegava à API.
      origin: params.get('origin') || undefined,
      kind: params.get('kind') || undefined, // FR-46
      limit: pageSize,
      cursor: cursor || undefined,
    }),
    [q, activeTab, subjects, grades, classes, cursor, params, pageSize]
  )

  const key = `${params.toString()}|${pageSize}`
  const { data, error, loading, reload } = useAsync(
    (signal) => listPlans(filters, signal),
    { deps: [key] }
  )

  const items = data?.items ?? []

  // Refina no cliente quando há múltipla seleção — o backend já reduziu o
  // conjunto, aqui só cortamos o excedente.
  const visible = items.filter((plan) => {
    if (subjects.length > 1 && !subjects.includes(plan.info.subject)) return false
    if (grades.length > 1 && !grades.includes(plan.info.grade)) return false
    if (classes.length > 1 && !plan.info.class_ids?.some((c) => classes.includes(c))) {
      return false
    }
    return true
  })

  const update = useCallback(
    (mutate) => {
      const next = new URLSearchParams(params)
      mutate(next)
      next.delete('cursor') // qualquer mudança de filtro volta à primeira página
      setParams(next, { replace: true })
    },
    [params, setParams]
  )

  /** Executa uma ação do menu e recarrega a lista. */
  const run = async (plan, label, fn) => {
    setBusyId(plan.id)
    setFeedback(null)
    try {
      await fn()
      await reload()
      setFeedback({ tone: 'success', text: `${label}: “${plan.info.title}”.` })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage ?? 'Não foi possível concluir a ação.' })
    } finally {
      setBusyId(null)
    }
  }

  const menuFor = (plan) => {
    const trashed = plan.status === 'trashed'
    const archived = plan.status === 'archived'
    const items = [
      {
        label: 'Abrir',
        onSelect: () => navigate(href(`/planos/${plan.id}`)),
        disabled: trashed,
      },
      {
        label: 'Aprovar',
        hidden: !showApproveAction(isCoordinator, plan.status),
        onSelect: () => run(plan, 'Plano aprovado e publicado', () => approvePlan(plan.id)),
      },
      {
        label: 'Duplicar',
        hidden: readOnly,
        onSelect: () => run(plan, 'Plano duplicado', async () => {
          const copy = await duplicatePlan(plan.id)
          navigate(href(`/planos/${copy.id}`), {
            state: { flash: 'Plano duplicado.' },
          })
        }),
        disabled: trashed,
      },
      {
        label: 'Exportar Markdown',
        onSelect: () => run(plan, 'Plano exportado', () => exportPlan(plan.id, 'markdown')),
        disabled: trashed,
      },
      {
        label: 'Exportar HTML',
        onSelect: () => run(plan, 'Plano exportado', () => exportPlan(plan.id, 'html')),
        disabled: trashed,
      },
      {
        label: archived ? 'Desarquivar' : 'Arquivar',
        hidden: readOnly || trashed,
        onSelect: () =>
          run(
            plan,
            archived ? 'Plano desarquivado' : 'Plano arquivado',
            () => (archived ? unarchivePlan(plan.id) : archivePlan(plan.id))
          ),
      },
      {
        label: trashed ? 'Restaurar da lixeira' : 'Mover para a lixeira',
        hidden: readOnly,
        danger: !trashed,
        onSelect: () =>
          run(
            plan,
            trashed ? 'Plano restaurado' : 'Plano movido para a lixeira',
            () => (trashed ? restorePlan(plan.id) : trashPlan(plan.id))
          ),
      },
      {
        label: 'Excluir definitivamente',
        hidden: readOnly || !trashed,
        danger: true,
        onSelect: () => setConfirm({ kind: 'plan', plan }),
      },
    ]
    return items
  }

  const toggleFavorite = (plan) => {
    if (!canStar(plan)) return
    run(
      plan,
      plan.favorite ? 'Removido dos favoritos' : 'Adicionado aos favoritos',
      () => setFavorite(plan.id, !plan.favorite)
    )
  }

  return (
    <div className="page">
      <div className="page__main">
        <header className="page-head">
          <div>
            <h1 className="page-head__title">Planos de Aula</h1>
            <p className="page-head__subtitle">
              {readOnly
                ? `Consulte os planos de aula ${scopeLabel}.`
                : 'Gerencie, consulte e organize seus planos de aula.'}
            </p>
          </div>
        </header>

        {feedback && (
          <Banner
            tone={feedback.tone}
            onClose={() => setFeedback(null)}
          >
            {feedback.text}
          </Banner>
        )}

        <section className="card plans">
          {/* --------------------------------------------------- filtros --- */}
          <div className="plans__toolbar">
            <div className="plans__search">
              <IconSearch className="plans__search-icon" />
              <input
                className="plans__search-input"
                type="search"
                value={q}
                placeholder="Buscar planos, temas ou código BNCC…"
                onChange={(e) => update((p) => {
                  if (e.target.value) p.set('q', e.target.value)
                  else p.delete('q')
                })}
                aria-label="Buscar planos"
              />
            </div>

            <FilterSelect
              label="Disciplinas"
              multiple
              value={subjects}
              options={SUBJECTS.map((s) => ({ value: s, label: s }))}
              onChange={(next) => update((p) => {
                p.delete('subject')
                next.forEach((v) => p.append('subject', v))
              })}
            />
            <FilterSelect
              label="Séries"
              multiple
              value={grades}
              options={GRADES.map((g) => ({ value: g, label: g }))}
              onChange={(next) => update((p) => {
                p.delete('grade')
                next.forEach((v) => p.append('grade', v))
              })}
            />
            <FilterSelect
              label="Turmas"
              multiple
              value={classes}
              options={classFilterOptions}
              onChange={(next) => update((p) => {
                p.delete('class_id')
                next.forEach((v) => p.append('class_id', v))
              })}
            />
            <FilterSelect
              label="Origem"
              value={params.get('origin') ?? ''}
              options={[
                { value: 'ai', label: 'Gerado com IA' },
                { value: 'manual', label: 'Manual' },
                { value: 'duplicate', label: 'Cópia' },
              ]}
              onChange={(v) => update((p) => (v ? p.set('origin', v) : p.delete('origin')))}
            />
            <FilterSelect
              label="Tipo"
              value={params.get('kind') ?? ''}
              options={[
                { value: 'aula', label: 'Plano de aula' },
                { value: 'anual', label: 'Bimestre, trimestre, semestre ou ano' },
              ]}
              onChange={(v) => update((p) => (v ? p.set('kind', v) : p.delete('kind')))}
            />

            <button
              type="button"
              className="plans__favorite-filter"
              aria-pressed={params.get('favorite') === 'true'}
              onClick={() => update((p) =>
                p.get('favorite') === 'true' ? p.delete('favorite') : p.set('favorite', 'true')
              )}
            >
              <IconStar filled={params.get('favorite') === 'true'} /> Favoritos
            </button>
          </div>

          {/* ------------------------------------------------------ abas --- */}
          <div className="plans__tabs-row">
            <nav className="plans__tabs" aria-label="Filtrar por situação">
              {TABS.map((t) => (
                <button
                  key={t.id}
                  type="button"
                  className={`plans__tab${t.id === tab ? ' plans__tab--active' : ''}`}
                  onClick={() => update((p) => {
                    if (t.id === 'todos') p.delete('tab')
                    else p.set('tab', t.id)
                  })}
                >
                  {t.label}
                  {t.id === tab && data?.total !== undefined && (
                    <span className="plans__tab-count">{data.total}</span>
                  )}
                </button>
              ))}
            </nav>

            {tab === 'lixeira' && visible.length > 0 && (
              <button
                type="button"
                className="plans__danger"
                onClick={() => setConfirm({ kind: 'trash', count: data?.total ?? 0 })}
              >
                <IconTrash /> Esvaziar lixeira
              </button>
            )}

            <div className="plans__view" role="group" aria-label="Visualização">
              {[
                { id: 'list', Icon: IconViewList },
                { id: 'grid', Icon: IconViewGrid },
                { id: 'rows', Icon: IconViewRows },
              ].map(({ id, Icon }) => (
                <button
                  key={id}
                  type="button"
                  className={`plans__view-btn${view === id ? ' plans__view-btn--active' : ''}`}
                  aria-pressed={view === id}
                  aria-label={`Visualização ${id}`}
                  onClick={() => setView(id)}
                >
                  <Icon />
                </button>
              ))}
            </div>
          </div>

          {/* ----------------------------------------------------- lista --- */}
          {loading && <PanelLoading rows={4} label="Carregando planos" />}

          {!loading && error && <PanelError error={error} onRetry={reload} />}

          {!loading && !error && visible.length === 0 && (
            <PanelEmpty
              message={
                q || subjects.length || grades.length || classes.length
                  ? 'Nenhum plano corresponde a esses filtros.'
                  : tab === 'lixeira'
                    ? 'A lixeira está vazia.'
                    : 'Ainda não existem planos de aula.'
              }
              actionLabel={tab === 'lixeira' || readOnly ? undefined : 'Criar primeiro plano'}
              onAction={tab === 'lixeira' || readOnly ? undefined : () => navigate(href('/planos/novo'))}
            />
          )}

          {!loading && !error && visible.length > 0 && (
            <ul className={`plan-list plan-list--${view}`}>
              {visible.map((plan) => (
                <li key={plan.id} className={`plan-card${busyId === plan.id ? ' plan-card--busy' : ''}`}>
                  {canStar(plan) && (
                    <button
                      type="button"
                      className="plan-card__star"
                      aria-label={plan.favorite ? 'Remover dos favoritos' : 'Marcar como favorito'}
                      aria-pressed={plan.favorite}
                      onClick={() => toggleFavorite(plan)}
                    >
                      <IconStar filled={plan.favorite} />
                    </button>
                  )}
                  {!canStar(plan) && plan.favorite && (
                    <span className="plan-card__star plan-card__star--static" aria-label="Favorito">
                      <IconStar filled />
                    </span>
                  )}

                  <button
                    type="button"
                    className="plan-card__open"
                    onClick={() => navigate(href(`/planos/${plan.id}`))}
                    disabled={plan.status === 'trashed'}
                  >
                    <PlanIcon subject={plan.info.subject} />

                    <div className="plan-card__body">
                      <span className="plan-card__heading">
                        <span className="plan-card__title">{plan.info.title}</span>
                        {plan.kind === 'anual' && <Chip tone="neutral">{scopeChip(plan.content.annual)}</Chip>}
                      </span>
                      <span className="plan-card__meta">
                        {[
                          plan.info.subject,
                          plan.info.grade,
                          classListLabel(plan.info.class_ids) &&
                            `Turma ${classListLabel(plan.info.class_ids)}`,
                        ]
                          .filter(Boolean)
                          .map((part, i) => (
                            <span key={part}>
                              {i > 0 && <span className="dot">•</span>} {part}
                            </span>
                          ))}
                      </span>
                      <span className="plan-card__bncc">
                        {(() => {
                          // No plano anual as habilidades ficam nas unidades.
                          const refs = [
                            ...(plan.content.competencies ?? []),
                            ...(plan.content.skills ?? []),
                            ...annualSkills(plan.content.annual),
                          ]
                          return (
                            <>
                              {refs.slice(0, 2).map((ref) => (
                                <Chip key={ref.code}>{ref.code}</Chip>
                              ))}
                              {refs.length > 2 && <Chip tone="neutral">+{refs.length - 2}</Chip>}
                            </>
                          )
                        })()}
                      </span>
                    </div>

                    <div className="plan-card__facts">
                      <span className="plan-card__fact">
                        <IconCalendarEvent />
                        <span>
                          <em>Atualizado</em>
                          {relativeDate(plan.updated_at)}
                        </span>
                      </span>
                      <span className="plan-card__fact">
                        <IconClock />
                        {plan.kind === 'anual' ? (
                          <span>
                            <em>{annualCardFact(plan.content.annual).label}</em>
                            {annualCardFact(plan.content.annual).value}
                          </span>
                        ) : (
                          <span>
                            <em>Tempo</em>
                            {durationLabel(plan.info.duration_minutes)}
                          </span>
                        )}
                      </span>
                    </div>
                  </button>

                  <div className="plan-card__side">
                    {plan.origin === 'ai' && (
                      <span className="plan-card__ai" title="Gerado com IA">
                        <IconSparkles />
                      </span>
                    )}
                    <StatusBadge status={plan.status} />
                    <Menu items={menuFor(plan)} label={`Ações de ${plan.info.title}`} />
                  </div>
                </li>
              ))}
            </ul>
          )}

          {/* ------------------------------------------------- paginação --- */}
          {!loading && !error && visible.length > 0 && (
            <footer className="plans__foot">
              <span className="plans__count">
                Mostrando {visible.length} de {data.total} plano
                {data.total === 1 ? '' : 's'}
              </span>
              <div className="plans__pager">
                <button
                  type="button"
                  className="plans__pager-btn"
                  disabled={!cursor}
                  onClick={() => update((p) => p.delete('cursor'))}
                >
                  Primeira
                </button>
                <button
                  type="button"
                  className="plans__pager-btn"
                  disabled={!data.next_cursor}
                  onClick={() => {
                    const next = new URLSearchParams(params)
                    next.set('cursor', data.next_cursor)
                    setParams(next)
                  }}
                >
                  Próxima
                </button>
              </div>
              <PageSizeSelect
                value={pageSize}
                onChange={(n) => {
                  setPageSize(n)
                  update((p) => p.delete('cursor')) // novo tamanho recomeça da primeira página
                }}
              />
            </footer>
          )}
        </section>
      </div>

      {/* ------------------------------------------------------- trilha --- */}
      <aside className="page__rail">
        <Insights plans={items} total={data?.total} />
      </aside>

      {confirm && (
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
            setFeedback({ tone: 'error', text: err.userMessage })
          }}
        />
      )}

      {/* Wizard de criação, quando a rota é /planos/novo. */}
      <Outlet />
    </div>
  )
}

/**
 * Insights rápidos.
 *
 * Derivados da própria listagem — não há endpoint de analytics para este módulo.
 */
function Insights({ plans, total }) {
  const now = new Date()
  const thisMonth = plans.filter((p) => {
    const d = new Date(p.created_at)
    return d.getMonth() === now.getMonth() && d.getFullYear() === now.getFullYear()
  }).length

  const byAI = plans.filter((p) => p.origin === 'ai').length

  const topSubjects = Object.entries(
    plans.reduce((acc, p) => {
      const key = p.info.subject || 'Sem disciplina'
      acc[key] = (acc[key] ?? 0) + 1
      return acc
    }, {})
  )
    .sort((a, b) => b[1] - a[1])
    .slice(0, 3)

  return (
    <section className="card insights">
      <h2 className="insights__head">
        <IconReports /> Insights rápidos
      </h2>

      <div className="insight">
        <span className="insight__label">Planos criados neste mês</span>
        <div className="insight__row">
          <span className="insight__value">{thisMonth}</span>
          <IconTrendUp className="insight__trend" />
        </div>
        <span className="insight__foot">
          {total ?? 0} plano{total === 1 ? '' : 's'} no total
        </span>
      </div>

      <div className="insight">
        <span className="insight__label">Gerados com IA</span>
        <div className="insight__row">
          <span className="insight__value">{byAI}</span>
          <IconSparkles className="insight__trend" />
        </div>
        <span className="insight__foot">
          de {plans.length} nesta página
        </span>
      </div>

      {topSubjects.length > 0 && (
        <div className="insight">
          <span className="insight__label">Disciplinas mais usadas</span>
          <ol className="insight__list">
            {topSubjects.map(([subject, count]) => (
              <li key={subject}>
                {subject} ({count})
              </li>
            ))}
          </ol>
        </div>
      )}
    </section>
  )
}

/**
 * Confirmação de exclusão definitiva — FR-37.
 *
 * Diálogo em vez de `window.confirm` porque a ação é irreversível e apaga o
 * histórico: vale gastar uma tela dizendo exatamente o que será perdido.
 */
function PurgeConfirm({ confirm, onCancel, onDone, onError }) {
  const [busy, setBusy] = useState(false)
  const isPlan = confirm.kind === 'plan'

  const run = async () => {
    setBusy(true)
    try {
      if (isPlan) {
        await purgePlan(confirm.plan.id)
        onDone(`"${confirm.plan.info.title}" foi excluído em definitivo.`)
      } else {
        const { purged } = await emptyTrash()
        onDone(
          purged === 0
            ? 'Nada foi excluído — a lixeira já estava vazia.'
            : `${purged} plano${purged === 1 ? '' : 's'} excluído${purged === 1 ? '' : 's'} em definitivo.`
        )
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
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onCancel} disabled={busy}>
            Cancelar
          </button>
          <button type="button" className="btn btn--danger" onClick={run} disabled={busy}>
            {busy ? <Spinner /> : <IconTrash />}
            {isPlan ? 'Excluir para sempre' : 'Esvaziar para sempre'}
          </button>
        </>
      }
    >
      <p className="purge-warn">
        {isPlan ? (
          <>
            O plano <strong>“{confirm.plan.info.title}”</strong> e todo o seu histórico de
            versões serão apagados.
          </>
        ) : (
          <>
            Todos os planos na lixeira e o histórico de versões deles serão apagados.
            {confirm.count > 0 && ` Hoje há ${confirm.count} na lixeira.`}
          </>
        )}
      </p>
      <p className="purge-warn purge-warn--strong">
        Esta ação não pode ser desfeita.
      </p>
    </Modal>
  )
}
