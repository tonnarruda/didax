import { useEffect, useMemo, useRef, useState } from 'react'
import { Link } from 'react-router-dom'

import { createEvent, deleteEvent, listEvents } from '../api/calendar.js'
import { listClasses } from '../api/classes.js'
import { IconCalendar, IconChevronDown, IconChevronLeft, IconChevronRight, IconPlus } from '../components/icons/Icons.jsx'
import { Button, Field, Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Banner, Modal, ModalFeedback, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import {
  agendaDays,
  eventsOnDay,
  followEnd,
  isAllDay,
  layoutDay,
  monthGrid,
  rangeFor,
  sameDay,
  shift,
  timeLabel,
  titleFor,
  weekDays,
  weekRangeLabel,
} from '../lib/calendarGrid.js'
import { classLabel } from '../lib/format.js'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './CalendarPage.css'
import { useConfirm } from '../components/Confirm.jsx'

const kindLabel = { aula: 'Aula', avaliacao: 'Avaliação', entrega: 'Entrega', reuniao: 'Reunião' }
const HOUR_PX = 48
const MONTH_MAX = 3 // eventos por dia antes do "Mais N"
const WEEKDAY_SHORT = ['dom.', 'seg.', 'ter.', 'qua.', 'qui.', 'sex.', 'sáb.']
const VIEWS = [
  { id: 'list', label: 'Lista' },
  { id: 'week', label: 'Semana' },
  { id: 'month', label: 'Mês' },
]

/** "2026-11-30T13:00" para o input datetime-local. */
function localInput(d) {
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

/** No celular a grade de 7 colunas não se lê: abre na lista. */
function initialView() {
  return typeof window !== 'undefined' && window.matchMedia?.('(max-width: 640px)').matches ? 'list' : 'week'
}

/** Próxima meia hora cheia, para o "Novo evento" sem horário escolhido. */
function nextSlot() {
  const d = new Date()
  d.setSeconds(0, 0)
  d.setMinutes(d.getMinutes() < 30 ? 30 : 60)
  return d
}

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

const emptyForm = { title: '', kind: 'aula', starts_at: '', ends_at: '', class_id: '' }

export default function CalendarPage() {
  const confirm = useConfirm()
  const { readOnly, isStudent, href } = useRole()
  const [view, setView] = useState(initialView)
  const [anchor, setAnchor] = useState(() => new Date())
  const [creating, setCreating] = useState(false)
  const [form, setForm] = useState(emptyForm)
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  // Erro de ação feita num modal (criar, excluir): aparece no próprio modal,
  // porque o banner da página fica atrás do overlay.
  const [modalFeedback, setModalFeedback] = useState(null)
  const [selected, setSelected] = useState(null)
  const [now, setNow] = useState(() => new Date())

  const range = useMemo(() => rangeFor(view, anchor), [view, anchor])
  const { data, error, loading, reload } = useAsync(
    (signal) => listEvents({ from: range.from.toISOString(), to: range.to.toISOString() }, signal),
    { deps: [range.from.getTime(), range.to.getTime()] },
  )
  const { data: classes } = useAsync((signal) => listClasses(signal, { year: 'all' }))
  const items = useMemo(() => data?.items ?? [], [data])
  const className = (id) => (classes?.items ?? []).find((c) => c.id === id)?.name ?? classLabel(id)

  // A linha de "agora" anda sozinha.
  useEffect(() => {
    const t = setInterval(() => setNow(new Date()), 60 * 1000)
    return () => clearInterval(t)
  }, [])

  const selectEvent = (ev) => {
    setModalFeedback(null)
    setSelected(ev)
  }
  const closeCreate = () => {
    setCreating(false)
    setModalFeedback(null)
  }

  const openCreate = (start) => {
    if (readOnly) return
    const from = start ?? nextSlot()
    const end = new Date(from.getTime() + 60 * 60 * 1000)
    setForm({ ...emptyForm, starts_at: localInput(from), ends_at: localInput(end) })
    setModalFeedback(null)
    setCreating(true)
  }

  const setStart = (value) => setForm((f) => ({ ...f, starts_at: value, ends_at: followEnd(f.starts_at, f.ends_at, value) }))
  const endBeforeStart = form.starts_at && form.ends_at && new Date(form.ends_at) <= new Date(form.starts_at)

  const submit = async (event) => {
    event.preventDefault()
    if (readOnly || endBeforeStart) return
    setBusy(true)
    setModalFeedback(null)
    try {
      await createEvent({
        ...form,
        title: form.title.trim(),
        starts_at: new Date(form.starts_at).toISOString(),
        ends_at: new Date(form.ends_at).toISOString(),
      })
      setCreating(false)
      setForm(emptyForm)
      setFeedback({ tone: 'success', text: 'Evento criado.' })
      await reload()
    } catch (err) {
      setModalFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const remove = async (ev) => {
    if (readOnly) return
    const ok = await confirm({
      title: 'Excluir evento?',
      message: <>O evento <strong>“{ev.title}”</strong> sai do calendário. Não dá para desfazer.</>,
      confirmLabel: 'Excluir evento',
      tone: 'danger',
    })
    if (!ok) return
    setModalFeedback(null)
    try {
      await deleteEvent(ev.id)
      setSelected(null)
      setFeedback({ tone: 'success', text: 'Evento excluído.' })
      await reload()
    } catch (err) {
      setModalFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const goDay = (day) => {
    setAnchor(day)
    setView('week')
  }

  const period = view === 'month' ? 'neste mês' : 'nesta semana'
  const inView = view === 'month' ? items.filter((ev) => new Date(ev.starts_at).getMonth() === anchor.getMonth() || new Date(ev.ends_at).getMonth() === anchor.getMonth()) : items
  const summary = loading
    ? ''
    : inView.length
      ? `${plural(inView.length, 'evento', 'eventos')} ${period}.`
      : `Nenhum evento ${period}.${readOnly ? '' : view === 'week' ? ' Clique num horário da grade para criar.' : ' Use “Novo evento” para criar.'}`
  const prevLabel = view === 'month' ? 'Mês anterior' : 'Semana anterior'
  const nextLabel = view === 'month' ? 'Próximo mês' : 'Próxima semana'

  return (
    <div className="pe pl cal-page">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Calendário</h1>
          <p className="pl-head__sub">
            {isStudent
              ? 'As aulas, provas e entregas das suas turmas.'
              : readOnly
                ? 'Sua agenda pessoal. A agenda de cada professor é dele: as aulas e provas das turmas não aparecem aqui.'
                : 'Suas aulas, avaliações, entregas e reuniões. As aulas agendadas pelo plano aparecem aqui sozinhas.'}
          </p>
        </div>
        {!readOnly && (
          <Button onClick={() => openCreate(null)}>
            <IconPlus /> Novo evento
          </Button>
        )}
      </div>

      <div className="cal-toolbar">
        <div className="cal-toolbar__nav">
          <Button variant="secondary" onClick={() => setAnchor(new Date())}>Hoje</Button>
          <button type="button" className="cal-icon-btn" aria-label={prevLabel} title={prevLabel} onClick={() => setAnchor((a) => shift(view, a, -1))}>
            <IconChevronLeft />
          </button>
          <button type="button" className="cal-icon-btn" aria-label={nextLabel} title={nextLabel} onClick={() => setAnchor((a) => shift(view, a, 1))}>
            <IconChevronRight />
          </button>
          <h2 className="cal-toolbar__title" aria-live="polite">{view === 'list' ? weekRangeLabel(anchor) : titleFor(view, anchor)}</h2>
          {loading && <Spinner />}
        </div>
        <div className="cal-switch" role="group" aria-label="Visualização">
          {VIEWS.map((v) => (
            <button key={v.id} type="button" aria-pressed={view === v.id} className={view === v.id ? 'is-on' : ''} onClick={() => setView(v.id)}>
              {v.label}
            </button>
          ))}
        </div>
      </div>

      <div className="cal-sub">
        <p className="cal-summary" data-testid="cal-summary">{summary}</p>
        <div className="cal-legend" aria-hidden="true">
          {Object.entries(kindLabel).map(([k, label]) => (
            <span key={k} className={`cal-legend__item cal-kind--${k}`}>
              <i /> {label}
            </span>
          ))}
        </div>
      </div>

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {error ? (
        <Banner tone="error" autoCloseMs={0}>
          {error.userMessage || 'Não foi possível carregar o calendário.'}{' '}
          <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>
        </Banner>
      ) : view === 'list' ? (
        <ListView anchor={anchor} events={items} now={now} loading={loading} readOnly={readOnly} className={className} onSelect={selectEvent} onCreate={() => openCreate(null)} />
      ) : view === 'week' ? (
        <WeekView anchor={anchor} events={items} now={now} onSelect={selectEvent} onSlot={readOnly ? null : openCreate} />
      ) : (
        <MonthView anchor={anchor} events={items} onSelect={selectEvent} onDay={goDay} />
      )}

      {selected && (
        <Modal
          title={selected.title}
          onClose={() => selectEvent(null)}
          footer={
            <>
              {!readOnly && (
                <Button variant="secondary" onClick={() => remove(selected)}>Excluir evento</Button>
              )}
              {selected.ref_type === 'lesson_plan' && selected.ref_id && (
                <Link className="pe-btn pe-btn--primary" to={href(`/planos/${selected.ref_id}`)}>
                  Abrir plano
                </Link>
              )}
            </>
          }
        >
          <ModalFeedback feedback={modalFeedback} onDismiss={() => setModalFeedback(null)} />
          <dl className="cal-detail">
            <dt>Tipo</dt>
            <dd><span className={`cal-pill cal-kind--${selected.kind}`}>{kindLabel[selected.kind] ?? selected.kind}</span></dd>
            <dt>Quando</dt>
            <dd>
              {new Date(selected.starts_at).toLocaleDateString('pt-BR', { weekday: 'long', day: '2-digit', month: 'long', year: 'numeric' })}
              {!isAllDay(selected) && ` · ${timeLabel(selected.starts_at)} – ${timeLabel(selected.ends_at)}`}
            </dd>
            {selected.class_id && (
              <>
                <dt>Turma</dt>
                <dd>{className(selected.class_id)}</dd>
              </>
            )}
          </dl>
        </Modal>
      )}

      {!readOnly && creating && (
        <Modal
          title="Novo evento"
          onClose={() => !busy && closeCreate()}
          footer={
            <>
              <Button variant="secondary" onClick={closeCreate} disabled={busy}>Cancelar</Button>
              <Button type="submit" form="event-form" disabled={busy || !form.title.trim() || !form.starts_at || !form.ends_at || endBeforeStart}>
                {busy && <Spinner />} Criar evento
              </Button>
            </>
          }
        >
          <ModalFeedback feedback={modalFeedback} onDismiss={() => setModalFeedback(null)} />
          <form id="event-form" className="cal-form" onSubmit={submit}>
            <Field label="Título" htmlFor="event-title" required>
              <input id="event-title" className="pe-input" value={form.title} maxLength={200} placeholder="Ex.: Prova de frações" onChange={(e) => setForm((value) => ({ ...value, title: e.target.value }))} required autoFocus />
            </Field>
            <fieldset className="cal-kinds">
              <legend className="pe-field__label">Tipo</legend>
              <div className="cal-kinds__opts">
                {Object.entries(kindLabel).map(([value, label]) => (
                  <label key={value} className={`cal-kinds__opt cal-kind--${value}${form.kind === value ? ' is-on' : ''}`}>
                    <input type="radio" name="event-kind" value={value} checked={form.kind === value} onChange={() => setForm((f) => ({ ...f, kind: value }))} />
                    <i aria-hidden="true" /> {label}
                  </label>
                ))}
              </div>
            </fieldset>
            <div className="cal-form__row">
              <Field label="Início" htmlFor="event-start" required>
                <input id="event-start" className="pe-input" type="datetime-local" value={form.starts_at} onChange={(e) => setStart(e.target.value)} required />
              </Field>
              <Field label="Fim" htmlFor="event-end" required hint={endBeforeStart ? undefined : 'Acompanha o início, com a mesma duração.'}>
                <input id="event-end" className="pe-input" type="datetime-local" value={form.ends_at} aria-invalid={endBeforeStart || undefined} aria-describedby={endBeforeStart ? 'event-end-error' : undefined} onChange={(e) => setForm((value) => ({ ...value, ends_at: e.target.value }))} required />
              </Field>
            </div>
            {endBeforeStart && <p id="event-end-error" className="cal-form__error" role="alert">O fim precisa ser depois do início.</p>}
            <Field label="Turma" htmlFor="event-class" optional hint="Com turma, os alunos dela veem o evento.">
              <div className="pe-select-wrap">
                <select id="event-class" className="pe-select" value={form.class_id} onChange={(e) => setForm((value) => ({ ...value, class_id: e.target.value }))}>
                  <option value="">Sem turma</option>
                  {(classes?.items ?? []).map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
                </select>
                <IconChevronDown className="pe-select-wrap__icon" aria-hidden="true" />
              </div>
            </Field>
          </form>
        </Modal>
      )}
    </div>
  )
}

/* ----------------------------------------------------------------- lista --- */

/**
 * A semana como agenda: só os dias com evento, cada um com hora, título,
 * tipo e turma. É a visão que cabe no celular e a que responde "o que tenho
 * esta semana" sem varrer a grade.
 */
function ListView({ anchor, events, now, loading, readOnly, className, onSelect, onCreate }) {
  const days = agendaDays(events, anchor)
  if (loading && !events.length) return null
  if (!days.length) {
    return (
      <div className="pl-empty" data-testid="cal-empty">
        <IconCalendar className="pl-empty__icon" />
        <div className="pl-empty__text">
          <h2 className="pl-empty__title">Semana livre</h2>
          <p className="pl-empty__desc">
            {readOnly ? 'Nada marcado para esta semana.' : 'Nada marcado para esta semana. Agende uma aula pelo plano ou crie um evento.'}
          </p>
        </div>
        {!readOnly && <Button variant="secondary" onClick={onCreate}><IconPlus /> Novo evento</Button>}
      </div>
    )
  }
  return (
    <section className="cal-list" aria-label="Eventos da semana" data-testid="cal-list">
      {days.map(({ day, events: list }) => (
        <div key={day.toISOString()} className={`cal-list__day${sameDay(day, now) ? ' is-today' : ''}`}>
          <h3 className="cal-list__date">
            <span className="cal-list__dow">{day.toLocaleDateString('pt-BR', { weekday: 'long' })}</span>
            <span className="cal-list__dm">{day.toLocaleDateString('pt-BR', { day: 'numeric', month: 'long' })}</span>
            {sameDay(day, now) && <Tag tone="primary">Hoje</Tag>}
          </h3>
          <ul className="cal-list__events">
            {list.map((ev) => (
              <li key={ev.id}>
                <button type="button" className={`cal-list__ev cal-kind--${ev.kind}`} onClick={() => onSelect(ev)}>
                  <span className="cal-list__time">{isAllDay(ev) ? 'Dia todo' : `${timeLabel(ev.starts_at)} – ${timeLabel(ev.ends_at)}`}</span>
                  <span className="cal-list__body">
                    <span className="cal-list__title">{ev.title}</span>
                    <span className="cal-list__meta">
                      <i aria-hidden="true" />
                      {[kindLabel[ev.kind] ?? ev.kind, ev.class_id ? className(ev.class_id) : ''].filter(Boolean).join(' · ')}
                    </span>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        </div>
      ))}
    </section>
  )
}

/* ---------------------------------------------------------------- semana --- */

function WeekView({ anchor, events, now, onSelect, onSlot }) {
  const days = weekDays(anchor)
  const scrollRef = useRef(null)
  const hours = Array.from({ length: 24 }, (_, h) => h)
  const allDay = days.map((d) => eventsOnDay(events, d).filter(isAllDay))
  const hasAllDay = allDay.some((list) => list.length > 0)

  // Abre a grade às 7h, como agenda de escola.
  useEffect(() => {
    // Folga de 12px para o rótulo "07:00" não ficar sob o cabeçalho.
    if (scrollRef.current) scrollRef.current.scrollTop = 7 * HOUR_PX - 12
  }, [])

  const slotClick = (day, e) => {
    if (!onSlot || e.target !== e.currentTarget) return
    const rect = e.currentTarget.getBoundingClientRect()
    const minutes = Math.floor(((e.clientY - rect.top) / HOUR_PX) * 2) * 30
    const start = new Date(day)
    start.setHours(0, minutes, 0, 0)
    onSlot(start)
  }

  return (
    <section className="cal-week" aria-label="Semana">
      <div className="cal-week__head">
        <div className="cal-week__gutter">GMT{-new Date().getTimezoneOffset() / 60 >= 0 ? '+' : ''}{-new Date().getTimezoneOffset() / 60}</div>
        {days.map((d) => (
          <div key={d.toISOString()} className={`cal-week__day${sameDay(d, now) ? ' is-today' : ''}`}>
            <span className="cal-week__dow">{WEEKDAY_SHORT[d.getDay()]}</span>
            <span className="cal-week__num">{d.getDate()}</span>
          </div>
        ))}
      </div>
      {hasAllDay && (
        <div className="cal-week__allday">
          <div className="cal-week__gutter" />
          {allDay.map((list, i) => (
            <div key={i} className="cal-week__allday-col">
              {list.map((ev) => (
                <button key={ev.id} type="button" className={`cal-pill cal-kind--${ev.kind}`} onClick={() => onSelect(ev)}>
                  {ev.title}
                </button>
              ))}
            </div>
          ))}
        </div>
      )}
      <div className="cal-week__body" ref={scrollRef}>
        <div className="cal-week__grid" style={{ height: 24 * HOUR_PX }}>
          <div className="cal-week__hours">
            {hours.map((h) => (
              <span key={h} style={{ top: h * HOUR_PX }}>{h === 0 ? '' : `${String(h).padStart(2, '0')}:00`}</span>
            ))}
          </div>
          {days.map((d) => {
            const blocks = layoutDay(events, d)
            const today = sameDay(d, now)
            const nowTop = (now.getHours() * 60 + now.getMinutes()) * (HOUR_PX / 60)
            return (
              <div
                key={d.toISOString()}
                className={`cal-week__col${onSlot ? ' is-clickable' : ''}`}
                onClick={(e) => slotClick(d, e)}
                title={onSlot ? 'Clique para criar um evento' : undefined}
              >
                {blocks.map((b) => (
                  <button
                    key={b.ev.id}
                    type="button"
                    className={`cal-block cal-kind--${b.ev.kind}${b.height < 45 ? ' cal-block--short' : ''}`}
                    aria-label={`${b.ev.title}, ${timeLabel(b.ev.starts_at)} – ${timeLabel(b.ev.ends_at)}`}
                    style={{
                      top: b.start * (HOUR_PX / 60),
                      height: b.height * (HOUR_PX / 60) - 2,
                      left: `calc(${(100 / b.lanes) * b.lane}% + 2px)`,
                      width: `calc(${100 / b.lanes}% - 4px)`,
                    }}
                    onClick={() => onSelect(b.ev)}
                  >
                    <span className="cal-block__title">{b.ev.title}</span>
                    <span className="cal-block__time">{timeLabel(b.ev.starts_at)} – {timeLabel(b.ev.ends_at)}</span>
                  </button>
                ))}
                {today && <div className="cal-now" style={{ top: nowTop }} aria-label="Agora" />}
              </div>
            )
          })}
        </div>
      </div>
    </section>
  )
}

/* ------------------------------------------------------------------- mês --- */

function MonthView({ anchor, events, onSelect, onDay }) {
  const days = monthGrid(anchor)
  const today = new Date()
  return (
    <section className="cal-month" aria-label="Mês">
      <div className="cal-month__head">
        {WEEKDAY_SHORT.map((w) => (
          <span key={w}>{w}</span>
        ))}
      </div>
      <div className="cal-month__grid">
        {days.map((d) => {
          const list = eventsOnDay(events, d)
          const shown = list.slice(0, MONTH_MAX)
          const other = d.getMonth() !== anchor.getMonth()
          return (
            <div key={d.toISOString()} className={`cal-month__cell${other ? ' is-other' : ''}`}>
              <button
                type="button"
                className={`cal-month__num${sameDay(d, today) ? ' is-today' : ''}`}
                onClick={() => onDay(d)}
                aria-label={`Ver a semana de ${d.toLocaleDateString('pt-BR')}`}
              >
                {d.getDate() === 1 ? d.toLocaleDateString('pt-BR', { day: 'numeric', month: 'short' }) : d.getDate()}
              </button>
              {shown.map((ev) =>
                isAllDay(ev) ? (
                  <button key={ev.id} type="button" className={`cal-pill cal-kind--${ev.kind}`} onClick={() => onSelect(ev)}>
                    {ev.title}
                  </button>
                ) : (
                  <button key={ev.id} type="button" className={`cal-month__ev cal-kind--${ev.kind}`} onClick={() => onSelect(ev)}>
                    <i />
                    <span className="cal-month__ev-time">{timeLabel(ev.starts_at)}</span>
                    <span className="cal-month__ev-title">{ev.title}</span>
                  </button>
                ),
              )}
              {list.length > MONTH_MAX && (
                <button type="button" className="cal-month__more" onClick={() => onDay(d)}>
                  Mais {list.length - MONTH_MAX}
                </button>
              )}
            </div>
          )
        })}
      </div>
    </section>
  )
}
