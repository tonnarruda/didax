import { Link, useSearchParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { literacyInterventions } from '../api/literacy.js'
import { IconTrendUp } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Banner, FilterSelect, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { mergeInterventions, tagTone } from '../lib/interventions.js'
import { INTERVENTION_STATUS_LABEL, studentsLabel } from '../lib/literacy.js'
import '../components/radar/Radar.css'
import './DiagnosisPage.css'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './InterventionsPage.css'

const TABS = [
  { id: 'active', label: 'Em andamento' },
  { id: 'done', label: 'Concluídas' },
  { id: 'todas', label: 'Todas' },
]
const TONE = { planejada: 'warn', em_andamento: 'info', concluida: 'ok', cancelada: 'neutral' }

/** Intervenções do Letramento (critério de escrita), dentro do módulo dele. */
export default function LiteracyInterventionsPage() {
  const { href, isCoordinator, isDirector } = useRole()
  const [params, setParams] = useSearchParams()
  const status = TABS.some((t) => t.id === params.get('situacao')) ? params.get('situacao') : 'active'
  const classId = params.get('turma') ?? ''
  const set = (k, v) => {
    const next = new URLSearchParams(params)
    if (v) next.set(k, v)
    else next.delete(k)
    setParams(next, { replace: true })
  }
  const classes = useAsync((signal) => listClasses(signal), { deps: [] })
  const { data, error, loading, reload } = useAsync((signal) => literacyInterventions('', signal), { deps: [] })
  const list = (st) => mergeInterventions([], data?.items ?? [], { status: st, classId })
  const items = list(status)
  const pager = usePagination(items, `${classId}|${status}`)
  return (
    <div className="pe pl iv">
      {(isCoordinator || isDirector) && <h1 className="pl-head__title">Intervenções do Letramento</h1>}
      <div className="dg-toolbar">
        <div className="dg-seg" role="group" aria-label="Situação">
          {TABS.map((t) => (
            <button key={t.id} type="button" aria-pressed={status === t.id} onClick={() => set('situacao', t.id === 'active' ? '' : t.id)}>
              {t.label}{data && <> <span>{list(t.id).length}</span></>}
            </button>
          ))}
        </div>
        <div className="radar-tools">
          {(classes.data?.items ?? []).length > 1 && (
            <FilterSelect label="Todas as turmas" value={classId} options={classes.data.items.map((c) => ({ value: c.id, label: c.name }))} onChange={(v) => set('turma', v)} />
          )}
          {!isDirector && <Link className="pe-btn pe-btn--primary" to={href('/letramento/evolucao')}>Registrar no Letramento</Link>}
        </div>
      </div>

      {loading && !data && <p role="status" className="pe-loading pl-loading"><Spinner /> Carregando intervenções…</p>}
      {error && (
        <Banner tone="error">
          {error.userMessage || 'Não foi possível carregar as intervenções.'}{' '}
          <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>
        </Banner>
      )}
      {data && items.length === 0 && (
        <div className="pl-empty">
          <IconTrendUp className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">{status === 'active' ? 'Nenhuma intervenção em andamento' : 'Nenhuma intervenção neste filtro'}</h2>
            <p className="pl-empty__desc">
              {status === 'active' ? 'Registre uma intervenção no perfil do aluno ou no resultado da correção.' : 'Troque a situação ou a turma.'}
            </p>
          </div>
        </div>
      )}
      {items.length > 0 && (
        <>
          <ul className="pl-grid" data-testid="interventions-list">
            {pager.items.map((it) => {
              const names = it.student_names ?? []
              return (
                <li className="plan-card" key={it.id}>
                  <div className="plan-card__top">
                    <h2 className="plan-card__h">
                      <Link className="plan-card__link" to={href(`/letramento/intervencoes/${it.id}`)}>
                        <span className="plan-card__title">{it.recommendation.skill}</span>
                      </Link>
                    </h2>
                    {status === 'todas' && <Tag tone={tagTone(TONE[it.status] ?? 'neutral')}>{INTERVENTION_STATUS_LABEL[it.status] ?? it.status}</Tag>}
                  </div>
                  <p className="plan-card__meta">{['Letramento', it.class_name, studentsLabel(names)].filter(Boolean).join(' · ')}</p>
                  <p className="iv-step iv-step--neutral">{it.recommendation.activity}</p>
                  <div className="plan-card__foot">
                    <p className="plan-card__date">{names.length} {names.length === 1 ? 'aluno' : 'alunos'}</p>
                    <p className="plan-card__date">Criada em {new Date(it.created_at).toLocaleDateString('pt-BR')}</p>
                  </div>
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
