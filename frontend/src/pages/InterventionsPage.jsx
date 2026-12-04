import { Link, useSearchParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { listInterventions } from '../api/interventions.js'
import { IconTrendUp } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { STATUS_FILTERS, interventionDates, interventionMeta, interventionStatus, resultLine } from '../lib/interventions.js'
import './ModulePages.css'
import './InterventionsPage.css'

/**
 * Intervenções pedagógicas (F2-08, PRD §7.4): o que a escola está fazendo
 * com os alunos em dificuldade. O professor vê as das turmas dele; a
 * coordenação acompanha as do recorte; a direção, a escola. Registrar é no
 * Diagnóstico (aba Alunos em atenção), a partir da habilidade.
 */
export default function InterventionsPage() {
  const { href, isCoordinator, isDirector } = useRole()
  const [params, setParams] = useSearchParams()
  const status = params.get('situacao') ?? 'active'
  const classId = params.get('turma') ?? ''
  const set = (k, v) => {
    const next = new URLSearchParams(params)
    if (v) next.set(k, v)
    else next.delete(k)
    setParams(next, { replace: true })
  }
  const classes = useAsync((signal) => listClasses(signal), { deps: [] })
  const { data, error, loading, reload } = useAsync(
    (signal) => listInterventions({ classId, status: status === 'todas' ? '' : status }, signal),
    { deps: [classId, status] },
  )
  const items = data?.items ?? []
  const pager = usePagination(items, `${classId}|${status}`)
  const lead = isCoordinator || isDirector
    ? 'Acompanhe o que os professores estão fazendo com os alunos em dificuldade e o andamento das atividades.'
    : 'O que você está fazendo com os alunos em dificuldade, com as atividades e o andamento.'

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Intervenções</h1>
          <p className="page-head__subtitle">{lead}</p>
        </div>
        {!isDirector && (
          <Link className="btn btn--ghost" to={href('/diagnostico?visao=atencao')}>Registrar pelo diagnóstico</Link>
        )}
      </header>
      <div className="module-toolbar">
        <label className="reports-filter itv-filter">
          <span>Situação</span>
          <select className="module-select" value={status} onChange={(e) => set('situacao', e.target.value)}>
            {STATUS_FILTERS.map((s) => <option key={s.value || 'todas'} value={s.value || 'todas'}>{s.label}</option>)}
          </select>
        </label>
        <label className="reports-filter itv-filter">
          <span>Turma</span>
          <select className="module-select" value={classId} onChange={(e) => set('turma', e.target.value)} disabled={classes.loading}>
            <option value="">Todas</option>
            {(classes.data?.items ?? []).map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
          </select>
        </label>
      </div>
      {loading && !data && <section className="card module-card"><PanelLoading rows={4} /></section>}
      {error && <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>}
      {data && items.length === 0 && (
        <section className="card module-card">
          <PanelEmpty message={status === 'active'
            ? 'Nenhuma intervenção em andamento. Registre uma no Diagnóstico, na aba Alunos em atenção.'
            : 'Nenhuma intervenção neste filtro.'} />
        </section>
      )}
      {items.length > 0 && (
        <>
          <ul className="module-list" data-testid="interventions-list">
            {pager.items.map((it) => {
              const st = interventionStatus(it.status)
              return (
                <li className="module-list__item" key={it.id}>
                  <IconTrendUp />
                  <div className="module-list__body">
                    <Link className="module-list__title" to={href(`/intervencoes/${it.id}`)}>{it.title}</Link>
                    <p className="module-list__meta">{interventionMeta(it)}</p>
                    <p className="module-list__meta">{interventionDates(it)}</p>
                    {resultLine(it) && <p className="module-list__meta itv-result" data-testid="itv-result">{resultLine(it)}</p>}
                  </div>
                  <span className={`itv-status itv-status--${st.tone}`}>{st.label}</span>
                </li>
              )
            })}
          </ul>
          <Pagination pager={pager} noun={['intervenção', 'intervenções']} label="Paginação das intervenções" />
        </>
      )}
    </div>
  )
}
