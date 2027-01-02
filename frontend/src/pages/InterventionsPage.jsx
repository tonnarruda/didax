import { Link, useSearchParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { listInterventions } from '../api/interventions.js'
import { literacyInterventions } from '../api/literacy.js'
import { getOverview } from '../api/radar.js'
import { IconPlus, IconSearch, IconTrendUp } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { DiagCard } from '../components/radar/DiagnosisParts.jsx'
import { DoneSummary, MaterialsPanel } from '../components/radar/InterventionAside.jsx'
import { InterventionCard, LiteracyInterventionCard } from '../components/radar/InterventionCard.jsx'
import RadarFilters from '../components/radar/RadarFilters.jsx'
import { Banner, FilterSelect, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { boardView, countStudents, interventionRows, ORDERS, pendingAction, recoveryRate } from '../lib/interventionBoard.js'
import { downloadCSV } from '../lib/csv.js'
import { subjectTabs } from '../lib/diagnosis.js'
import { mergeInterventions } from '../lib/interventions.js'
import { letramentoOn } from '../lib/modules.js'
import { periodWord } from '../lib/radarOverview.js'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './RadarOverviewPage.css'
import './DiagnosisPage.css'
import './InterventionsPage.css'

const TABS = [
  { id: 'active', label: 'Em andamento', title: 'Intervenções em andamento', one: 'intervenção ativa', many: 'intervenções ativas' },
  { id: 'done', label: 'Concluídas', title: 'Intervenções concluídas', one: 'intervenção concluída', many: 'intervenções concluídas' },
  { id: 'todas', label: 'Todas', title: 'Todas as intervenções', one: 'intervenção', many: 'intervenções' },
]

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

/**
 * Intervenções do Radar: três números, a lista com a etapa e a ação de cada
 * uma, o que já terminou e materiais. Os três papéis veem os mesmos blocos; só
 * a ação muda. As do Letramento entram na mesma lista, com a turma e a origem.
 */
export default function InterventionsPage() {
  const { href, isDirector } = useRole()
  const { user } = useAuth()
  const role = user?.role ?? 'professor'
  const withLit = letramentoOn(user)
  const [params, setParams] = useSearchParams()
  const tab = TABS.find((t) => t.id === params.get('situacao')) ?? TABS[0]
  const classId = params.get('turma') ?? ''
  const subject = params.get('disciplina') ?? ''
  const q = params.get('q') ?? ''
  const order = ORDERS.some((o) => o.value === params.get('ordem')) ? params.get('ordem') : 'recentes'
  const set = (k, v) => {
    const next = new URLSearchParams(params)
    if (v) next.set(k, v)
    else next.delete(k)
    setParams(next, { replace: true })
  }
  const classes = useAsync((signal) => listClasses(signal), { deps: [] })
  const { data, error, loading, reload } = useAsync(async (signal) => {
    const [diag, lit] = await Promise.all([
      listInterventions({}, signal),
      // A do Letramento é complementar: se falhar, a lista do Radar continua.
      withLit ? literacyInterventions('', signal).catch((err) => (err?.name === 'AbortError' ? Promise.reject(err) : { items: [] })) : { items: [] },
    ])
    return { diag: diag.items ?? [], lit: lit.items ?? [] }
  }, { deps: [withLit] })
  const overview = useAsync((signal) => getOverview({ classId, subject }, signal), { deps: [classId, subject] })

  const of = (status) => (data ? mergeInterventions(data.diag, data.lit, { status, classId, subject }) : [])
  const all = of('todas')
  const active = of('active')
  const listed = of(tab.id)
  const items = boardView(listed, { q, order })
  const pager = usePagination(items, `${classId}|${subject}|${tab.id}|${q}|${order}`)
  const rooms = classes.data?.items ?? []

  return (
    <div className="pe pl ib-body">
      <RadarFilters
        classes={{ value: classId, options: rooms.map((c) => ({ value: c.id, label: c.name })), onChange: (v) => set('turma', v) }}
        subject={{ value: subject, options: subjectTabs(rooms), onChange: (v) => set('disciplina', v) }}
        exporting={{ disabled: items.length === 0, title: 'Baixar esta lista em planilha (CSV)', onExport: () => downloadCSV('intervencoes', interventionRows(items)) }} />

      <div className="dg-toolbar">
        <div className="dg-seg ib-seg" role="group" aria-label="Situação">
          {TABS.map((t) => (
            <button key={t.id} type="button" aria-pressed={tab.id === t.id} onClick={() => set('situacao', t.id === 'active' ? '' : t.id)}>
              {t.label}{data && <> <span>({of(t.id).length})</span></>}
            </button>
          ))}
        </div>
        <div className="radar-tools ib-tools">
          <div className="pl-search">
            <IconSearch className="pl-search__icon" />
            <input className="pe-input pl-search__input" type="search" placeholder="Buscar intervenção..." aria-label="Buscar intervenção" value={q} onChange={(e) => set('q', e.target.value)} />
          </div>
          <div className="ov-period"><FilterSelect label="Ordenar" value={order} options={ORDERS.map((o) => ({ ...o, label: `Ordenar por: ${o.label}` }))} onChange={(v) => set('ordem', v === 'recentes' ? '' : v)} /></div>
          {isDirector
            ? <Link className="pe-btn pe-btn--secondary" to={href('/radar/intervencoes/sem-intervencao')}>Ver alunos sem intervenção</Link>
            : <Link className="pe-btn pe-btn--primary" to={href('/radar/intervencoes/sem-intervencao')}><IconPlus /> Criar intervenção</Link>}
        </div>
      </div>

      {loading && !data && <p role="status" className="pe-loading pl-loading"><Spinner /> Carregando intervenções…</p>}
      {error && (
        <Banner tone="error">
          {error.userMessage || 'Não foi possível carregar as intervenções.'}{' '}
          <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>
        </Banner>
      )}

      {data && (
        <>
          <Cards active={active} overview={overview} />
          <div className="dg-grid">
            <section className="pe-card ov-panel" aria-label={tab.title}>
              <div>
                <h2 className="rd-title">{tab.title}</h2>
                <p className="rd-muted" role="status">{q.trim() ? `${items.length} de ${plural(listed.length, tab.one, tab.many)}` : plural(listed.length, tab.one, tab.many)}</p>
              </div>
              {items.length === 0
                ? <Empty tab={tab} q={q.trim()} total={listed.length} director={isDirector} href={href} onClear={() => set('q', '')} />
                : (
                  <>
                    <ul className="ib-list" data-testid="interventions-list">
                      {pager.items.map((it) => (it.origin === 'letramento'
                        ? <LiteracyInterventionCard key={it.id} it={it} href={href} />
                        : <InterventionCard key={it.id} it={it} role={role} href={href} />))}
                    </ul>
                    <Pagination pager={pager} noun={['intervenção', 'intervenções']} label="Paginação das intervenções" />
                  </>
                )}
            </section>
            <aside className="dg-side" aria-label="Resultados e materiais">
              <DoneSummary items={all} href={href} onAll={() => set('situacao', 'done')} />
              <MaterialsPanel items={all} user={user} href={href} />
            </aside>
          </div>
        </>
      )}
    </div>
  )
}

function Cards({ active, overview }) {
  const next = pendingAction(active)
  const students = countStudents(active)
  const rate = recoveryRate(overview.data?.effect)
  const word = overview.data ? periodWord(overview.data.period) : 'período'
  return (
    <div className="ov-kpis ov-kpis--school">
      <DiagCard title="Intervenções ativas" testid="itv-active" chip={active.length > 0 ? 'Ações em progresso' : ''} tone="info"
        value={plural(active.length, 'ativa', 'ativas')} sub={`${plural(students, 'aluno', 'alunos')} em acompanhamento`} />
      <DiagCard title="Próxima ação pendente" testid="itv-next" chip={next?.chip} tone="info"
        value={next?.value ?? 'Nada pendente'} sub={next?.sub ?? (active.length > 0 ? 'Aguardando os alunos entregarem' : 'Nenhuma intervenção em andamento')} />
      <DiagCard title={`Taxa de recuperação (${word[0].toUpperCase()}${word.slice(1)})`} testid="itv-rate"
        tip="Resultados das intervenções concluídas no período atual que melhoraram na comparação entre antes e depois. Mostra o que mudou depois, não prova o motivo."
        value={rate ? `${rate.pct}% recuperados` : '—'}
        sub={rate ? `${rate.text} depois da intervenção` : overview.error ? 'Não foi possível carregar este número' : overview.loading ? 'Carregando…' : `Nenhuma concluída com resultado neste ${word}`} />
    </div>
  )
}

function Empty({ tab, q, total, director, href, onClear }) {
  const searching = q && total > 0
  return (
    <div className="pl-empty">
      <IconTrendUp className="pl-empty__icon" />
      <div className="pl-empty__text">
        <h3 className="pl-empty__title">{searching ? `Nada encontrado com “${q}”` : tab.id === 'active' ? 'Nenhuma intervenção em andamento' : 'Nenhuma intervenção aqui ainda'}</h3>
        <p className="pl-empty__desc">{searching ? 'Busque por aluno, turma, habilidade ou assunto.' : tab.id === 'active' ? 'Comece pela lista de alunos com dificuldade.' : 'Troque a situação ou a turma.'}</p>
      </div>
      {searching
        ? <button type="button" className="pe-btn pe-btn--secondary" onClick={onClear}>Limpar busca</button>
        : tab.id === 'active' && <Link className="pe-btn pe-btn--secondary" to={href('/radar/intervencoes/sem-intervencao')}>{director ? 'Ver alunos sem intervenção' : 'Ver quem precisa'}</Link>}
    </div>
  )
}
