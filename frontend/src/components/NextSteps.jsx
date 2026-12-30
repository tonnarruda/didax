import { useId, useRef, useState } from 'react'
import { Link } from 'react-router-dom'

import { getNextSteps, resumeNextStep, snoozeNextStep } from '../api/nextSteps.js'
import { useAsync } from '../hooks/useAsync.js'
import { useModules } from '../hooks/useModules.js'
import { useRole } from '../hooks/useRole.jsx'
import { Module } from '../lib/modules.js'
import { canSnooze, othersLabel, rowName, splitItems, stepAction, stepReasons, stepText, untilText } from '../lib/nextSteps.js'
import { IconChevronDown } from './icons/Icons.jsx'
import InterventionDialog from './InterventionDialog.jsx'
import { PanelEmpty, PanelError, PanelLoading } from './PanelState.jsx'
import { Banner } from './ui.jsx'
import '../pages/PlanEditorPage.css'
import './NextSteps.css'

// O aviso traz "Desfazer": três segundos não dão tempo de ler e decidir.
const NOTICE_MS = 10000

/**
 * O próximo passo de cada turma (F-03), logo abaixo da saudação do professor:
 * um passo por turma e disciplina, com o motivo e a ação já preenchida. O
 * servidor escolhe o passo e a ordem; turmas em dia e adiadas ficam recolhidas.
 */
export default function NextSteps() {
  const { hasModule } = useModules()
  const { href } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => getNextSteps(signal))
  const [target, setTarget] = useState(null)
  const [notice, setNotice] = useState(null)
  const [busy, setBusy] = useState(false)
  const titleRef = useRef(null)

  const ctx = { period: data?.period, criteria: data?.criteria, hasDiagnosis: hasModule(Module.diagnostico) }
  const { pending, snoozed, clear } = splitItems(data?.items)

  // A linha muda de lugar ou some: o foco vai para o título, e não se perde.
  const change = async (call, done) => {
    setBusy(true)
    setNotice(null)
    try {
      setNotice(done(await call()))
      await reload()
      titleRef.current?.focus({ preventScroll: true })
    } catch (err) {
      setNotice({ tone: 'error', text: err.userMessage || 'Não foi possível salvar. Tente de novo.' })
    } finally {
      setBusy(false)
    }
  }
  const keyOf = (item, step) => ({ classId: item.class_id, subject: item.subject, step: step.kind })
  const onResume = (item, step) => change(() => resumeNextStep(keyOf(item, step)), () => ({ tone: 'success', text: `Passo de ${rowName(item)} retomado.` }))
  const onSnooze = (item, step) => change(() => snoozeNextStep(keyOf(item, step)), (r) => ({
    tone: 'success', text: `Passo de ${rowName(item)} adiado ${untilText(r.until)}.`, undo: () => onResume(item, step),
  }))
  const row = (item) => (
    <Row key={`${item.class_id}|${item.subject}`} item={item} ctx={ctx} busy={busy} href={href}
      onIntervene={(step) => { setNotice(null); setTarget({ item, step }) }} onSnooze={onSnooze} onResume={onResume} />
  )

  return (
    <section className="card nxt" aria-labelledby="nxt-title" data-testid="next-steps">
      <header className="nxt__head">
        <h2 id="nxt-title" className="panel-head__title" ref={titleRef} tabIndex={-1}>Próximo passo das turmas</h2>
        {data?.period?.name && <span className="nxt__muted">{data.period.name}</span>}
      </header>

      {notice && (
        <Banner tone={notice.tone} onClose={() => setNotice(null)} autoCloseMs={NOTICE_MS}>
          {notice.text}
          {notice.undo && <>{' '}<button type="button" className="banner__inline" disabled={busy} onClick={notice.undo}>Desfazer</button></>}
          {notice.to && <>{' '}<Link className="banner__inline" to={href(notice.to)}>Abrir a intervenção</Link></>}
        </Banner>
      )}
      {loading && !data && <PanelLoading rows={3} label="Carregando o próximo passo das turmas" />}
      {error && <PanelError error={error} onRetry={reload} />}

      {data && !error && data.items.length === 0 && (
        <PanelEmpty message="Você ainda não tem turma com disciplina atribuída. Quem organiza as turmas é a gestão da escola." />
      )}
      {data && !error && data.items.length > 0 && (
        <div className="nxt__body" aria-busy={loading || busy}>
          {pending.length > 0
            ? <ul className="nxt__list" data-testid="next-steps-pending">{pending.map(row)}</ul>
            : <p className="nxt__calm">{snoozed.length > 0 ? 'Nada pendente agora, fora o que você adiou.' : 'Nada pendente nas suas turmas.'}</p>}
          <Quiet label={`Adiados (${snoozed.length})`} items={snoozed} row={row} id="snoozed" />
          <Quiet label={`Em dia (${clear.length})`} items={clear} row={row} id="clear" />
        </div>
      )}

      {target && (
        <InterventionDialog skillCode={target.step.skill.skill_code} description={target.step.skill.description}
          candidates={target.step.skill.students.map((st) => ({ ...st, status: 'difficulty' }))}
          klass={{ id: target.item.class_id, name: target.item.class_name }} subject={target.item.subject}
          onClose={() => setTarget(null)}
          onCreated={(it) => {
            setTarget(null)
            setNotice({ tone: 'success', text: `Intervenção registrada em ${target.step.skill.skill_code} para ${rowName(target.item)}.`, to: `/intervencoes/${it.id}` })
            reload().then(() => titleRef.current?.focus({ preventScroll: true }))
          }} />
      )}
    </section>
  )
}

// O número é de linhas, e não de turmas: a mesma turma pode ter duas disciplinas.
function Quiet({ label, items, row, id }) {
  if (items.length === 0) return null
  return (
    <details className="nxt__quiet" data-testid={`next-steps-${id}`}>
      <summary><IconChevronDown aria-hidden="true" />{label}</summary>
      <ul className="nxt__list">{items.map(row)}</ul>
    </details>
  )
}

function Row({ item, ctx, busy, href, onIntervene, onSnooze, onResume }) {
  const id = useId()
  const [why, setWhy] = useState(false)
  const [more, setMore] = useState(false)
  const { step } = item
  const name = rowName(item)
  const isSnoozed = step.kind === 'snoozed'
  // Passo adiado aparece sempre, para ninguém esquecer que existe.
  const hidden = isSnoozed ? [] : item.snoozed

  return (
    <li className="nxt__row" data-class={item.class_id} data-subject={item.subject} data-step={step.kind}>
      <div className="nxt__main">
        <h3 className="nxt__name" id={`${id}-name`}>{name}</h3>
        <p className="nxt__step">{isSnoozed
          ? `${stepText(item.snoozed[0], item, ctx)} · adiado ${untilText(item.snoozed[0].until)}`
          : stepText(step, item, ctx)}</p>
        <div className="nxt__toggles">
          <button type="button" className="nxt__toggle" aria-expanded={why} aria-controls={`${id}-why`} aria-label={`Por quê? ${name}`} onClick={() => setWhy(!why)}>Por quê?</button>
          {item.others.length > 0 && (
            <button type="button" className="nxt__toggle" aria-expanded={more} aria-controls={`${id}-more`} aria-label={`${othersLabel(item)} em ${name}`} onClick={() => setMore(!more)}>
              {othersLabel(item)}
            </button>
          )}
        </div>
      </div>
      <Actions step={isSnoozed ? item.snoozed[0] : step} item={item} ctx={ctx} busy={busy} href={href} main
        onIntervene={onIntervene} onSnooze={onSnooze} onResume={onResume} snoozed={isSnoozed} />

      <div id={`${id}-why`} className="nxt__extra" hidden={!why} data-testid="next-step-why">
        {stepReasons(isSnoozed ? item.snoozed[0] : step, item, ctx).map((t) => <p key={t}>{t}</p>)}
      </div>
      {item.others.length > 0 && (
        <ul id={`${id}-more`} className="nxt__extra nxt__others" hidden={!more} aria-label={`Outras pendências de ${name}`}>
          {item.others.map((s) => (
            <li key={s.kind} data-step={s.kind}>
              <span>{stepText(s, item, ctx)}</span>
              <Actions step={s} item={item} ctx={ctx} busy={busy} href={href} onIntervene={onIntervene} onSnooze={onSnooze} onResume={onResume} />
            </li>
          ))}
        </ul>
      )}
      {(isSnoozed ? item.snoozed.slice(1) : hidden).map((s) => (
        <p key={s.kind} className="nxt__extra nxt__later" data-step={s.kind}>
          <span>{stepText(s, item, ctx)} · adiado {untilText(s.until)}</span>
          <button type="button" className="pe-btn pe-btn--ghost" disabled={busy} aria-label={`Retomar: ${stepText(s, item, ctx)}, ${name}`} onClick={() => onResume(item, s)}>Retomar</button>
        </p>
      ))}
    </li>
  )
}

/** A ação e o adiamento de um passo. O nome acessível diz a turma. */
function Actions({ step, item, ctx, busy, href, main = false, snoozed = false, onIntervene, onSnooze, onResume }) {
  const name = rowName(item)
  const action = stepAction(step, item, ctx)
  const cls = `pe-btn ${main ? 'pe-btn--secondary' : 'pe-btn--ghost'}`
  return (
    <div className="nxt__actions">
      {snoozed ? (
        <button type="button" className={cls} disabled={busy} aria-label={`Retomar: ${name}`} onClick={() => onResume(item, step)}>Retomar</button>
      ) : (
        <>
          {canSnooze(step) && (
            <button type="button" className="pe-btn pe-btn--ghost nxt__snooze" disabled={busy} aria-label={`Adiar 7 dias: ${stepText(step, item, ctx)}, ${name}`} onClick={() => onSnooze(item, step)}>Adiar 7 dias</button>
          )}
          {action?.dialog && <button type="button" className={cls} disabled={busy} aria-label={`${action.label}: ${name}`} onClick={() => onIntervene(step)}>{action.label}</button>}
          {action?.to && <Link className={cls} to={href(action.to)} aria-label={`${action.label}: ${name}`}>{action.label}</Link>}
        </>
      )}
    </div>
  )
}
