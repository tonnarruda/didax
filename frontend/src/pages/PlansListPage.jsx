import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link, Outlet, useLocation, useNavigate, useSearchParams } from 'react-router-dom'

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
import { ownsContent } from '../lib/session.js'
import { Banner, FilterSelect, Menu, Modal, Spinner } from '../components/ui.jsx'
import { Tag } from '../components/planEditor/PlanEditorParts.jsx'
import {
  IconLessonPlan,
  IconPlus,
  IconSearch,
  IconSparkles,
  IconStar,
  IconTrash,
} from '../components/icons/Icons.jsx'
import { listClasses } from '../api/classes.js'
import { relativeDate, setClassNames } from '../lib/format.js'
import { annualCardFact, annualSkills, scopeChip } from '../lib/annual.js'
import { useClassNames } from '../hooks/useClassNames.js'
import { Tabs } from '../components/Tabs.jsx'
// Botões, selos, avisos e abas no padrão do editor do plano (prefixo pe-).
import './PlanEditorPage.css'
import './PlansListPage.css'
import { planStatus } from '../lib/planStatus.js'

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

/** Selo de status no cartão. */
// Coordenação e direção não têm plano próprio: não recebem compartilhamento nem
// arquivam ou excluem, então essas abas não servem a elas. E só enxergam
// rascunhos enviados para aprovação, daí o rótulo.
const SCHOOL_VIEW_TABS = TABS.filter((t) => ['todos', 'rascunhos', 'publicados'].includes(t.id)).map((t) =>
  t.id === 'rascunhos' ? { ...t, label: 'Em aprovação' } : t,
)

const DATE_FMT = new Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: 'short', year: 'numeric' })

const GRADES = ['6º ano', '7º ano', '8º ano', '9º ano', '1º ano EM', '2º ano EM', '3º ano EM']


export default function PlansListPage() {
  const classListLabel = useClassNames()
  const navigate = useNavigate()
  const { readOnly, href, isCoordinator, isDirector, scopeLabel } = useRole()
  const { user } = useAuth()
  // Só o autor favorita: o favorito é do plano, não de cada usuário (M8).
  const canStar = (plan) => !readOnly && ownsContent(user, plan.owner_id)
  const [params, setParams] = useSearchParams()
  const [feedback, setFeedback] = useState(null)
  const location = useLocation()

  // Mensagem deixada por quem navegou até aqui (ex.: plano devolvido pela coordenação).
  useEffect(() => {
    const flash = location.state?.flash
    if (!flash) return
    setFeedback({ tone: 'success', text: flash })
    navigate(location.pathname + location.search, { replace: true, state: {} })
  }, [location.pathname, location.search, location.state, navigate])
  const [busyId, setBusyId] = useState(null)
  const [confirm, setConfirm] = useState(null)

  const tabs = isCoordinator || isDirector ? SCHOOL_VIEW_TABS : TABS
  // Aba que não existe para o perfil (link antigo, ?tab=lixeira) cai em Todos.
  const tab = tabs.find((t) => t.id === params.get('tab'))?.id ?? 'todos'
  const q = params.get('q') ?? ''
  const subjects = params.getAll('subject')
  const grades = params.getAll('grade')
  const classes = params.getAll('class_id')
  const cursor = params.get('cursor') ?? ''
  const [pageSize, setPageSize] = usePageSize()
  const activeTab = tabs.find((t) => t.id === tab) ?? tabs[0]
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

  const total = data?.total ?? 0
  const now = new Date()
  const createdThisMonth = items.filter((p) => {
    const d = new Date(p.created_at)
    return d.getMonth() === now.getMonth() && d.getFullYear() === now.getFullYear()
  }).length
  const byAI = items.filter((p) => p.origin === 'ai').length
  const filtered = q || subjects.length || grades.length || classes.length || params.get('origin') || params.get('kind') || params.get('favorite')

  return (
    <div className="pe pl">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Planos de aula</h1>
          <p className="pl-head__sub">
            {readOnly
              ? `Consulte os planos de aula ${scopeLabel}.`
              : 'Crie com o Tuco a partir do tema, da BNCC ou de um livro.'}
          </p>
        </div>
        {!readOnly && (
          <Link className="pe-btn pe-btn--primary" to={href('/planos/novo')}>
            <IconPlus /> Novo plano
          </Link>
        )}
      </div>

      {feedback && (
        <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Banner>
      )}

      {/* Filtros numa faixa só, no estilo dos campos do editor do plano. */}
      <div className="pl-tools">
        <div className="pl-search">
          <IconSearch className="pl-search__icon" />
          <input
            className="pe-input pl-search__input"
            type="search"
            value={q}
            placeholder="Buscar por tema ou código BNCC"
            onChange={(e) => update((p) => {
              if (e.target.value) p.set('q', e.target.value)
              else p.delete('q')
            })}
            aria-label="Buscar planos"
          />
        </div>
        <div className="pl-filters">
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
            className="filter__trigger pl-fav"
            aria-pressed={params.get('favorite') === 'true'}
            onClick={() => update((p) =>
              p.get('favorite') === 'true' ? p.delete('favorite') : p.set('favorite', 'true')
            )}
          >
            <IconStar filled={params.get('favorite') === 'true'} /> Favoritos
          </button>
        </div>
      </div>

      <div className="pl-tabs-row">
        <Tabs
          tabs={tabs.map((t) => ({ id: t.id, label: t.label, count: t.id === tab ? data?.total : undefined }))}
          active={tab}
          onChange={(id) => update((p) => {
            if (id === 'todos') p.delete('tab')
            else p.set('tab', id)
          })}
          idPrefix="situacao"
          label="Filtrar por situação"
          panels={false}
          className="pe-tabs pl-tabs"
        />
        {tab === 'lixeira' && visible.length > 0 && (
          <button type="button" className="pe-btn pe-btn--ghost pl-danger" onClick={() => setConfirm({ kind: 'trash', count: total })}>
            <IconTrash /> Esvaziar lixeira
          </button>
        )}
      </div>

      {!loading && !error && total > 0 && (
        <p className="pl-summary">
          {total} plano{total === 1 ? '' : 's'} · {createdThisMonth} criado{createdThisMonth === 1 ? '' : 's'} neste mês · {byAI} gerado
          {byAI === 1 ? '' : 's'} com IA nesta página
        </p>
      )}

      {loading && (
        <p role="status" className="pe-loading pl-loading">
          <Spinner /> Carregando planos…
        </p>
      )}

      {!loading && error && (
        <Banner tone="error">
          {error.userMessage || 'Não foi possível carregar os planos.'}{' '}
          <button type="button" className="banner__inline" onClick={reload}>
            Tentar de novo
          </button>
        </Banner>
      )}

      {!loading && !error && visible.length === 0 && (
        <div className="pl-empty">
          <IconLessonPlan className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">
              {filtered ? 'Nenhum plano com esses filtros' : tab === 'lixeira' ? 'A lixeira está vazia' : 'Nenhum plano ainda'}
            </h2>
            <p className="pl-empty__desc">
              {filtered
                ? 'Tente outro termo ou limpe os filtros.'
                : tab === 'lixeira'
                  ? 'Planos movidos para a lixeira aparecem aqui.'
                  : 'Conte o tema da aula e o Tuco monta o plano com objetivos, etapas, atividades e habilidades da BNCC.'}
            </p>
          </div>
          {!filtered && tab !== 'lixeira' && !readOnly && (
            <Link className="pe-btn pe-btn--primary" to={href('/planos/novo')}>
              <IconPlus /> Criar o primeiro plano
            </Link>
          )}
        </div>
      )}

      {!loading && !error && visible.length > 0 && (
        <ul className="pl-grid">
          {visible.map((plan) => {
            const status = planStatus(plan)
            const refs = [
              ...(plan.content.competencies ?? []),
              ...(plan.content.skills ?? []),
              ...annualSkills(plan.content.annual),
            ]
            const codes = [...new Set(refs.map((r) => r.code).filter(Boolean))]
            const fact = plan.kind === 'anual' ? annualCardFact(plan.content.annual) : null
            const classLabel = classListLabel(plan.info.class_ids)
            const meta = [
              plan.info.subject,
              plan.info.grade,
              fact ? `${fact.label} · ${fact.value}` : plan.info.duration_minutes ? `${plan.info.duration_minutes} min` : null,
              classLabel,
            ].filter(Boolean)
            const trashed = plan.status === 'trashed'
            return (
              <li key={plan.id} className={`plan-card${busyId === plan.id ? ' plan-card--busy' : ''}`}>
                <div className="plan-card__top">
                  <h2 className="plan-card__h">
                    {trashed ? (
                      <span className="plan-card__title">{plan.info.title}</span>
                    ) : (
                      // O link cobre o cartão inteiro (::after), mas o leitor de tela lê só o título.
                      <Link className="plan-card__link" to={href(`/planos/${plan.id}`)}>
                        <span className="plan-card__title">{plan.info.title}</span>
                      </Link>
                    )}
                  </h2>
                  <Tag tone={status.tone}>{status.label}</Tag>
                </div>
                <p className="plan-card__meta">{meta.join(' · ')}</p>
                {(plan.kind === 'anual' || codes.length > 0) && (
                  <ul className="plan-card__codes" aria-label="Habilidades BNCC">
                    {plan.kind === 'anual' && (
                      <li className="plan-card__code plan-card__code--kind">{scopeChip(plan.content.annual)}</li>
                    )}
                    {codes.slice(0, 4).map((c) => (
                      <li key={c} className="plan-card__code">
                        {c}
                      </li>
                    ))}
                    {codes.length > 4 && <li className="plan-card__code">+{codes.length - 4}</li>}
                  </ul>
                )}
                <div className="plan-card__foot">
                  <p className="plan-card__date">
                    {plan.status === 'published' && plan.published_at
                      ? `Publicado em ${DATE_FMT.format(new Date(plan.published_at))}`
                      : `Atualizado ${relativeDate(plan.updated_at)}`}
                  </p>
                  <div className="plan-card__tools">
                    {plan.origin === 'ai' && (
                      <span className="plan-card__ai" title="Gerado com IA" aria-label="Gerado com IA">
                        <IconSparkles />
                      </span>
                    )}
                    {canStar(plan) ? (
                      <button
                        type="button"
                        className="pe-icon-btn plan-card__star"
                        aria-label={plan.favorite ? 'Remover dos favoritos' : 'Marcar como favorito'}
                        aria-pressed={plan.favorite}
                        onClick={() => toggleFavorite(plan)}
                      >
                        <IconStar filled={plan.favorite} />
                      </button>
                    ) : (
                      plan.favorite && (
                        <span className="plan-card__star plan-card__star--static" aria-label="Favorito">
                          <IconStar filled />
                        </span>
                      )
                    )}
                    <Menu items={menuFor(plan)} label={`Ações de ${plan.info.title}`} />
                  </div>
                </div>
              </li>
            )
          })}
        </ul>
      )}

      {!loading && !error && visible.length > 0 && (data.next_cursor || cursor || total > pageSize) && (
        <footer className="plans__foot pl-foot">
          <span className="pl-foot__count">
            Mostrando {visible.length} de {total} plano{total === 1 ? '' : 's'}
          </span>
          <div className="pl-foot__pager">
            <button type="button" className="pe-btn pe-btn--secondary" disabled={!cursor} onClick={() => update((p) => p.delete('cursor'))}>
              Primeira
            </button>
            <button
              type="button"
              className="pe-btn pe-btn--secondary"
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
