import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { getPendingInterventions } from '../api/interventions.js'
import InfoTip from '../components/InfoTip.jsx'
import InterventionDialog from '../components/InterventionDialog.jsx'
import { Banner, FilterSelect, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { evidenceLabel, pct } from '../lib/diagnosis.js'
import { PENDING_TITLE, baseText, byClass, calmMessage, historyText, pendingHelp, studentsCount } from '../lib/pendingInterventions.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import '../components/PendingInterventions.css'

/**
 * Lista completa dos alunos com dificuldade sem intervenção (F-02), por
 * habilidade e turma. Professor e coordenação criam a intervenção daqui, com
 * a habilidade e os alunos já escolhidos, e continuam na lista; a direção só
 * consulta (can_create vem do servidor).
 */
export default function PendingInterventionsPage() {
  const { href } = useRole()
  const [params, setParams] = useSearchParams()
  const classId = params.get('turma') ?? ''
  // Vindos da Visão geral: a lista tem que bater com o número clicado.
  const period = params.get('periodo') ?? ''
  const subject = params.get('disciplina') ?? ''
  const [target, setTarget] = useState(null)
  const [created, setCreated] = useState(null)
  const classes = useAsync((signal) => listClasses(signal), { deps: [] })
  const { data, error, loading, reload } = useAsync((signal) => getPendingInterventions({ classId, period, subject }, signal), { deps: [classId, period, subject] })
  const items = classes.data?.items ?? []
  const klass = target ? items.find((c) => c.id === target.classId) : null

  // O link do início aponta para a habilidade (#EF06MA03): rola até ela
  // quando a lista chega.
  const ready = Boolean(data)
  useEffect(() => {
    const id = decodeURIComponent(window.location.hash.slice(1))
    if (ready && id) document.getElementById(id)?.scrollIntoView()
  }, [ready])

  const calm = data ? calmMessage(data) : ''
  const list = (skills, withAction) => skills.map((s) => (
    <Skill key={s.skill_code} skill={s} anchor={withAction}
      onCreate={withAction && data.can_create && items.length > 0 ? (g) => { setCreated(null); setTarget({ ...g, skill: s }) } : null} />
  ))

  return (
    <div className="pe pl">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to={href('/radar/intervencoes')}>Intervenções</Link> / <span className="pe-crumbs__here">Sem intervenção</span>
      </nav>
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">{PENDING_TITLE}</h1>
        </div>
      </div>

      {items.length > 1 && (
        <div className="pl-tools">
          <div className="pl-filters">
            <FilterSelect label="Todas as turmas" value={classId} options={items.map((c) => ({ value: c.id, label: c.name }))}
              onChange={(v) => setParams((old) => {
                const next = new URLSearchParams(old)
                if (v) next.set('turma', v)
                else next.delete('turma')
                return next
              }, { replace: true })} />
          </div>
        </div>
      )}

      {created && (
        <Banner tone="success" onClose={() => setCreated(null)}>
          Intervenção registrada em {created.skill} para {studentsCount(created.students)} de {created.className}.{' '}
          <Link className="banner__inline" to={href(`/radar/intervencoes/${created.id}`)}>Abrir a intervenção</Link>
        </Banner>
      )}
      {error && (
        <Banner tone="error">
          {error.userMessage || 'Não foi possível carregar a lista.'}{' '}
          {error.retryable !== false && <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>}
        </Banner>
      )}
      {loading && !data && <p role="status" className="pe-loading pl-loading"><Spinner /> Carregando alunos…</p>}

      {data && !error && (
        <div className="pendl__section" aria-busy={loading} data-testid="pending-list" data-state={data.state}>
          <p className="pendl__note" data-testid="pending-summary">
            {data.students > 0
              ? <><strong>{studentsCount(data.students)}</strong> sem intervenção, de {data.students_in_difficulty} com dificuldade</>
              : baseText(data)}
            <InfoTip label={PENDING_TITLE} text={`${pendingHelp(data.criteria)} ${baseText(data)}.`} />
          </p>
          {(period || subject) && (
            <p className="pendl__note">
              Mostrando {[data.period.name, subject].filter(Boolean).join(' · ')}.{' '}
              <button type="button" className="rd-link rd-link--btn" onClick={() => setParams(classId ? { turma: classId } : {}, { replace: true })}>Ver o ano todo</button>
            </p>
          )}
          {calm && <p className="card pendl__skill">{calm}</p>}
          {list(data.skills, true)}

          {data.awaiting_evaluation.length > 0 && (
            <details className="pendl__more" data-testid="pending-waiting">
              <summary>Já tiveram intervenção e aguardam nova avaliação ({new Set(data.awaiting_evaluation.flatMap((s) => s.students.map((st) => st.student_id))).size})</summary>
              <p className="pendl__note">O percentual é o de antes. Aplique uma avaliação com a habilidade para saber se a dificuldade continua.</p>
              {list(data.awaiting_evaluation, false)}
            </details>
          )}

          {data.hypotheses.length > 0 && (
            <details className="pendl__more" data-testid="pending-hypotheses">
              <summary>Hipóteses de dificuldade sem intervenção</summary>
              <p className="pendl__note">Pode ser dificuldade; falta confirmar. Não entram no total acima.</p>
              {list(data.hypotheses, false)}
            </details>
          )}
        </div>
      )}

      {target && klass && (
        <InterventionDialog skillCode={target.skill.skill_code} description={target.skill.description}
          candidates={target.students.map((st) => ({ ...st, status: 'difficulty' }))} klass={klass}
          period={period} subject={target.subject} subjects={klass.my_subjects ?? klass.subjects ?? []} teachers={klass.teachers ?? []}
          onClose={() => setTarget(null)}
          onCreated={(it) => {
            setCreated({ id: it.id, skill: target.skill.skill_code, students: it.students?.length ?? 0, className: klass.name })
            setTarget(null)
            reload()
          }} />
      )}
    </div>
  )
}

function Skill({ skill, anchor, onCreate }) {
  return (
    <article className="card pendl__skill" id={anchor ? skill.skill_code : undefined} data-skill={skill.skill_code}>
      <header className="pendl__skill-head">
        <h3>{skill.skill_code}</h3>
        {skill.description && <p title={skill.description}>{skill.description}</p>}
      </header>
      {byClass(skill).map((g) => (
        <div className="pendl__class" key={g.key} data-class={g.classId}>
          <div className="pendl__class-head">
            <h4>{[g.className, g.subject].filter(Boolean).join(' · ')} <span>{studentsCount(g.students.length)}</span></h4>
            {onCreate && (
              <button type="button" className="pe-btn pe-btn--secondary" onClick={() => onCreate(g)}
                aria-label={`Criar intervenção em ${skill.skill_code} para ${g.className}`}>
                Criar intervenção
              </button>
            )}
          </div>
          <ul className="pendl__students">
            {g.students.map((st) => (
              <li key={st.student_id}>
                <b>{st.student_name || 'Aluno sem nome'}</b>
                {historyText(st) && <span className="pendl__muted">{historyText(st)}</span>}
                <span className="pendl__pct" title={evidenceLabel(st)}>{pct(st.percent)}<span className="sr-only"> de acerto</span></span>
              </li>
            ))}
          </ul>
        </div>
      ))}
    </article>
  )
}
