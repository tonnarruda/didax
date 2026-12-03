import { useState } from 'react'

import { listClasses } from '../api/classes.js'
import { listSchoolHistory } from '../api/history.js'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import {
  changeText,
  HISTORY_ACTION,
  HISTORY_GROUPS,
  HISTORY_ORIGIN,
  HISTORY_ROLE,
  HISTORY_WINDOWS,
} from '../lib/history.js'
import './ModulePages.css'
import './HistoryPage.css'

const dayFormat = new Intl.DateTimeFormat('pt-BR', { weekday: 'long', day: '2-digit', month: 'long', year: 'numeric' })
const timeFormat = new Intl.DateTimeFormat('pt-BR', { hour: '2-digit', minute: '2-digit' })

/** Agrupa as entradas por dia, na ordem em que vieram (mais recente primeiro). */
function byDay(items) {
  const out = []
  for (const e of items) {
    const raw = dayFormat.format(new Date(e.at))
    const day = raw.charAt(0).toUpperCase() + raw.slice(1)
    if (out.length === 0 || out[out.length - 1].day !== day) out.push({ day, items: [] })
    out[out.length - 1].items.push(e)
  }
  return out
}

/**
 * Histórico de alterações (F0-06): quem lançou ou mudou nota, publicou
 * avaliação, fechou ou reabriu período e mudou o calendário, com o antes e o
 * depois. Direção vê a escola; coordenação, as suas turmas.
 */
export default function HistoryPage() {
  const [group, setGroup] = useState('')
  const [classId, setClassId] = useState('')
  const [days, setDays] = useState(30)
  const classes = useAsync((signal) => listClasses(signal))
  const { data, error, loading, reload } = useAsync(
    (signal) => listSchoolHistory({ group, classId, days }, signal),
    { deps: [group, classId, days] },
  )
  const classNames = Object.fromEntries((classes.data?.items ?? []).map((c) => [c.id, c.name]))
  const items = data?.items ?? []

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Histórico de alterações</h1>
          <p className="page-head__subtitle">
            Notas, publicação de avaliações, fechamento de período e calendário: quem fez, quando e o que mudou.
          </p>
        </div>
      </header>

      <div className="module-toolbar">
        <select className="module-select" aria-label="Tipo de alteração" value={group} onChange={(e) => setGroup(e.target.value)}>
          {HISTORY_GROUPS.map((g) => (
            <option key={g.value} value={g.value}>{g.label}</option>
          ))}
        </select>
        <select
          className="module-select"
          aria-label="Turma"
          value={classId}
          onChange={(e) => setClassId(e.target.value)}
          disabled={classes.loading}
        >
          <option value="">Todas as turmas</option>
          {(classes.data?.items ?? []).map((c) => (
            <option key={c.id} value={c.id}>{c.name}</option>
          ))}
        </select>
        <select className="module-select" aria-label="Período" value={days} onChange={(e) => setDays(Number(e.target.value))}>
          {HISTORY_WINDOWS.map((w) => (
            <option key={w.value} value={w.value}>{w.label}</option>
          ))}
        </select>
      </div>

      {loading && !data && <PanelLoading label="Carregando o histórico…" />}
      {error && <PanelError error={error} onRetry={reload} />}
      {data && items.length === 0 && <PanelEmpty message="Nenhuma alteração com esses filtros." />}
      {items.length > 0 && (
        <div className="history" data-testid="history">
          {byDay(items).map(({ day, items: list }) => (
            <section key={day} className="history__day">
              <h2 className="history__day-title">{day}</h2>
              <ol className="history__list">
                {list.map((e) => (
                  <HistoryItem key={e.id} entry={e} classNames={classNames} />
                ))}
              </ol>
            </section>
          ))}
        </div>
      )}
    </div>
  )
}

function HistoryItem({ entry: e, classNames }) {
  // A turma que o rótulo já cita (fechamento: "7º B · 4º bimestre") não se repete.
  const classes = e.class_ids.map((id) => classNames[id]).filter((name) => name && !e.target_label.startsWith(name))
  return (
    <li className="history__item" data-action={e.action}>
      <time className="history__time" dateTime={e.at}>{timeFormat.format(new Date(e.at))}</time>
      <div className="history__body">
        <p className="history__head">
          <strong className="history__action">{HISTORY_ACTION[e.action] ?? e.action}</strong>
          <span className="history__muted">
            {' '}por {e.actor_name} · {HISTORY_ROLE[e.actor_role] ?? e.actor_role}
          </span>
        </p>
        <p className="history__target">
          {e.target_label}
          {classes.length > 0 && <span className="history__muted"> · {classes.join(', ')}</span>}
        </p>
        {e.changes.length > 0 && (
          <dl className="history__changes">
            {e.changes.map((c) => (
              <div key={c.field} className="history__change">
                <dt>{c.field}</dt>
                <dd>{changeText(c)}</dd>
              </div>
            ))}
          </dl>
        )}
        {e.reason && <p className="history__reason">Motivo: {e.reason}</p>}
        {e.origin !== 'app' && <span className="history__origin">{HISTORY_ORIGIN[e.origin] ?? e.origin}</span>}
      </div>
    </li>
  )
}
