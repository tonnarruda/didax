import { IconChevronRight } from './icons/Icons.jsx'
import { recentes } from '../data/mock.js'
import './RecentContent.css'

/** 6.6 Conteúdo recente */
export default function RecentContent() {
  return (
    <section className="card recents">
      <header className="panel-head">
        <h2 className="panel-head__title">Recentes</h2>
        <button type="button" className="panel-head__link">
          Ver todos
        </button>
      </header>

      <ul className="recents__list">
        {recentes.map(
          ({ id, titulo, disciplina, serie, quando, Icon, tone }) => (
            <li key={id}>
              <button type="button" className="recent">
                <span className={`recent__tile recent__tile--${tone}`}>
                  <Icon />
                </span>
                <span className="recent__body">
                  <span className="recent__title">{titulo}</span>
                  <span className="recent__meta">
                    {disciplina} <span className="dot">•</span> {serie}{' '}
                    <span className="dot">•</span> {quando}
                  </span>
                </span>
                <IconChevronRight className="recent__chevron" />
              </button>
            </li>
          )
        )}
      </ul>
    </section>
  )
}
