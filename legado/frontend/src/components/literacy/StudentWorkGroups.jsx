import { Link } from 'react-router-dom'

import { Chip } from '../ui.jsx'

/**
 * Lista do aluno agrupada pela situação dele (Para fazer · Aguardando o
 * professor · Corrigidas · Encerradas). `title` e `meta` montam o card.
 */
export default function StudentWorkGroups({ groups, to, title, meta, labels = {}, hideTitles = false }) {
  return (
    <div className="lit-groups">
      {groups.map((g) => (
        <section key={g.id} className={`lit-group lit-group--${g.id}`} aria-labelledby={`grp-${g.id}`}>
          <h2 id={`grp-${g.id}`} className={hideTitles ? 'sr-only' : 'lit-group__title'}>
            {labels[g.id] ?? g.label} <span className="lit-group__count">· {g.items.length}</span>
          </h2>
          <ul className="lit-rubrics__list">
            {g.items.map(({ activity, state }) => (
              <li key={activity.id}>
                <Link className="lit-card" to={to(activity)}>
                  <span className="lit-card__chips">
                    <Chip tone={state.tone}>{state.label}</Chip>
                  </span>
                  <span className="lit-card__title">{title(activity)}</span>
                  <span className="lit-card__meta">{meta(activity, g.id)}</span>
                  {state.note && <span className="lit-card__note">{state.note}</span>}
                </Link>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </div>
  )
}
