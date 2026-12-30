import { Link, useSearchParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { listInterventions } from '../api/interventions.js'
import { literacyInterventions } from '../api/literacy.js'
import { IconTrendUp } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { Banner, FilterSelect, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useModules } from '../hooks/useModules.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { interventionDates, interventionStatus, mergeInterventions, nextStep, resultCount, resultLine, tagTone } from '../lib/interventions.js'
import { INTERVENTION_STATUS_LABEL, studentsLabel } from '../lib/literacy.js'
import { letramentoOn, Module } from '../lib/modules.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './InterventionsPage.css'

/**
 * Intervenções pedagógicas (F2-08, PRD §7.4): o que a escola está fazendo
 * com os alunos em dificuldade. O professor vê as das turmas dele; a
 * coordenação acompanha as do recorte; a direção, a escola. Junta as duas
 * origens: as do Diagnóstico (habilidade BNCC, registradas pelo diagnóstico da
 * turma) e as do Letramento (critério de escrita, registradas no
 * perfil do aluno ou na correção). Cada cartão diz a origem e em
 * que ponto a intervenção está.
 */

const TABS = [
  { id: 'active', label: 'Em andamento' },
  { id: 'done', label: 'Concluídas' },
  { id: 'canceled', label: 'Canceladas' },
  { id: 'todas', label: 'Todas' },
]

const STEP_TEXT = {
  activity: { text: 'Falta uma atividade', tone: 'warning' },
  publish: { text: 'Falta publicar a atividade', tone: 'warning' },
  waiting: { text: 'Aguardando a correção da atividade', tone: 'neutral' },
  result: { text: 'Já tem resultado para avaliar', tone: 'primary' },
}

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

export default function InterventionsPage() {
  const { href, isCoordinator, isDirector } = useRole()
  const [params, setParams] = useSearchParams()
  const status = TABS.some((t) => t.id === params.get('situacao')) ? params.get('situacao') : 'active'
  const classId = params.get('turma') ?? ''
  const origin = params.get('origem') ?? ''
  const { hasModule } = useModules()
  const withDiag = hasModule(Module.intervencoes)
  const { user } = useAuth()
  // Letramento: módulo contratado e flag da escola ligada (SPEC-023 D-07),
  // como o menu. Só o módulo deixava o atalho e o filtro com a flag desligada.
  const withLit = letramentoOn(user)
  const set = (k, v) => {
    const next = new URLSearchParams(params)
    if (v) next.set(k, v)
    else next.delete(k)
    setParams(next, { replace: true })
  }
  const classes = useAsync((signal) => listClasses(signal), { deps: [] })
  const { data, error, loading, reload } = useAsync(
    async (signal) => {
      const [diag, lit] = await Promise.all([
        withDiag ? listInterventions({}, signal) : { items: [] },
        // A do Letramento é complementar: se falhar, a lista do Diagnóstico continua.
        withLit ? literacyInterventions('', signal).catch((err) => (err?.name === 'AbortError' ? Promise.reject(err) : { items: [] })) : { items: [] },
      ])
      return { diag: diag.items ?? [], lit: lit.items ?? [] }
    },
    { deps: [withDiag, withLit] },
  )
  const items = data ? mergeInterventions(data.diag, data.lit, { status, origin, classId }) : []
  const pager = usePagination(items, `${classId}|${status}|${origin}`)
  const lead = isCoordinator || isDirector
    ? 'O que os professores estão fazendo com os alunos em dificuldade, e em que ponto está cada intervenção.'
    : 'O que você está fazendo com os alunos em dificuldade, e o próximo passo de cada intervenção.'

  return (
    <div className="pe pl iv">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Intervenções</h1>
          <p className="pl-head__sub">{lead}</p>
        </div>
        {(withDiag || (withLit && !isDirector)) && (
          <div className="iv-head-actions">
            {withDiag && <Link className="pe-btn pe-btn--ghost" to={href('/intervencoes/sem-intervencao')}>Alunos sem intervenção</Link>}
            {withLit && !isDirector && (
              <Link className={`pe-btn ${withDiag ? 'pe-btn--ghost' : 'pe-btn--primary'}`} to={href('/letramento/evolucao')}>Registrar no Letramento</Link>
            )}
            {withDiag && !isDirector && <Link className="pe-btn pe-btn--primary" to={href('/diagnostico?visao=turma')}>Registrar pelo diagnóstico</Link>}
          </div>
        )}
      </div>

      <div className="pl-tools">
        <div className="pl-filters">
          {(classes.data?.items ?? []).length > 0 && (
            <FilterSelect label="Turma" value={classId}
              options={classes.data.items.map((c) => ({ value: c.id, label: c.name }))}
              onChange={(v) => set('turma', v)} />
          )}
          {withDiag && withLit && (
            <FilterSelect label="Origem" value={origin}
              options={[{ value: 'diagnostico', label: 'Diagnóstico' }, { value: 'letramento', label: 'Letramento' }]}
              onChange={(v) => set('origem', v)} />
          )}
        </div>
      </div>

      <div className="pl-tabs-row">
        <Tabs
          tabs={TABS.map((t) => ({ id: t.id, label: t.label, count: t.id === status && !loading ? items.length : undefined }))}
          active={status}
          onChange={(id) => set('situacao', id === 'active' ? '' : id)}
          idPrefix="intervencoes"
          label="Filtrar por situação"
          panels={false}
          className="pe-tabs pl-tabs"
        />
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
              {status === 'active'
                ? withLit && !withDiag
                  ? 'Registre uma intervenção no perfil do aluno ou no resultado da correção.'
                  : withLit
                    ? 'Registre pelo Diagnóstico da turma ou, no Letramento, no perfil do aluno ou na correção.'
                    : 'Quando uma habilidade estiver em dificuldade, registre o que vai ser feito com os alunos pelo Diagnóstico da turma.'
                : 'Troque a situação ou a turma.'}
            </p>
          </div>
          {status === 'active' && !isDirector && withDiag && (
            <Link className="pe-btn pe-btn--primary" to={href('/diagnostico?visao=turma')}>Abrir o diagnóstico</Link>
          )}
        </div>
      )}

      {items.length > 0 && (
        <>
          <ul className="pl-grid" data-testid="interventions-list">
            {pager.items.map((it) => {
              if (it.origin === 'letramento') return <LiteracyCard key={it.id} it={it} href={href} />
              const st = interventionStatus(it.status)
              const step = STEP_TEXT[nextStep(it)]
              const students = it.students?.length ?? 0
              const acts = it.activities?.length ?? 0
              const results = resultCount(it)
              return (
                <li className="plan-card" key={it.id}>
                  <div className="plan-card__top">
                    <h2 className="plan-card__h">
                      <Link className="plan-card__link" to={href(`/intervencoes/${it.id}`)}>
                        <span className="plan-card__title">{it.title}</span>
                      </Link>
                    </h2>
                    <Tag tone={tagTone(st.tone)}>{st.label}</Tag>
                  </div>
                  <p className="plan-card__meta">
                    {['Diagnóstico', it.class_name, it.subject, (it.skill_codes ?? []).join(', '), it.responsible_name ? `Resp.: ${it.responsible_name}` : ''].filter(Boolean).join(' · ')}
                  </p>
                  {step && <p className={`iv-step iv-step--${step.tone}`}>{step.text}</p>}
                  {resultLine(it) && <p className="iv-result" data-testid="itv-result">{resultLine(it)}</p>}
                  <div className="plan-card__foot">
                    <p className="plan-card__date">
                      {[plural(students, 'aluno', 'alunos'), plural(acts, 'atividade', 'atividades'), results > 0 ? `${results} com resultado` : ''].filter(Boolean).join(' · ')}
                    </p>
                    <p className="plan-card__date">{interventionDates(it)}</p>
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

const LIT_TONE = { planejada: 'warn', em_andamento: 'info', concluida: 'ok', cancelada: 'neutral' }

/** Intervenção do Letramento: abre a página dela, com o que fazer. */
function LiteracyCard({ it, href }) {
  const names = it.student_names ?? []
  const to = href(`/intervencoes/letramento/${it.id}`)
  return (
    <li className="plan-card">
      <div className="plan-card__top">
        <h2 className="plan-card__h">
          <Link className="plan-card__link" to={to}>
            <span className="plan-card__title">{it.recommendation.skill}</span>
          </Link>
        </h2>
        <Tag tone={tagTone(LIT_TONE[it.status] ?? 'neutral')}>{INTERVENTION_STATUS_LABEL[it.status] ?? it.status}</Tag>
      </div>
      <p className="plan-card__meta">{['Letramento', it.class_name, studentsLabel(names)].filter(Boolean).join(' · ')}</p>
      <p className="iv-step iv-step--neutral">{it.recommendation.activity}</p>
      <div className="plan-card__foot">
        <p className="plan-card__date">{plural(names.length, 'aluno', 'alunos')}</p>
        <p className="plan-card__date">Criada em {new Date(it.created_at).toLocaleDateString('pt-BR')}</p>
      </div>
    </li>
  )
}
