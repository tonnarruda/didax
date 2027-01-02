import { Link } from 'react-router-dom'

import { activitiesText, boardAction, boardTitle, hint, peopleText, stages, stepChip } from '../../lib/interventionBoard.js'
import { INTERVENTION_STATUS_LABEL } from '../../lib/literacy.js'
import { IconAlert, IconClock, IconPlus, IconTarget } from '../icons/Icons.jsx'

const day = (iso) => new Date(iso).toLocaleDateString('pt-BR')
const dates = (it) => (it.closed_at && it.status !== 'active'
  ? `${it.status === 'done' ? 'Concluída' : 'Cancelada'} em ${day(it.closed_at)}` : `Aberta em ${day(it.created_at)}`)

/** Uma intervenção: de quem é, em que etapa está e o que fazer agora. */
export function InterventionCard({ it, role, href }) {
  const title = boardTitle(it)
  const chip = stepChip(it)
  const steps = stages(it)
  const next = hint(it)
  const action = boardAction(it, role)
  const sent = (it.activities ?? []).filter((a) => !a.missing).length
  const page = href(`/radar/intervencoes/${it.id}`)
  const see = it.status === 'done' ? 'Ver relatório' : it.status === 'active' ? (sent > 0 ? `Ver atividades (${sent})` : 'Ver plano') : 'Ver intervenção'
  return (
    <li className="ib-card" data-testid="itv-card">
      <div className="ib-card__body">
        <div className="ib-card__top">
          <span className="ov-tag ib-tag">{[it.class_name, it.subject].filter(Boolean).join(' • ')}</span>
          {it.skill_codes.map((c) => <span key={c} className="ib-code">{c}</span>)}
          <span className={`ov-chip dg-chip--${chip.tone} ib-card__chip`}>{chip.tone === 'warn' && <IconAlert />}{chip.text}</span>
        </div>
        <h3><Link to={page}>{title}</Link></h3>
        {it.skills?.[0]?.description && <p className="ib-card__desc" title={it.skills[0].description}>{it.skills[0].description}</p>}
        <p className="ib-card__meta">{[peopleText(it.students), dates(it), activitiesText(it)].join(' • ')}</p>
      </div>
      <div className="ib-card__foot">
        <div className="ib-card__state">
          {steps.length > 0 && (
            <ol className="ib-steps" aria-label="Etapas">
              {steps.map((s) => (
                <li key={s.label} className={`is-${s.state}`} aria-current={s.state === 'now' ? 'step' : undefined}>
                  <span aria-hidden="true">{s.state === 'done' ? '✓' : s.state === 'now' ? <IconClock /> : '○'}</span>{s.label}
                </li>
              ))}
            </ol>
          )}
          {next && <p className={`ib-hint ib-hint--${next.tone}`} data-testid="itv-hint">{next.tone === 'warn' ? <IconAlert /> : next.tone === 'tip' ? <IconTarget /> : null}{next.text}</p>}
        </div>
        <div className="ib-card__actions">
          <Link className="pe-btn pe-btn--secondary" to={page} aria-label={`${see}: ${title}`}>{see}</Link>
          {action && (
            <Link className="pe-btn pe-btn--primary" to={href(action.to)} aria-label={`${action.label}: ${title}`}>
              {action.icon === 'plus' && <IconPlus />}{action.label}{action.dot && <span className="ib-dot" aria-hidden="true" />}
            </Link>
          )}
        </div>
      </div>
    </li>
  )
}

/** A do Letramento: mesmo cartão, com a atividade recomendada no lugar das etapas. */
export function LiteracyInterventionCard({ it, href }) {
  const students = (it.student_names ?? []).map((name) => ({ name }))
  const to = href(`/letramento/intervencoes/${it.id}`)
  const tone = { planejada: 'warn', em_andamento: 'info', concluida: 'good' }[it.status] ?? 'plain'
  return (
    <li className="ib-card" data-testid="itv-card">
      <div className="ib-card__body">
        <div className="ib-card__top">
          <span className="ov-tag ib-tag">{[it.class_name, 'Letramento'].filter(Boolean).join(' • ')}</span>
          <span className={`ov-chip dg-chip--${tone} ib-card__chip`}>{INTERVENTION_STATUS_LABEL[it.status] ?? it.status}</span>
        </div>
        <h3><Link to={to}>{it.recommendation.skill}</Link></h3>
        <p className="ib-card__meta">{peopleText(students)} • Aberta em {day(it.created_at)}</p>
      </div>
      <div className="ib-card__foot">
        <div className="ib-card__state"><p className="ib-hint">{it.recommendation.activity}</p></div>
        <div className="ib-card__actions"><Link className="pe-btn pe-btn--secondary" to={to} aria-label={`Ver intervenção: ${it.recommendation.skill}`}>Ver intervenção</Link></div>
      </div>
    </li>
  )
}
