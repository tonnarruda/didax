import { IconCalendarEvent } from './icons/Icons.jsx'
import { proximosEventos } from '../data/mock.js'
import './UpcomingEvents.css'

/** 6.7 Próximos eventos — apenas os próximos sete dias. */
export default function UpcomingEvents() {
  return (
    <section className="card events">
      <header className="panel-head">
        <h2 className="panel-head__title">Próximos eventos</h2>
        <button type="button" className="panel-head__link">
          Ver calendário
        </button>
      </header>

      <ul className="events__list">
        {proximosEventos.map(({ id, titulo, data, hora }) => (
          <li key={id} className="event">
            <span className="event__icon">
              <IconCalendarEvent />
            </span>
            <span className="event__body">
              <span className="event__title">{titulo}</span>
              <span className="event__meta">
                {data} <span className="dot">•</span> {hora}
              </span>
            </span>
          </li>
        ))}
      </ul>
    </section>
  )
}
