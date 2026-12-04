import { useEffect, useMemo, useRef, useState } from 'react'
import { Link } from 'react-router-dom'

import { createEvent, deleteEvent, listEvents } from '../api/calendar.js'
import { listClasses } from '../api/classes.js'
import { IconChevronLeft, IconChevronRight, IconPlus } from '../components/icons/Icons.jsx'
import { PanelError } from '../components/PanelState.jsx'
import { Banner, Field, Modal, ModalFeedback, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import {
  eventsOnDay,
  isAllDay,
  layoutDay,
  monthGrid,
  rangeFor,
  sameDay,
  shift,
  timeLabel,
  titleFor,
  weekDays,
} from '../lib/calendarGrid.js'
import { classLabel } from '../lib/format.js'
import './ModulePages.css'
import './CalendarPage.css'
import { useConfirm } from '../components/Confirm.jsx'

const kindLabel = { aula: 'Aula', avaliacao: 'Avaliação', entrega: 'Entrega', reuniao: 'Reunião' }
const HOUR_PX = 48
const MONTH_MAX = 3 // eventos por dia antes do "Mais N"
const WEEKDAY_SHORT = ['dom.', 'seg.', 'ter.', 'qua.', 'qui.', 'sex.', 'sáb.']

/** "2026-11-30T13:00" para o input datetime-local. */
function localInput(d) {
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

const emptyForm = { title: '', kind: 'aula', starts_at: '', ends_at: '', class_id: '' }

export default function CalendarPage() {
  const confirm = useConfirm()
  const { readOnly, href } = useRole()
  const [view, setView] = useState('week')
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
    if (start) {
      const end = new Date(start.getTime() + 60 * 60 * 1000)
      setForm({ ...emptyForm, starts_at: localInput(start), ends_at: localInput(end) })
    } else {
      setForm(emptyForm)
    }
    setModalFeedback(null)
    setCreating(true)
  }

  const submit = async (event) => {
    event.preventDefault()
    if (readOnly) return
    setBusy(true)
    setModalFeedback(null)
    try {
      await createEvent({
        ...form,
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
      await reload()
    } catch (err) {
      setModalFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const goDay = (day) => {
    setAnchor(day)
    setView('week')
  }

  return (
    <div className="module-page cal-page">
      <header className="cal-toolbar">
        <div className="cal-toolbar__nav">
          <button type="button" className="btn btn--ghost" onClick={() => setAnchor(new Date())}>
            Hoje
          </button>
          <button type="button" className="cal-icon-btn" aria-label={view === 'week' ? 'Semana anterior' : 'Mês anterior'} onClick={() => setAnchor((a) => shift(view, a, -1))}>
            <IconChevronLeft />
          </button>
          <button type="button" className="cal-icon-btn" aria-label={view === 'week' ? 'Próxima semana' : 'Próximo mês'} onClick={() => setAnchor((a) => shift(view, a, 1))}>
            <IconChevronRight />
          </button>
          {/* O período é o título visível; o nome da página fica para leitor de
              tela e para quem procura "onde estou" pelo título da página. */}
          <h1 className="sr-only">Calendário</h1>
          <h2 className="cal-toolbar__title">{titleFor(view, anchor)}</h2>
          {loading && <Spinner />}
        </div>
        <div className="cal-toolbar__actions">
          <div className="cal-switch" role="group" aria-label="Visualização">
            <button type="button" aria-pressed={view === 'week'} className={view === 'week' ? 'is-on' : ''} onClick={() => setView('week')}>
              Semana
            </button>
            <button type="button" aria-pressed={view === 'month'} className={view === 'month' ? 'is-on' : ''} onClick={() => setView('month')}>
              Mês
            </button>
          </div>
          {!readOnly && (
            <button className="btn btn--primary" type="button" onClick={() => openCreate(null)}>
              <IconPlus /> Novo evento
            </button>
          )}
        </div>
      </header>

      <div className="cal-legend" aria-hidden="true">
        {Object.entries(kindLabel).map(([k, label]) => (
          <span key={k} className={`cal-legend__item cal-kind--${k}`}>
            <i /> {label}
          </span>
        ))}
      </div>

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {error ? (
        <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>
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
                <button type="button" className="btn btn--danger" onClick={() => remove(selected)}>
                  Excluir
                </button>
              )}
              {selected.ref_type === 'lesson_plan' && selected.ref_id && (
                <Link className="btn btn--primary" to={href(`/planos/${selected.ref_id}`)}>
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
          footer={<><button className="btn btn--ghost" type="button" onClick={closeCreate}>Cancelar</button><button className="btn btn--primary" type="submit" form="event-form" disabled={busy || !form.title || !form.starts_at || !form.ends_at}>{busy ? <Spinner /> : null} Criar</button></>}
        >
          <ModalFeedback feedback={modalFeedback} onDismiss={() => setModalFeedback(null)} />
          <form id="event-form" className="module-form" onSubmit={submit}>
            <Field label="Título" htmlFor="event-title"><input id="event-title" className="module-input" value={form.title} onChange={(e) => setForm((value) => ({ ...value, title: e.target.value }))} required autoFocus /></Field>
            <Field label="Tipo" htmlFor="event-kind"><select id="event-kind" className="module-select" value={form.kind} onChange={(e) => setForm((value) => ({ ...value, kind: e.target.value }))}>{Object.entries(kindLabel).map(([value, label]) => <option key={value} value={value}>{label}</option>)}</select></Field>
            <Field label="Início" htmlFor="event-start"><input id="event-start" className="module-input" type="datetime-local" value={form.starts_at} onChange={(e) => setForm((value) => ({ ...value, starts_at: e.target.value }))} required /></Field>
            <Field label="Fim" htmlFor="event-end"><input id="event-end" className="module-input" type="datetime-local" value={form.ends_at} onChange={(e) => setForm((value) => ({ ...value, ends_at: e.target.value }))} required /></Field>
            <Field label="Turma" htmlFor="event-class" hint="Opcional"><select id="event-class" className="module-select" value={form.class_id} onChange={(e) => setForm((value) => ({ ...value, class_id: e.target.value }))}><option value="">Sem turma</option>{(classes?.items ?? []).map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}</select></Field>
          </form>
        </Modal>
      )}
    </div>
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
                    className={`cal-block cal-kind--${b.ev.kind}`}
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
