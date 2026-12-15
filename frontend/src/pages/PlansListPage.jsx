import { useEffect, useMemo, useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'

import * as ai from '../api/ai.js'
import * as schoolApi from '../api/school.js'
import { useSession } from '../app/session.jsx'
import { useResource } from '../app/useResource.js'
import { PageHeader } from '../components/shell/PageHeader.jsx'
import { Badge, Banner, Button, ButtonLink, Confirm, Icon, LoadMore, Menu, PanelState } from '../components/ui'
import { describeError } from '../lib/errors.js'
import { originLabel, planKindLabel, relativeDate } from '../lib/format.js'
import { seesFullWallet } from '../lib/nav.js'
import { directory, planRights, subjectOptions } from '../lib/plans.js'
import './PlansPage.css'

const PAGE = 20
const noFilters = { classGroupId: '', subjectId: '', kind: '', origin: '' }

// Turmas ativas e arquivadas do ano ativo: dão nome às turmas e disciplinas dos planos.
const loadGroups = async (api, signal) => {
  const [a, b] = await Promise.all([
    schoolApi.listClassGroups(api, { status: 'ACTIVE' }, { signal }),
    schoolApi.listClassGroups(api, { status: 'ARCHIVED' }, { signal }),
  ])
  return { items: [...a.items, ...b.items] }
}

/**
 * Planos (SPEC-005 FR-87): do mais novo para o mais velho, 20 por página com
 * "carregar mais"; filtros turma, disciplina, tipo e origem; autor para
 * coordenação e direção; plano à mão (FR-74).
 */
export default function PlansListPage() {
  const s = useSession()
  const navigate = useNavigate()
  const location = useLocation()
  const all = seesFullWallet(s.role)
  const [filters, setFilters] = useState(noFilters)
  const [page, setPage] = useState({ items: [], next: '', loading: true, more: false, error: null })
  const [retry, setRetry] = useState(0)
  const [removing, setRemoving] = useState(null)
  const [busyId, setBusyId] = useState(null)
  const [notice, setNotice] = useState(location.state?.deleted ? { title: `Plano “${location.state.deleted}” apagado.` } : null)
  const groups = useResource(loadGroups)
  const dir = useMemo(() => directory(groups.data?.items), [groups.data])
  const subjects = useMemo(() => subjectOptions(groups.data?.items, filters.classGroupId), [groups.data, filters.classGroupId])
  const filtered = Object.values(filters).some(Boolean)

  useEffect(() => {
    if (location.state?.deleted) navigate(location.pathname, { replace: true, state: null })
  }, [location.state, location.pathname, navigate])

  useEffect(() => {
    const ctrl = new AbortController()
    setPage({ items: [], next: '', loading: true, more: false, error: null })
    ai.listPlans(s.api, { ...filters, limit: PAGE }, { signal: ctrl.signal })
      .then((r) => setPage({ items: r.items, next: r.nextCursor ?? '', loading: false, more: false, error: null }))
      .catch((err) => err.code !== 'ABORTED' && setPage({ items: [], next: '', loading: false, more: false, error: err }))
    return () => ctrl.abort()
  }, [s.api, filters, retry])

  const loadMore = async () => {
    setPage((p) => ({ ...p, more: true }))
    try {
      const r = await ai.listPlans(s.api, { ...filters, limit: PAGE, cursor: page.next })
      setPage((p) => ({ ...p, items: [...p.items, ...r.items], next: r.nextCursor ?? '', more: false }))
    } catch (err) {
      setPage((p) => ({ ...p, more: false }))
      const d = describeError(err)
      setNotice({ tone: d.tone, title: d.title, message: d.message })
    }
  }

  // Texto "Turma · Disciplina" a partir das turmas carregadas (a API manda só os ids).
  const where = (p) => {
    if (!groups.data) return ''
    const parts = [dir.group(p.classGroupId)?.name, dir.subjectName(p.subjectId)].filter(Boolean)
    return parts.length ? parts.join(' · ') : 'Turma de outro ano'
  }

  const set = (patch) => setFilters((f) => ({ ...f, ...patch }))

  const remove = async () => {
    const target = removing
    setBusyId(target.id)
    try {
      await ai.deletePlan(s.api, target.id)
      setRemoving(null)
      setPage((pg) => ({ ...pg, items: pg.items.filter((x) => x.id !== target.id) }))
      setNotice({ title: `Plano “${target.title}” apagado.` })
    } catch (err) {
      const d = describeError(err)
      setRemoving(null)
      setNotice({ tone: d.tone, title: d.title, message: d.message })
    } finally {
      setBusyId(null)
    }
  }

  const filter = (label, value, onChange, options, all) => (
    <select className="plans__filter field__control--select" aria-label={label} value={value} onChange={(e) => onChange(e.target.value)}>
      <option value="">{all}</option>
      {options.map(([k, v]) => (
        <option key={k} value={k}>
          {v}
        </option>
      ))}
    </select>
  )

  return (
    <div className="plans">
      {notice && (
        <Banner
          tone={notice.tone ?? 'success'}
          title={notice.title}
          action={
            <Button size="sm" variant="ghost" onClick={() => setNotice(null)}>
              Fechar
            </Button>
          }
        >
          {notice.message}
        </Banner>
      )}
      <PageHeader
        title="Planos de aula"
        subtitle={all ? 'Todos os planos da escola.' : 'Os seus planos.'}
        actions={
          <ButtonLink variant="primary" icon="sparkle" to="/planos/novo">
            Gerar com IA
          </ButtonLink>
        }
      />
      <div className="plans__filters" role="group" aria-label="Filtrar planos">
        {filter(
          'Turma',
          filters.classGroupId,
          (v) => set({ classGroupId: v, subjectId: '' }),
          (groups.data?.items ?? []).map((g) => [g.id, g.status === 'ARCHIVED' ? `${g.name} (arquivada)` : g.name]),
          'Todas as turmas',
        )}
        {filter(
          'Disciplina',
          filters.subjectId,
          (v) => set({ subjectId: v }),
          subjects.map((x) => [x.id, x.name]),
          'Todas as disciplinas',
        )}
        {filter('Tipo', filters.kind, (v) => set({ kind: v }), Object.entries(planKindLabel), 'Todos os tipos')}
        {filter(
          'Origem',
          filters.origin,
          (v) => set({ origin: v }),
          Object.entries(originLabel).filter(([k]) => k !== 'MANUAL'),
          'Todas as origens',
        )}
        {filtered && (
          <Button variant="ghost" onClick={() => setFilters(noFilters)}>
            Limpar filtros
          </Button>
        )}
      </div>
      {page.loading ? (
        <PanelState kind="loading" title="Carregando os planos" />
      ) : page.error ? (
        <PanelState kind="error" title="Não deu para carregar os planos." action={<Button onClick={() => setRetry((n) => n + 1)}>Tentar de novo</Button>}>
          {describeError(page.error).title}
        </PanelState>
      ) : page.items.length === 0 ? (
        filtered ? (
          <PanelState kind="empty" title="Nenhum plano com esses filtros" action={<Button onClick={() => setFilters(noFilters)}>Limpar filtros</Button>} />
        ) : (
          <PanelState
            kind="empty"
            title={all ? 'A escola ainda não tem planos' : 'Nenhum plano ainda'}
            action={
              <ButtonLink variant="primary" icon="sparkle" to="/planos/novo">
                Gerar o primeiro com IA
              </ButtonLink>
            }
          >
            A IA monta o plano a partir da turma, da disciplina e do tema; você revisa e edita.
          </PanelState>
        )
      ) : (
        <>
          <ul className="plans__grid" aria-label="Planos de aula">
            {page.items.map((p) => {
              const rights = planRights(p, { id: s.user?.id, role: s.role })
              const meta = [where(p), p.kind === 'ANNUAL' ? null : `${p.durationMinutes} min`].filter(Boolean).join(' · ')
              const codes = p.bnccSkillCodes ?? []
              return (
                <li key={p.id} className={busyId === p.id ? 'plan-card plan-card--busy' : 'plan-card'}>
                  <div className="plan-card__top">
                    <h2 className="plan-card__h">
                      {/* O link cobre o cartão inteiro (::after); o leitor de tela lê só o título. */}
                      <Link className="plan-card__link" to={`/planos/${p.id}`} state={{ authorName: p.authorName }}>
                        <span className="plan-card__title">{p.title}</span>
                      </Link>
                    </h2>
                    {p.kind === 'ANNUAL' && <Badge tone="info">Anual</Badge>}
                    {p.origin === 'ADAPTATION' && <Badge tone="warning">Adaptação</Badge>}
                  </div>
                  <p className="plan-card__meta">{meta}</p>
                  {codes.length > 0 && (
                    <ul className="plan-card__codes" aria-label="Habilidades BNCC">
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
                      Atualizado {relativeDate(p.updatedAt)}
                      {all && p.authorName ? ` · ${p.authorName}` : ''}
                    </p>
                    <div className="plan-card__tools">
                      {p.origin === 'AI' && (
                        <span className="plan-card__ai" role="img" aria-label="Gerado com IA" title="Gerado com IA">
                          <Icon name="sparkle" size={18} />
                        </span>
                      )}
                      <Menu
                        label={`Ações de ${p.title}`}
                        items={[
                          { label: rights.edit ? 'Abrir e editar' : 'Abrir', onSelect: () => navigate(`/planos/${p.id}`, { state: { authorName: p.authorName } }) },
                          ...(rights.remove ? [{ label: 'Apagar', danger: true, onSelect: () => setRemoving(p) }] : []),
                        ]}
                      />
                    </div>
                  </div>
                </li>
              )
            })}
          </ul>
          <LoadMore hasMore={Boolean(page.next)} loading={page.more} onLoad={loadMore} />
        </>
      )}
      <Confirm
        open={Boolean(removing)}
        title={removing ? `Apagar “${removing.title}”?` : ''}
        confirmLabel="Apagar plano"
        danger
        busy={Boolean(busyId)}
        onCancel={() => setRemoving(null)}
        onConfirm={remove}
      >
        {removing && removing.authorUserId !== s.user?.id
          ? 'O plano é de outra pessoa da equipe. Ele some da lista dela e não volta.'
          : 'O plano some da lista e não volta.'}
        {removing && removing.origin !== 'MANUAL' && ' Os créditos gastos nele não voltam.'}
      </Confirm>
    </div>
  )
}
