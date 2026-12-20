import { useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { IconHistory, IconSearch } from '../components/icons/Icons.jsx'
import { Button, Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Banner, FilterSelect, Spinner } from '../components/ui.jsx'
import {
  HISTORY_ACTION,
  HISTORY_GROUPS,
  HISTORY_LIMIT,
  HISTORY_ORIGIN,
  HISTORY_ROLE,
  HISTORY_WINDOWS,
  historyActors,
  matchesHistory,
} from '../lib/history.js'

const dayFormat = new Intl.DateTimeFormat('pt-BR', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' })
const timeFormat = new Intl.DateTimeFormat('pt-BR', { hour: '2-digit', minute: '2-digit' })
const DEFAULT_DAYS = 30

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

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`
const inWindow = (days) => (days === 365 ? 'no último ano' : `nos últimos ${days} dias`)

export default function HistoryPage({ role }) {
  const isCoordinator = role === 'coordenador'
  const [params, setParams] = useSearchParams()
  const group = params.get('tipo') ?? ''
  const classId = params.get('turma') ?? ''
  const actor = params.get('quem') ?? ''
  const q = params.get('q') ?? ''
  const rawDays = Number(params.get('dias'))
  const days = HISTORY_WINDOWS.some((w) => w.value === rawDays) ? rawDays : DEFAULT_DAYS
  const setParam = (key) => (value) => {
    const next = new URLSearchParams(params)
    if (value && !(key === 'dias' && Number(value) === DEFAULT_DAYS)) next.set(key, value)
    else next.delete(key)
    setParams(next, { replace: true })
  }
  const clear = () => setParams({}, { replace: true })

  const [classes, setClasses] = useState([])
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [tick, setTick] = useState(0)

  useEffect(() => {
    let cancelled = false
    async function load() {
      setLoading(true)
      try {
        const query = new URLSearchParams({ days: String(days) })
        if (group) query.set('group', group)
        if (classId) query.set('class_id', classId)
        const [history, classData] = await Promise.all([
          request(`/v1/history?${query}`),
          request('/v1/classes?year=all').catch(() => ({ items: [] })),
        ])
        if (!cancelled) {
          setData(history)
          setClasses(classData.items ?? [])
          setError('')
        }
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    load()
    return () => { cancelled = true }
  }, [group, classId, days, tick])

  const classNames = useMemo(() => Object.fromEntries(classes.map((c) => [c.id, c.name])), [classes])
  const all = useMemo(() => data?.items ?? [], [data])
  const items = useMemo(() => all.filter((e) => matchesHistory(e, { q, actor }, classNames)), [all, q, actor, classNames])
  const actors = historyActors(all)
  const narrowed = Boolean(group || classId || actor || q.trim())
  const capped = all.length >= HISTORY_LIMIT

  return (
    <div className="pe pl hist">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Histórico de alterações</h1>
          <p className="pl-head__sub">
            {isCoordinator
              ? 'Quem fez o quê nas suas turmas, quando e o que mudou: notas, publicações, períodos, observações e mais.'
              : 'Quem fez o quê na escola, quando e o que mudou: notas, publicações, períodos, observações e mais.'}
          </p>
        </div>
      </div>

      <div className="pl-tools">
        <div className="pl-search">
          <IconSearch className="pl-search__icon" />
          <input
            className="pe-input pl-search__input"
            type="search"
            placeholder="Buscar aluno, avaliação ou turma"
            aria-label="Buscar no histórico"
            value={q}
            onChange={(e) => setParam('q')(e.target.value)}
          />
        </div>
        <div className="pl-filters">
          <FilterSelect label="Tipo" value={group} options={HISTORY_GROUPS.filter((g) => g.value)} onChange={setParam('tipo')} />
          <FilterSelect label="Turma" value={classId} options={classes.map((c) => ({ value: c.id, label: c.name }))} onChange={setParam('turma')} />
          <FilterSelect label="Quem" value={actor} options={actors.map((a) => ({ value: a, label: a }))} onChange={setParam('quem')} />
          <FilterSelect
            label="Período"
            value={String(days)}
            options={HISTORY_WINDOWS.map((w) => ({ value: String(w.value), label: w.label }))}
            onChange={(v) => setParam('dias')(v || String(DEFAULT_DAYS))}
          />
        </div>
      </div>

      {loading && (
        <p role="status" className="pe-loading pl-loading">
          <Spinner /> Carregando o histórico…
        </p>
      )}

      {!loading && error && (
        <Banner tone="error">
          {error}{' '}
          <button type="button" className="banner__inline" onClick={() => setTick((n) => n + 1)}>Tentar de novo</button>
        </Banner>
      )}

      {!loading && !error && data && (
        <p className="hist-summary" data-testid="history-summary">
          {items.length === all.length
            ? `${plural(all.length, 'alteração', 'alterações')} ${inWindow(days)}`
            : `${items.length} de ${plural(all.length, 'alteração', 'alterações')} ${inWindow(days)} batem com a busca e os filtros`}
          {capped && ' · mostrando as 300 mais recentes; escolha um período menor ou um tipo para ver as anteriores.'}
        </p>
      )}

      {!loading && !error && data && items.length === 0 && (
        <div className="pl-empty" data-testid="history-empty">
          <IconHistory className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">{narrowed ? 'Nada com esses filtros' : `Nenhuma alteração ${inWindow(days)}`}</h2>
            <p className="pl-empty__desc">
              {narrowed
                ? 'A busca olha o aluno, a avaliação, a turma, quem fez e o que mudou. Tente outro termo ou limpe os filtros.'
                : 'Quando alguém lançar nota, publicar avaliação, fechar período ou abrir observações de um aluno, aparece aqui.'}
            </p>
          </div>
          {narrowed ? (
            <Button variant="secondary" onClick={clear}>Limpar busca e filtros</Button>
          ) : days < 365 && (
            <Button variant="secondary" onClick={() => setParam('dias')('365')}>Ver o último ano</Button>
          )}
        </div>
      )}

      {!loading && !error && items.length > 0 && (
        <div className="hist-days" data-testid="history">
          {byDay(items).map(({ day, items: list }) => (
            <section key={day} className="hist-day">
              <h2 className="hist-day__title">{day}</h2>
              <ol className="hist-list">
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
  const classes = (e.class_ids ?? []).map((id) => classNames[id]).filter((name) => name && !e.target_label.startsWith(name))
  return (
    <li className="hist-item" data-action={e.action}>
      <time className="hist-item__time" dateTime={e.at}>{timeFormat.format(new Date(e.at))}</time>
      <div className="hist-item__body">
        <p className="hist-item__head">
          <strong>{HISTORY_ACTION[e.action] ?? e.action}</strong>
          {e.origin !== 'app' && <Tag tone="neutral">{HISTORY_ORIGIN[e.origin] ?? e.origin}</Tag>}
        </p>
        {(e.target_label || classes.length > 0) && (
          <p className="hist-item__target">
            {e.target_label}
            {classes.length > 0 && <span className="hist-item__muted">{e.target_label ? ' · ' : ''}{classes.join(', ')}</span>}
          </p>
        )}
        {(e.changes ?? []).length > 0 && (
          <dl className="hist-changes">
            {e.changes.map((c) => (
              <div key={c.field} className="hist-change">
                <dt>{c.field}</dt>
                <dd>
                  {c.before && <del>{c.before}</del>}
                  {c.before && <span aria-hidden="true"> → </span>}
                  {c.after ? <ins>{c.after}</ins> : <span className="hist-item__muted">removido</span>}
                </dd>
              </div>
            ))}
          </dl>
        )}
        {e.reason && <p className="hist-item__reason">Motivo: {e.reason}</p>}
        <p className="hist-item__who">
          por {e.actor_name} · {HISTORY_ROLE[e.actor_role] ?? e.actor_role}
        </p>
      </div>
    </li>
  )
}
