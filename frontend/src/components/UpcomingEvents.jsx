import { useNavigate } from 'react-router-dom'

import { IconCalendarEvent } from './icons/Icons.jsx'
import { PanelEmpty } from './PanelState.jsx'
import './UpcomingEvents.css'

function formatEventWhen(iso) {
  if (!iso) return '—'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return '—'
  const day = date.toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })
  const time = date.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })
  return `${day} • ${time}`
}

/** 6.7 Próximos eventos — dados da API de home/calendário. */
export default function UpcomingEvents({ events = [] }) {
  const navigate = useNavigate()

  return (
    <section className="card events">
      <header className="panel-head">
        <h2 className="panel-head__title">Próximos eventos</h2>
        <button type="button" className="panel-head__link" onClick={() => navigate('/calendario')}>
          Ver calendário
        </button>
      </header>

      {events.length === 0 ? (
        <PanelEmpty
          message="Nenhum evento nos próximos 7 dias."
          actionLabel="Abrir calendário"
          onAction={() => navigate('/calendario')}
        />
      ) : (
        <ul className="events__list">
          {events.map((ev) => (
            <li key={ev.id} className="event">
              <span className="event__icon">
                <IconCalendarEvent />
              </span>
              <span className="event__body">
                <span className="event__title">{ev.title}</span>
                <span className="event__meta">{formatEventWhen(ev.starts_at)}</span>
              </span>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
