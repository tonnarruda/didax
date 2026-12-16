import { Fragment, useEffect, useId, useMemo, useRef, useState } from 'react'

import { getTeacherTransfers, setAllocations, transferTeacherCredits } from '../api/credits.js'

import { useAICredits } from '../hooks/useAICredits.jsx'
import {
  allocationSummary,
  batchPlan,
  costExamples,
  belowDefault,
  creditsStatus,
  featureName,
  formatCredits,
  freeFor,
  isPending,
  monthName,
  parseCap,
  percentLabel,
  staffRole,
  teacherRows,
  teacherUsage,
  transferable,
  usageDelta,
  usagePercent,
  usageTone,
} from '../lib/aiCredits.js'
import { initials } from '../lib/format.js'
import { IconHistory, IconViewGrid, IconViewList } from './icons/Icons.jsx'
import { Tabs } from './Tabs.jsx'
import { Banner } from './ui.jsx'
import './AICreditsCard.css'

/**
 * Cartão "Créditos de IA" em Configurações, para coordenação e administração
 * (SPEC-018 CR-12, CR-18, CR-19). A coordenação libera quanto cada professor
 * recebe por mês, um a um ou em lote, e transfere a sobra do mês entre eles.
 * Só créditos: nenhum valor em dinheiro.
 */
export default function AICreditsCard() {
  const { data, refresh } = useAICredits()
  useEffect(refresh, [refresh])

  // Professor recebe só o próprio saldo; sem franquia no objeto, não há o que mostrar.
  if (!data || data.allowance === undefined) return null

  return (
    <section className="card module-card ai-credits" aria-labelledby="ai-credits-title">
      <header className="ai-credits__head">
        <h2 id="ai-credits-title" className="module-section-title">
          Resumo do mês
        </h2>
        <span className="ai-credits__period">{monthName(data.period)}</span>
      </header>
      <p className={`ai-credits__status${data.blocked ? ' ai-credits__status--blocked' : ''}`}>{creditsStatus(data)}</p>

      <Kpis data={data} />
      <CreditsTabs data={data} onChanged={refresh} />
    </section>
  )
}

/** Três números do mês: quanto está liberado, quanto foi usado e quem espera liberação. */
function Kpis({ data }) {
  const s = allocationSummary(data)
  const used = usagePercent(data.used, data.allowance)
  const left = Math.max((data.allowance ?? 0) - (data.used ?? 0), 0)
  const { pending, unused } = teacherRows(data)
  const month = capitalize(monthName(data.period).split(' de ')[0])

  return (
    <div className="ai-kpis">
      <div className="ai-kpi">
        <span className="ai-kpi__label">Liberado aos professores</span>
        <span className="ai-kpi__value">
          {formatCredits(s.allocated)} <small>de {formatCredits(s.pool)} por mês</small>
        </span>
        <Meter percent={s.percent} tone={s.over ? 'out' : 'ok'} label="Créditos liberados do saldo da escola" />
        {s.over > 0 ? (
          <span className="ai-kpi__sub ai-kpi__sub--alert">{formatCredits(s.over)} acima do saldo. Reduza alguma liberação.</span>
        ) : (
          <span className="ai-kpi__sub">
            <strong>{formatCredits(s.free)}</strong> {s.free === 1 ? 'livre' : 'livres'} para liberar
          </span>
        )}
        {s.inactiveSpent > 0 && (
          <span className="ai-kpi__sub">
            {formatCredits(s.inactiveSpent)} já {s.inactiveSpent === 1 ? 'gasto' : 'gastos'} este mês por professores desativados; voltam no mês que vem
          </span>
        )}
        <span className="ai-kpi__sub">
          Franquia {formatCredits(data.allowance)}
          {s.packages > 0 ? ` + ${formatCredits(s.packages)} em pacotes` : ''}
        </span>
      </div>
      <div className="ai-kpi">
        <span className="ai-kpi__label">Consumo em {month}</span>
        <span className="ai-kpi__value">
          {formatCredits(data.used)} <small>de {formatCredits(data.allowance)}</small>
        </span>
        <Meter percent={used} tone={usageTone(used)} label="Uso da franquia do mês" />
        <span className="ai-kpi__sub">
          {data.allowance
            ? `${percentLabel(data.used, data.allowance)} usado · ${formatCredits(left)} disponíveis`
            : 'Sem franquia contratada'}
        </span>
      </div>
      <div className={`ai-kpi${pending ? ' ai-kpi--attention' : ''}`}>
        {pending > 0 ? (
          <>
            <span className="ai-kpi__label">Aguardando liberação</span>
            <span className="ai-kpi__value">
              {pending} {pending === 1 ? 'professor' : 'professores'}
            </span>
            <span className="ai-kpi__sub">Estão sem créditos de IA até você liberar.</span>
          </>
        ) : (
          <>
            <span className="ai-kpi__label">Não usaram a IA</span>
            <span className="ai-kpi__value">
              {unused} {unused === 1 ? 'professor' : 'professores'}
            </span>
            <span className="ai-kpi__sub">Neste mês. Pode ser crédito para transferir.</span>
          </>
        )}
      </div>
    </div>
  )
}

function Meter({ percent, tone, label }) {
  return (
    <div
      className={`ai-credits__meter ai-credits__meter--${tone}`}
      role="meter"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent ?? 0}
    >
      <span style={{ width: `${Math.min(percent ?? 0, 100)}%` }} />
    </div>
  )
}

const TABS = [
  { key: 'professores', label: 'Professores', Icon: IconViewList },
  { key: 'uso', label: 'Uso da escola', Icon: IconViewGrid },
  { key: 'historico', label: 'Transferências', Icon: IconHistory },
]

/** Abas: professores (liberação e transferência), uso da escola e histórico. */
function CreditsTabs({ data, onChanged }) {
  const [tab, setTab] = useState('professores')
  const [notice, setNotice] = useState(null)
  const uid = useId()
  const done = (text) => {
    setNotice({ tone: 'success', text })
    onChanged()
  }
  const fail = (text) => setNotice({ tone: 'error', text })
  const select = (key) => {
    setTab(key)
    setNotice(null)
  }
  const counts = { professores: data.by_teacher?.length ?? 0 }

  return (
    <div className="ai-tabs">
      <Tabs
        tabs={TABS.map(({ key, label, Icon }) => ({
          id: key,
          label,
          Icon,
          count: counts[key],
        }))}
        active={tab}
        onChange={select}
        idPrefix={uid}
        label="Gestão de créditos"
        className="ai-tabs__list"
      />
      <div className="ai-tabs__panel" role="tabpanel" id={`${uid}-panel-${tab}`} aria-labelledby={`${uid}-tab-${tab}`}>
        {notice && (
          <div className="ai-tabs__notice">
            <Banner tone={notice.tone} onClose={() => setNotice(null)}>
              {notice.text}
            </Banner>
          </div>
        )}
        {tab === 'professores' && <Teachers data={data} onDone={done} onError={fail} />}
        {tab === 'uso' && <SchoolUsage data={data} />}
        {tab === 'historico' && <TransferHistory />}
      </div>
    </div>
  )
}

/**
 * Professores (CR-18, CR-19): busca e filtros, a tabela com o liberado e o uso
 * de cada um, liberação na própria linha, seleção para liberar em lote e a
 * transferência a partir da linha de quem tem sobra.
 */
function Teachers({ data, onDone, onError }) {
  const [filter, setFilter] = useState(() => (teacherRows(data).pending > 0 ? 'aguardando' : 'todos'))
  const [query, setQuery] = useState('')
  const [open, setOpen] = useState(null) // linha com o detalhe por funcionalidade aberto
  const [editing, setEditing] = useState(null) // linha com a liberação em edição
  const [selected, setSelected] = useState(() => new Set())
  const [transferFrom, setTransferFrom] = useState(null) // painel de transferência aberto
  const { rows, total, pending, atLimit, unused } = teacherRows(data, filter, query)
  const byId = useMemo(() => new Map((data.by_teacher ?? []).map((t) => [t.user_id, t])), [data.by_teacher])
  const activeTeachers = (data.by_teacher ?? []).filter((t) => t.active !== false)
  const selectable = rows.filter((t) => t.active !== false)
  const chosen = [...selected].map((id) => byId.get(id)).filter((t) => t && t.active !== false)
  const allSelected = selectable.length > 0 && selectable.every((t) => selected.has(t.user_id))
  const month = monthName(data.period).split(' de ')[0]
  const prevMonth = monthName(data.prev_period).split(' de ')[0]

  if (!total) return <p className="ai-credits__muted">Nenhum professor ativo na escola ainda.</p>

  const toggle = (id) =>
    setSelected((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  const toggleAll = () =>
    setSelected((prev) => {
      const next = new Set(prev)
      selectable.forEach((t) => (allSelected ? next.delete(t.user_id) : next.add(t.user_id)))
      return next
    })
  const finish = (text) => {
    setEditing(null)
    setSelected(new Set())
    setTransferFrom(null)
    onDone(text)
  }
  const filters = [
    ['todos', 'Todos', total],
    ['aguardando', 'Aguardando liberação', pending],
    ['no-limite', 'Usaram tudo', atLimit],
    ['sem-uso', 'Não usaram', unused],
  ]

  return (
    <div className="aic-teachers">
      <div className="aic-toolbar">
        <input
          type="search"
          className="module-input aic-toolbar__search"
          placeholder="Buscar professor…"
          aria-label="Buscar professor"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
        <div className="aic-filter" role="group" aria-label="Filtrar professores">
          {filters.map(([key, label, n]) =>
            key === 'todos' || n > 0 || filter === key ? (
              <button key={key} type="button" aria-pressed={filter === key} onClick={() => setFilter(key)}>
                {label} <span className="aic-filter__count">{n}</span>
              </button>
            ) : null,
          )}
        </div>
        {activeTeachers.length > 1 && !transferFrom && (
          <button type="button" className="btn btn--ghost aic-toolbar__transfer" onClick={() => setTransferFrom('')}>
            Transferir créditos
          </button>
        )}
      </div>

      <details className="aic-how">
        <summary>Como funciona</summary>
        <ul>
          <li>Você decide quanto cada professor recebe por mês. O valor se repete todo mês até você mudar.</li>
          <li>
            A soma liberada não passa do saldo da escola: a franquia mais os pacotes extras. Professor novo começa sem créditos até você
            liberar.
          </li>
          <li>Marque vários professores para liberar o mesmo valor ou dividir um total entre eles.</li>
          <li>
            Transferir passa créditos que um professor não vai usar para outro, só até o fim de {month}. No mês seguinte cada um volta ao
            que tem liberado.
          </li>
          {data.mode === 'sombra' && <li>No piloto o liberado só registra o uso: ninguém é bloqueado.</li>}
        </ul>
      </details>

      {transferFrom !== null && (
        <TransferPanel
          key={transferFrom}
          data={data}
          teachers={activeTeachers}
          initialFrom={transferFrom}
          onCancel={() => setTransferFrom(null)}
          onDone={finish}
          onError={onError}
        />
      )}

      {rows.length === 0 ? (
        <p className="ai-credits__muted aic-empty">
          {query
            ? 'Nenhum professor com esse nome.'
            : ({
                aguardando: 'Nenhum professor aguardando liberação.',
                'no-limite': 'Nenhum professor usou tudo o que tem neste mês.',
                'sem-uso': 'Todos os professores usaram a IA neste mês.',
              }[filter] ?? 'Nenhum professor.')}
        </p>
      ) : (
        <table className="aic-table">
          <caption className="ai-teachers__sr">Créditos de IA por professor em {month}</caption>
          <thead>
            <tr>
              <th scope="col" className="aic-table__check">
                <input
                  type="checkbox"
                  aria-label={allSelected ? 'Desmarcar todos' : 'Marcar todos os professores da lista'}
                  checked={allSelected}
                  onChange={toggleAll}
                  disabled={selectable.length === 0}
                />
              </th>
              <th scope="col">Professor</th>
              <th scope="col" className="num">
                Liberado por mês
              </th>
              <th scope="col">Uso em {month}</th>
              <th scope="col" className="num">
                Em {prevMonth}
              </th>
              <th scope="col">
                <span className="ai-teachers__sr">Ações</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.map((t) => (
              <TeacherRow
                key={t.user_id}
                t={t}
                data={data}
                month={month}
                prevMonth={prevMonth}
                checked={selected.has(t.user_id)}
                onCheck={() => toggle(t.user_id)}
                expanded={open === t.user_id}
                onExpand={() => setOpen(open === t.user_id ? null : t.user_id)}
                editing={editing === t.user_id}
                onEdit={() => setEditing(t.user_id)}
                onCancelEdit={() => setEditing(null)}
                onTransfer={() => setTransferFrom(t.user_id)}
                canTransfer={activeTeachers.length > 1}
                onDone={finish}
                onError={onError}
              />
            ))}
          </tbody>
        </table>
      )}

      {chosen.length > 0 && (
        <BatchBar data={data} teachers={chosen} onClear={() => setSelected(new Set())} onDone={finish} onError={onError} />
      )}
    </div>
  )
}

/** Uma linha da tabela: quem é, quanto tem liberado (editável), o uso e as ações. */
function TeacherRow({
  t,
  data,
  month,
  prevMonth,
  checked,
  onCheck,
  expanded,
  onExpand,
  editing,
  onEdit,
  onCancelEdit,
  onTransfer,
  canTransfer,
  onDone,
  onError,
}) {
  const name = t.name || 'Professor'
  const active = t.active !== false
  const pending = isPending(t)
  const usage = teacherUsage(t)
  const delta = usageDelta(t.credits, t.prev_credits)
  const canExpand = t.by_feature?.length > 0
  const sendable = transferable(t)

  return (
    <Fragment>
      <tr className={`aic-row${checked ? ' aic-row--checked' : ''}${active ? '' : ' aic-row--off'}`}>
        <td className="aic-table__check">
          {active && <input type="checkbox" aria-label={`Marcar ${name}`} checked={checked} onChange={onCheck} />}
        </td>
        <th scope="row" className="aic-whocell">
          <span className="aic-who">
            <span className="ai-teachers__avatar" aria-hidden="true">
              {initials(name) || '?'}
            </span>
            <span className="aic-who__text">
              <span className="aic-who__line">
                {canExpand ? (
                  <button
                    type="button"
                    className="aic-who__toggle"
                    aria-expanded={expanded}
                    aria-controls={`ai-t-${t.user_id}`}
                    onClick={onExpand}
                  >
                    {name}
                    <span className="aic-who__chevron" aria-hidden="true">
                      {expanded ? '▾' : '▸'}
                    </span>
                  </button>
                ) : (
                  <span className="aic-who__name">{name}</span>
                )}
                {!active && <span className="aic-tag">desativado</span>}
                {pending && <span className="aic-tag aic-tag--pending">aguardando</span>}
                {active && !pending && t.cap_reached && <span className="aic-tag aic-tag--out">usou tudo</span>}
                {belowDefault(t, data.default_cap) && (
                  <span className="aic-tag aic-tag--pending" title="Menos que o padrão do contrato: complete transferindo de outro professor ou peça um pacote ao Didax.">
                    {formatCredits(t.cap)} de {formatCredits(data.default_cap)} do padrão
                  </span>
                )}
              </span>
              {t.subjects?.length > 0 && <span className="aic-who__sub">{t.subjects.join(' · ')}</span>}
            </span>
          </span>
        </th>
        <td className="num aic-alloc" data-label="Liberado por mês">
          {editing ? (
            <AllocationEditor t={t} data={data} onCancel={onCancelEdit} onDone={onDone} onError={onError} />
          ) : (
            <span className="aic-alloc__view">
              <span className={pending ? 'aic-alloc__none' : 'aic-alloc__value'}>{pending ? '—' : formatCredits(t.cap)}</span>
              {active && (
                <button
                  type="button"
                  className={`aic-link${pending ? ' aic-link--strong' : ''}`}
                  onClick={onEdit}
                  aria-label={`${pending ? 'Liberar créditos para' : 'Alterar o liberado de'} ${name}`}
                >
                  {pending ? 'Liberar' : 'Alterar'}
                </button>
              )}
            </span>
          )}
        </td>
        <td className="aic-usage" data-label={`Uso em ${month}`}>
          {usage.noQuota ? (
            <span className="ai-credits__muted">{usage.used ? `${formatCredits(usage.used)} usados · ` : ''}sem créditos neste mês</span>
          ) : (
            <div className={`ai-usage ai-usage--${usage.tone}`}>
              <span className="ai-usage__nums">
                <strong>{formatCredits(usage.used)}</strong> de {formatCredits(usage.total)}
              </span>
              <span
                className="ai-usage__bar"
                role="meter"
                aria-label={`Uso de ${name} no mês`}
                aria-valuemin={0}
                aria-valuemax={100}
                aria-valuenow={usage.percent ?? 0}
              >
                <span style={{ width: `${usage.percent ?? 0}%` }} />
              </span>
              <span className="ai-usage__caption">
                {formatCredits(usage.remaining)} restantes
                {usage.notes.length > 0 ? ` · ${usage.notes.join(' · ')}` : ''}
              </span>
            </div>
          )}
        </td>
        <td className="num aic-prev" data-label={`Em ${prevMonth}`}>
          <span className="aic-prev__value">
            <span>{formatCredits(t.prev_credits)}</span>
            {delta.label && <span className={`ai-teachers__delta ai-teachers__delta--${delta.tone}`}>{delta.label}</span>}
          </span>
        </td>
        <td className="aic-actions">
          {active && canTransfer && sendable > 0 && (
            <button type="button" className="aic-link" onClick={onTransfer} aria-label={`Transferir créditos de ${name}`}>
              Transferir
            </button>
          )}
        </td>
      </tr>
      {expanded && (
        <tr id={`ai-t-${t.user_id}`} className="aic-detail">
          <td />
          <td colSpan={5}>
            <ul>
              {t.by_feature.map((f) => (
                <li key={f.feature}>
                  <span>{featureName(f.feature)}</span>
                  <span>{formatCredits(f.credits)}</span>
                </li>
              ))}
            </ul>
          </td>
        </tr>
      )}
    </Fragment>
  )
}

/** Liberação de um professor na própria linha: valor, quanto sobra e salvar. */
function AllocationEditor({ t, data, onCancel, onDone, onError }) {
  const name = t.name || 'o professor'
  const [text, setText] = useState(isPending(t) ? '' : String(t.cap ?? 0))
  const [busy, setBusy] = useState(false)
  const inputRef = useRef(null)
  useEffect(() => inputRef.current?.focus(), [])
  const limit = freeFor(data, [t])
  const parsed = text.trim() === '' ? null : parseCap(text)
  const over = parsed?.value !== undefined && parsed.value > limit && parsed.value > Number(t.cap ?? 0)

  const save = async (e) => {
    e.preventDefault()
    if (busy) return
    if (!parsed) return onError(`Informe quantos créditos ${name} recebe por mês.`)
    if (parsed.error) return onError(parsed.error)
    if (over) return onError(`Dá para liberar até ${formatCredits(limit)} créditos para ${name} sem passar do saldo da escola.`)
    setBusy(true)
    try {
      await setAllocations([{ user_id: t.user_id, credits: parsed.value }])
      onDone(`${name} agora recebe ${formatCredits(parsed.value)} créditos por mês.`)
    } catch (err) {
      onError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <form className="aic-editor" onSubmit={save} onKeyDown={(e) => e.key === 'Escape' && onCancel()}>
      <span className="aic-editor__row">
        <input
          ref={inputRef}
          className="module-input aic-editor__input"
          inputMode="numeric"
          aria-label={`Créditos por mês para ${name}`}
          aria-invalid={over || undefined}
          placeholder="0"
          value={text}
          onChange={(e) => setText(e.target.value.replace(/[^\d.]/g, ''))}
        />
        <button type="submit" className="btn btn--primary aic-editor__save" disabled={busy}>
          Salvar
        </button>
        <button type="button" className="aic-link" onClick={onCancel}>
          Cancelar
        </button>
      </span>
      <span className={`aic-editor__hint${over ? ' aic-editor__hint--error' : ''}`}>
        {over ? `Passa do saldo. Máximo ${formatCredits(limit)}` : `Até ${formatCredits(limit)} sem passar do saldo`}
      </span>
    </form>
  )
}

/**
 * Liberação em lote para os professores marcados: o mesmo valor para cada um
 * ou um total dividido igualmente. Mostra antes de salvar quanto cada um
 * recebe e como fica o saldo da escola.
 */
function BatchBar({ data, teachers, onClear, onDone, onError }) {
  const uid = useId()
  const [mode, setMode] = useState('cada')
  const [text, setText] = useState('')
  const [busy, setBusy] = useState(false)
  const n = teachers.length
  const parsed = text.trim() === '' ? null : parseCap(text)
  const plan = batchPlan(data, teachers, mode, parsed?.value ?? 0)
  const { pool } = allocationSummary(data)
  const room = freeFor(data, teachers)
  const who = n === 1 ? teachers[0].name || '1 professor' : `${n} professores`

  const submit = async (e) => {
    e.preventDefault()
    if (busy) return
    if (!parsed) return onError(mode === 'cada' ? 'Informe quantos créditos cada professor recebe por mês.' : 'Informe o total a dividir.')
    if (parsed.error) return onError(parsed.error)
    if (plan.excess) return onError(`A liberação passa do saldo da escola em ${formatCredits(plan.excess)} créditos.`)
    setBusy(true)
    try {
      await setAllocations(plan.items)
      onDone(
        `${n === 1 ? who : `${n} professores`} ${n === 1 ? 'recebe' : 'recebem'} agora ${formatCredits(plan.each)} créditos por mês${n === 1 ? '' : ' cada'}.`,
      )
    } catch (err) {
      onError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <form className="aic-batch" onSubmit={submit} aria-label="Liberar créditos para os professores marcados">
      <div className="aic-batch__head">
        <strong>
          {n} {n === 1 ? 'professor marcado' : 'professores marcados'}
        </strong>
        <button type="button" className="aic-link" onClick={onClear}>
          Desmarcar
        </button>
      </div>
      <div className="aic-batch__body">
        <fieldset className="aic-batch__modes">
          <legend className="ai-teachers__sr">Como liberar</legend>
          <label className="module-check">
            <input type="radio" name={`${uid}-mode`} checked={mode === 'cada'} onChange={() => setMode('cada')} />
            Mesmo valor para cada
          </label>
          <label className="module-check">
            <input type="radio" name={`${uid}-mode`} checked={mode === 'dividir'} onChange={() => setMode('dividir')} />
            Dividir um total
          </label>
        </fieldset>
        <span className="aic-batch__amount">
          <input
            className="module-input"
            inputMode="numeric"
            aria-label={mode === 'cada' ? 'Créditos por mês para cada professor' : 'Total de créditos por mês a dividir'}
            aria-invalid={plan.excess > 0 || undefined}
            placeholder="0"
            value={text}
            onChange={(e) => setText(e.target.value.replace(/[^\d.]/g, ''))}
          />
          <span className="ai-panel__unit">{mode === 'cada' ? 'créditos cada' : 'créditos no total'}</span>
        </span>
        {mode === 'dividir' && room > 0 && (
          <button type="button" className="aic-link" onClick={() => setText(String(room))}>
            Usar todo o saldo livre ({formatCredits(room)})
          </button>
        )}
        <button type="submit" className="btn btn--primary aic-batch__submit" disabled={busy || !parsed || plan.excess > 0}>
          Liberar para {n === 1 ? '1 professor' : `${n} professores`}
        </button>
      </div>
      <p className={`aic-batch__preview${plan.excess ? ' aic-batch__preview--error' : ''}`} aria-live="polite">
        {!parsed || parsed.error
          ? `Dá para liberar até ${formatCredits(room)} créditos por mês para ${n === 1 ? 'ele' : 'eles'}, somando o que já têm.`
          : plan.excess
            ? `Passa do saldo da escola em ${formatCredits(plan.excess)} créditos. Máximo para ${n === 1 ? 'ele' : 'eles'}: ${formatCredits(room)}.`
            : `${n === 1 ? 'Recebe' : 'Cada um recebe'} ${formatCredits(plan.each)} por mês${plan.leftover ? ` (${plan.leftover === 1 ? 'sobra' : 'sobram'} ${formatCredits(plan.leftover)} da divisão)` : ''}. Liberado na escola: ${formatCredits(plan.after)} de ${formatCredits(pool)}.`}
      </p>
    </form>
  )
}

/**
 * Transferência no mês (CR-19): de quem tem sobra para quem precisa. Mostra
 * quanto cada um fica tendo depois e deixa claro que vale só até o fim do mês.
 */
function TransferPanel({ data, teachers, initialFrom, onCancel, onDone, onError }) {
  const uid = useId()
  const [from, setFrom] = useState(initialFrom)
  const [to, setTo] = useState('')
  const [text, setText] = useState('')
  const [busy, setBusy] = useState(false)
  const month = monthName(data.period).split(' de ')[0]
  const fromT = teachers.find((x) => x.user_id === from)
  const toT = teachers.find((x) => x.user_id === to)
  const available = fromT ? transferable(fromT) : 0
  const parsed = text.trim() === '' ? null : parseCap(text)
  const amount = parsed?.value ?? 0
  const tooMuch = fromT && amount > available
  // Quem já usou tudo aparece primeiro entre os que recebem: é quem mais precisa.
  const receivers = teachers
    .filter((x) => x.user_id !== from)
    .sort(
      (a, b) => Number(Boolean(b.cap_reached)) - Number(Boolean(a.cap_reached)) || teacherUsage(a).remaining - teacherUsage(b).remaining,
    )
  const senders = teachers.filter((x) => transferable(x) > 0 || x.user_id === from)

  const submit = async (e) => {
    e.preventDefault()
    if (busy) return
    if (!fromT) return onError('Escolha de qual professor saem os créditos.')
    if (!toT) return onError('Escolha qual professor recebe os créditos.')
    if (!parsed) return onError('Informe quantos créditos transferir.')
    if (parsed.error) return onError(parsed.error)
    if (amount < 1) return onError('Informe quantos créditos transferir.')
    if (tooMuch) return onError(`${fromT.name || 'O professor'} pode transferir até ${formatCredits(available)} créditos neste mês.`)
    setBusy(true)
    try {
      await transferTeacherCredits({ from, to, credits: amount })
      onDone(
        `${formatCredits(amount)} créditos de ${fromT.name || 'professor'} foram para ${toT.name || 'professor'} até o fim de ${month}.`,
      )
    } catch (err) {
      onError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <form className="aic-transfer" onSubmit={submit} aria-labelledby={`${uid}-title`}>
      <div className="aic-transfer__head">
        <h3 id={`${uid}-title`} className="aic-transfer__title">
          Transferir créditos em {month}
        </h3>
        <button type="button" className="aic-link" onClick={onCancel}>
          Fechar
        </button>
      </div>
      <div className="aic-transfer__fields">
        <label className="ai-panel__field">
          <span>De</span>
          <select
            className="module-input"
            value={from}
            onChange={(e) => {
              setFrom(e.target.value)
              if (e.target.value === to) setTo('')
            }}
          >
            <option value="">Escolha quem tem sobra</option>
            {senders.map((x) => (
              <option key={x.user_id} value={x.user_id}>
                {x.name || 'Professor'} (pode passar {formatCredits(transferable(x))})
              </option>
            ))}
          </select>
        </label>
        <label className="ai-panel__field">
          <span>Para</span>
          <select className="module-input" value={to} onChange={(e) => setTo(e.target.value)}>
            <option value="">Escolha quem recebe</option>
            {receivers.map((x) => (
              <option key={x.user_id} value={x.user_id}>
                {x.name || 'Professor'} ({x.cap_reached ? 'usou tudo' : `restam ${formatCredits(teacherUsage(x).remaining)}`})
              </option>
            ))}
          </select>
        </label>
        <label className="ai-panel__field">
          <span>Quantidade</span>
          <span className="aic-transfer__amount">
            <input
              className="module-input"
              inputMode="numeric"
              aria-label="Créditos a transferir"
              aria-invalid={tooMuch || undefined}
              placeholder="0"
              value={text}
              onChange={(e) => setText(e.target.value.replace(/[^\d.]/g, ''))}
            />
            {fromT && available > 0 && (
              <button type="button" className="aic-link" onClick={() => setText(String(available))}>
                Tudo ({formatCredits(available)})
              </button>
            )}
          </span>
        </label>
      </div>
      {fromT && toT && amount > 0 && !tooMuch ? (
        <>
          <ul className="aic-transfer__preview" aria-live="polite">
            <li>
              <span>{fromT.name || 'Professor'}</span>
              <span>
                restam {formatCredits(teacherUsage(fromT).remaining)} →{' '}
                <strong>{formatCredits(teacherUsage(fromT).remaining - amount)}</strong>
              </span>
            </li>
            <li>
              <span>{toT.name || 'Professor'}</span>
              <span>
                restam {formatCredits(teacherUsage(toT).remaining)} → <strong>{formatCredits(teacherUsage(toT).remaining + amount)}</strong>
              </span>
            </li>
          </ul>
          <p className="ai-credits__muted">Vale só até o fim de {month}. Para mudar todo mês, altere o liberado.</p>
        </>
      ) : (
        <p className={`ai-credits__muted${tooMuch ? ' aic-transfer__error' : ''}`} aria-live="polite">
          {tooMuch
            ? `${fromT.name || 'O professor'} pode transferir até ${formatCredits(available)} créditos (o que ainda não usou).`
            : `Vale só até o fim de ${month}: no mês seguinte cada um volta ao que tem liberado. Para mudar todo mês, altere o liberado.`}
          {data.mode === 'sombra' && ' No piloto ninguém é bloqueado.'}
        </p>
      )}
      <div className="aic-transfer__actions">
        <button type="button" className="btn btn--ghost" onClick={onCancel}>
          Cancelar
        </button>
        <button type="submit" className="btn btn--primary" disabled={busy}>
          {amount > 0 && !tooMuch ? `Transferir ${formatCredits(amount)} créditos` : 'Transferir'}
        </button>
      </div>
    </form>
  )
}

/** Aba "Uso da escola": em que a escola usou e o uso da coordenação. */
function SchoolUsage({ data }) {
  const hasFeatures = data.by_feature?.length > 0
  return (
    <>
      {hasFeatures || data.staff?.length > 0 ? (
        <div className="ai-credits__lists">
          {hasFeatures && (
            <div>
              <h3 className="ai-credits__listtitle">
                Em que a escola usou <span className="ai-credits__unit">créditos</span>
              </h3>
              <ul className="ai-credits__bars">
                {data.by_feature.map((f) => (
                  <li key={f.feature}>
                    <span>{featureName(f.feature)}</span>
                    <span className="ai-credits__barvalue">{formatCredits(f.credits)}</span>
                    <span className="ai-credits__bar" aria-hidden="true">
                      <span
                        style={{
                          width: `${Math.max(2, Math.round((f.credits / data.by_feature[0].credits) * 100))}%`,
                        }}
                      />
                    </span>
                  </li>
                ))}
              </ul>
            </div>
          )}
          {data.staff?.length > 0 && (
            <div>
              <h3 className="ai-credits__listtitle">Coordenação e administração</h3>
              <ul>
                {data.staff.map((u) => (
                  <li key={u.user_id || '-'}>
                    <span>
                      {u.name || 'Usuário removido'} <small className="ai-credits__muted">· {staffRole(u.role)}</small>
                    </span>
                    <span>{formatCredits(u.credits)}</span>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </div>
      ) : (
        <p className="ai-credits__muted">Ninguém usou a IA neste mês ainda.</p>
      )}
      <p className="ai-credits__hint">
        Cada ação de IA consome créditos
        {costExamples(data.credits_per_action) ? `: ${costExamples(data.credits_per_action)}` : ''}. Se a IA falhar, o crédito volta.
        Coordenação e administração não têm limite: o uso delas sai direto da franquia.
      </p>
    </>
  )
}

/** Aba "Transferências": o histórico entre professores. */
function TransferHistory() {
  const [state, setState] = useState({ loading: true, items: [], error: null })
  useEffect(() => {
    const ctrl = new AbortController()
    getTeacherTransfers(ctrl.signal)
      .then((r) => setState({ loading: false, items: r.items ?? [], error: null }))
      .catch((err) => {
        if (err.name !== 'AbortError')
          setState({
            loading: false,
            items: [],
            error: err.userMessage || err.message,
          })
      })
    return () => ctrl.abort()
  }, [])
  if (state.loading) return <p className="ai-credits__muted">Carregando histórico…</p>
  if (state.error)
    return (
      <p className="ai-teachers__notice ai-teachers__notice--error" role="alert">
        {state.error}
      </p>
    )
  if (state.items.length === 0) return <p className="ai-credits__muted">Nenhuma transferência entre professores ainda.</p>
  return (
    <table className="aic-table aic-history">
      <thead>
        <tr>
          <th scope="col">Data</th>
          <th scope="col">De</th>
          <th scope="col">Para</th>
          <th scope="col" className="num">
            Créditos
          </th>
          <th scope="col">Feito por</th>
        </tr>
      </thead>
      <tbody>
        {state.items.map((it, i) => (
          <tr key={`${it.at}-${i}`}>
            <td data-label="Data">
              {new Date(it.at).toLocaleString('pt-BR', {
                day: '2-digit',
                month: '2-digit',
                year: 'numeric',
                hour: '2-digit',
                minute: '2-digit',
              })}
              <span className="aic-who__sub">vale em {monthName(it.period)}</span>
            </td>
            <td data-label="De">{it.from_name || 'Professor removido'}</td>
            <td data-label="Para">{it.to_name || 'Professor removido'}</td>
            <td data-label="Créditos" className="num">
              {formatCredits(it.credits)}
            </td>
            <td data-label="Feito por">{it.by_name || '—'}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}

function capitalize(s = '') {
  return s.charAt(0).toUpperCase() + s.slice(1)
}
