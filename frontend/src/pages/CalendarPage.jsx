import { useMemo, useState } from 'react'

import { createEvent, deleteEvent, listEvents } from '../api/calendar.js'
import { listClasses } from '../api/classes.js'
import { IconCalendar, IconPlus, IconTrash } from '../components/icons/Icons.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Modal, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { classLabel } from '../lib/format.js'
import './ModulePages.css'

const emptyForm = { title: '', kind: 'aula', starts_at: '', ends_at: '', class_id: '' }
const kindLabel = { aula: 'Aula', avaliacao: 'Avaliação', entrega: 'Entrega', reuniao: 'Reunião' }

function rangeFor(view) {
  const now = new Date()
  if (view === 'week') {
    const from = new Date(now)
    from.setDate(now.getDate() - ((now.getDay() + 6) % 7))
    from.setHours(0, 0, 0, 0)
    const to = new Date(from)
    to.setDate(from.getDate() + 7)
    return { from: from.toISOString(), to: to.toISOString() }
  }
  const from = new Date(now.getFullYear(), now.getMonth(), 1)
  const to = new Date(now.getFullYear(), now.getMonth() + 1, 1)
  return { from: from.toISOString(), to: to.toISOString() }
}

export default function CalendarPage() {
  const { readOnly } = useRole()
  const [view, setView] = useState('month')
  const [creating, setCreating] = useState(false)
  const [form, setForm] = useState(emptyForm)
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const range = useMemo(() => rangeFor(view), [view])
  const { data, error, loading, reload } = useAsync(
    (signal) => listEvents(range, signal),
    { deps: [range.from, range.to] },
  )
  const { data: classes } = useAsync((signal) => listClasses(signal))

  const submit = async (event) => {
    event.preventDefault()
    if (readOnly) return
    setBusy(true)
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
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const remove = async (id) => {
    if (readOnly) return
    if (!window.confirm('Excluir este evento?')) return
    try {
      await deleteEvent(id)
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const items = data?.items ?? []
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Calendário</h1>
          <p className="page-head__subtitle">
            {readOnly
              ? 'Consulte aulas, avaliações, entregas e reuniões da escola.'
              : 'Acompanhe aulas, avaliações, entregas e reuniões.'}
          </p>
        </div>
        {!readOnly && (
          <button className="btn btn--primary" type="button" onClick={() => setCreating(true)}>
            <IconPlus /> Novo evento
          </button>
        )}
      </header>
      <div className="calendar-range">
        <div className="module-actions">
          <button className={`btn ${view === 'month' ? 'btn--primary' : 'btn--ghost'}`} type="button" onClick={() => setView('month')}>Mês</button>
          <button className={`btn ${view === 'week' ? 'btn--primary' : 'btn--ghost'}`} type="button" onClick={() => setView('week')}>Semana</button>
        </div>
        <span>{new Date().toLocaleDateString('pt-BR', { month: 'long', year: 'numeric' })}</span>
      </div>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {loading && <section className="card module-card"><PanelLoading rows={4} /></section>}
      {!loading && error && <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>}
      {!loading && !error && items.length === 0 && (
        <section className="card module-card">
          <PanelEmpty
            message="Nenhum evento neste período."
            actionLabel={readOnly ? undefined : 'Criar evento'}
            onAction={readOnly ? undefined : () => setCreating(true)}
          />
        </section>
      )}
      {!loading && !error && items.length > 0 && (
        <ul className="module-list">
          {items.map((item) => (
            <li className="module-list__item" key={item.id}>
              <IconCalendar />
              <div className="module-list__body">
                <strong className="module-list__title">{item.title}</strong>
                <p className="module-list__meta">
                  <span className="event-kind">{kindLabel[item.kind]}</span>{' '}
                  {new Date(item.starts_at).toLocaleString('pt-BR')} – {new Date(item.ends_at).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })}
                  {item.class_id ? ` • ${classLabel(item.class_id)}` : ''}
                </p>
              </div>
              {!readOnly && (
                <button className="module-icon-button" type="button" aria-label={`Excluir ${item.title}`} onClick={() => remove(item.id)}><IconTrash /></button>
              )}
            </li>
          ))}
        </ul>
      )}
      {!readOnly && creating && (
        <Modal
          title="Novo evento"
          onClose={() => !busy && setCreating(false)}
          footer={<><button className="btn btn--ghost" type="button" onClick={() => setCreating(false)}>Cancelar</button><button className="btn btn--primary" type="submit" form="event-form" disabled={busy || !form.title || !form.starts_at || !form.ends_at}>{busy ? <Spinner /> : null} Criar</button></>}
        >
          <form id="event-form" className="module-form" onSubmit={submit}>
            <Field label="Título" htmlFor="event-title"><input id="event-title" className="module-input" value={form.title} onChange={(e) => setForm((value) => ({ ...value, title: e.target.value }))} required /></Field>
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
