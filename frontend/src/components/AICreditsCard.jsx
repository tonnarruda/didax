import { Fragment, useEffect, useId, useRef, useState } from 'react'

import { getTeacherTransfers, setTeacherCap, setTeacherExtra, transferTeacherCredits } from '../api/credits.js'

import { useAICredits } from '../hooks/useAICredits.jsx'
import {
  capColumn,
  costExamples,
  creditsStatus,
  featureName,
  formatCredits,
  monthName,
  parseCap,
  percentLabel,
  quotaIfReleased,
  staffRole,
  teacherRows,
  teacherUsage,
  transferable,
  usageDelta,
  usagePercent,
  usageTone,
} from '../lib/aiCredits.js'
import { initials } from '../lib/format.js'
import { IconHistory, IconSliders, IconTransfer, IconViewGrid } from './icons/Icons.jsx'
import { Banner } from './ui.jsx'
import './AICreditsCard.css'

/**
 * Cartão "Créditos de IA" em Configurações, para coordenação e administração
 * (SPEC-018 CR-12). Só créditos: nenhum valor em dinheiro.
 */
export default function AICreditsCard() {
  const { data, refresh } = useAICredits()
  useEffect(refresh, [refresh])

  // Professor recebe só {blocked, available}; sem franquia no objeto, não há o que mostrar.
  if (!data || data.allowance === undefined) return null

  return (
    <section className="card module-card ai-credits" aria-labelledby="ai-credits-title">
      <header className="ai-credits__head">
        {/* A aba já se chama "Créditos de IA": o cartão é o resumo do mês. */}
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

const TABS = [
  { key: 'visao', label: 'Visão Geral e Uso', Icon: IconViewGrid },
  { key: 'transferir', label: 'Transferir Cotas', Icon: IconTransfer },
  { key: 'tetos', label: 'Ajustar Limites & Tetos', Icon: IconSliders },
  { key: 'historico', label: 'Histórico de Movimentações', Icon: IconHistory },
]

/**
 * Abas da gestão de créditos: visão geral com a tabela, transferência,
 * ajuste de teto e histórico de transferências.
 */
function CreditsTabs({ data, onChanged }) {
  const [tab, setTab] = useState('visao')
  const [notice, setNotice] = useState(null)
  const [round, setRound] = useState(0) // remonta os formulários das abas depois de salvar
  const tabRefs = useRef({})
  const panelRef = useRef(null)
  // Altura mínima do painel ao trocar de aba: sem ela, ir da visão geral (alta)
  // para uma aba curta encolhe a página e o navegador puxa a rolagem para cima.
  const [minHeight, setMinHeight] = useState(0)
  const uid = useId()
  const total = data.by_teacher?.length ?? 0
  const activeTeachers = (data.by_teacher ?? []).filter((t) => t.active)
  const counts = { visao: total, tetos: activeTeachers.length }
  const done = (text) => {
    setNotice({ tone: 'success', text })
    setRound((r) => r + 1)
    onChanged()
  }
  const fail = (text) => setNotice({ tone: 'error', text })
  const select = (key, focus = false) => {
    if (key !== tab && panelRef.current) setMinHeight(panelRef.current.offsetHeight)
    setTab(key)
    setNotice(null)
    if (focus) tabRefs.current[key]?.focus()
  }
  const onKey = (e) => {
    const i = TABS.findIndex((t) => t.key === tab)
    const moves = {
      ArrowRight: i + 1,
      ArrowLeft: i - 1,
      Home: 0,
      End: TABS.length - 1,
    }
    if (!(e.key in moves)) return
    e.preventDefault()
    select(TABS[(moves[e.key] + TABS.length) % TABS.length].key, true)
  }

  return (
    <div className="ai-tabs">
      <div className="ai-tabs__list" role="tablist" aria-label="Gestão de créditos" onKeyDown={onKey}>
        {TABS.map(({ key, label, Icon }) => {
          const selected = key === tab
          return (
            <button
              key={key}
              ref={(el) => {
                tabRefs.current[key] = el
              }}
              type="button"
              role="tab"
              id={`${uid}-tab-${key}`}
              aria-controls={`${uid}-panel-${key}`}
              aria-selected={selected}
              tabIndex={selected ? 0 : -1}
              className={`ai-tabs__tab${selected ? ' ai-tabs__tab--active' : ''}`}
              onClick={() => select(key)}
            >
              <Icon width={16} height={16} aria-hidden="true" />
              {label}
              {counts[key] !== undefined && <span className="ai-tabs__count">{counts[key]}</span>}
            </button>
          )
        })}
      </div>

      <div
        ref={panelRef}
        className="ai-tabs__panel"
        role="tabpanel"
        id={`${uid}-panel-${tab}`}
        aria-labelledby={`${uid}-tab-${tab}`}
        style={minHeight ? { minHeight } : undefined}
      >
        {notice && (
          <div className="ai-tabs__notice">
            <Banner tone={notice.tone} onClose={() => setNotice(null)}>
              {notice.text}
            </Banner>
          </div>
        )}
        {tab === 'visao' && <Overview data={data} />}
        {tab === 'transferir' &&
          (activeTeachers.length > 1 ? (
            <div className="ai-tabs__form">
              <TransferForm key={round} formId={`${uid}-transfer`} teachers={activeTeachers} data={data} onDone={done} onError={fail} />
              <div className="ai-teachers__capactions">
                <button type="submit" form={`${uid}-transfer`} className="btn btn--primary">
                  Confirmar transferência
                </button>
              </div>
            </div>
          ) : (
            <p className="ai-credits__muted">É preciso ter pelo menos dois professores ativos para transferir cota.</p>
          ))}
        {tab === 'tetos' && (
          <div className="ai-tabs__form">
            <TeacherCapPicker key={round} formId={`${uid}-cap`} teachers={activeTeachers} data={data} onDone={done} onError={fail} />
          </div>
        )}
        {tab === 'historico' && <TransferHistory key={round} />}
      </div>
    </div>
  )
}

/** Aba "Visão Geral e Uso": tabela de professores e o uso da escola por funcionalidade. */
function Overview({ data }) {
  return (
    <>
      <TeachersTable data={data} />
      <div className="ai-credits__lists">
        {data.by_feature?.length > 0 && (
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
      <p className="ai-credits__hint">
        Cada ação de IA consome créditos
        {costExamples(data.credits_per_action) ? `: ${costExamples(data.credits_per_action)}` : ''}. Se a IA falhar, o crédito volta.
      </p>
    </>
  )
}

/** Aba "Histórico de Movimentações": as transferências entre professores. */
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
    <table className="ai-teachers__table ai-history">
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
              <span className="ai-teachers__capnotes">vale em {monthName(it.period)}</span>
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

/** Três números do mês: cota por professor, consumo da franquia e quem não usou. */
function Kpis({ data }) {
  const teachers = data.active_teachers ?? 0
  const percent = usagePercent(data.used, data.allowance)
  const left = Math.max((data.allowance ?? 0) - (data.used ?? 0), 0)
  const packages = data.packages_available ?? 0
  const { unused } = teacherRows(data)
  const month = monthName(data.period).split(' de ')[0]
  const monthLabel = month.charAt(0).toUpperCase() + month.slice(1)

  return (
    <div className="ai-kpis">
      <div className="ai-kpi">
        <span className="ai-kpi__label">Cota automática</span>
        <span className="ai-kpi__value">{formatCredits(data.quota ?? 0)} créditos / prof.</span>
        <span className="ai-kpi__sub">
          Franquia: {formatCredits(data.allowance)} créditos entre {teachers} {teachers === 1 ? 'professor' : 'professores'}
        </span>
      </div>
      <div className="ai-kpi">
        <span className="ai-kpi__label">Consumo total ({monthLabel})</span>
        <span className="ai-kpi__value">
          {formatCredits(data.used)} / {formatCredits(data.allowance)} créditos
        </span>
        <div
          className={`ai-credits__meter ai-credits__meter--${usageTone(percent)}`}
          role="meter"
          aria-label="Uso da franquia do mês"
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={percent ?? 0}
        >
          <span style={{ width: `${percent ?? 0}%` }} />
        </div>
        <span className="ai-kpi__sub ai-kpi__split">
          <span>{data.allowance ? `${percentLabel(data.used, data.allowance)} usado` : 'sem franquia contratada'}</span>
          <span>{formatCredits(left)} disponíveis</span>
        </span>
        {packages > 0 && <span className="ai-kpi__sub">+ {formatCredits(packages)} em pacotes extras</span>}
      </div>
      <div className="ai-kpi">
        <span className="ai-kpi__label">Professores sem uso</span>
        <span className="ai-kpi__value">
          {unused} {unused === 1 ? 'professor' : 'professores'}
        </span>
        <span className="ai-kpi__sub">Ainda não utilizaram IA este mês</span>
      </div>
    </div>
  )
}

/**
 * Uso por professor (CR-11): busca, filtros e a tabela, com o detalhe por
 * funcionalidade ao abrir a linha.
 */
function TeachersTable({ data }) {
  const [filter, setFilter] = useState('todos')
  const [query, setQuery] = useState('')
  const [open, setOpen] = useState(null)
  const { rows, total, unused, custom } = teacherRows(data, filter, query)
  if (!total) return null
  const month = monthName(data.period).split(' de ')[0]
  const prevMonth = monthName(data.prev_period).split(' de ')[0]

  return (
    <div className="ai-teachers">
      <div className="ai-teachers__toolbar">
        <div className="ai-teachers__search">
          <input
            type="search"
            className="module-input"
            placeholder="Buscar professor…"
            aria-label="Buscar professor"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
        </div>
        <div className="ai-teachers__filter" role="group" aria-label="Filtrar professores">
          <button type="button" aria-pressed={filter === 'todos'} onClick={() => setFilter('todos')}>
            Todos ({total})
          </button>
          <button type="button" aria-pressed={filter === 'sem-uso'} onClick={() => setFilter('sem-uso')}>
            Não usaram ({unused})
          </button>
          <button type="button" aria-pressed={filter === 'customizadas'} onClick={() => setFilter('customizadas')}>
            Cotas customizadas ({custom})
          </button>
        </div>
      </div>

      <details className="ai-teachers__how">
        <summary>Como funciona a cota</summary>
        <ul>
          <li>A franquia do mês é dividida igualmente entre os professores, arredondando para baixo.</li>
          <li>
            Professor novo entra <strong>sem cota</strong>, para não reduzir a de quem já está. Na aba “Ajustar Limites & Tetos”, inclua-o
            na divisão (a cota de todos é recalculada) ou dê crédito extra dos pacotes.
          </li>
          <li>Na mesma aba, tire o professor da divisão ou libere crédito extra para o mês.</li>
          <li>
            Na aba “Transferir Cotas”, passe a sobra da cota de um professor para outro. Vale só até o fim do mês e não muda o limite de
            ninguém.
          </li>
          {data.mode === 'sombra' && <li>No piloto a cota só registra o uso; o limite menor bloqueia.</li>}
        </ul>
      </details>

      {rows.length === 0 ? (
        <p className="ai-credits__muted">
          {query
            ? 'Nenhum professor com esse nome.'
            : filter === 'sem-uso'
              ? 'Todos os professores usaram a IA neste mês.'
              : 'Nenhum professor com cota customizada.'}
        </p>
      ) : (
        <table className="ai-teachers__table">
          <thead>
            <tr>
              <th scope="col">Professor</th>
              <th scope="col">Uso em {month}</th>
              <th scope="col">Teto / Limite</th>
              <th scope="col" className="num">
                No mês anterior ({prevMonth})
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.map((t) => {
              const delta = usageDelta(t.credits, t.prev_credits)
              const usage = teacherUsage(t)
              const cap = capColumn(t)
              const expanded = open === t.user_id
              const canExpand = t.by_feature?.length > 0
              const pending = t.active && t.cap_source === 'aguardando'
              const name = t.name || 'Professor'
              return (
                <Fragment key={t.user_id}>
                  <tr className={t.credits ? '' : 'ai-teachers__row--idle'}>
                    <th scope="row" data-label="Professor">
                      <div className="ai-teachers__who">
                        <span className="ai-teachers__avatar" aria-hidden="true">
                          {initials(name) || '?'}
                        </span>
                        <div className="ai-teachers__whotext">
                          <div>
                            {canExpand ? (
                              <button
                                type="button"
                                className="ai-teachers__toggle"
                                aria-expanded={expanded}
                                aria-controls={`ai-t-${t.user_id}`}
                                title="Ver em que usou"
                                onClick={() => setOpen(expanded ? null : t.user_id)}
                              >
                                {name}
                                <span className="ai-teachers__chevron" aria-hidden="true">
                                  {expanded ? '▾' : '▸'}
                                </span>
                              </button>
                            ) : (
                              <span className="ai-teachers__name">{name}</span>
                            )}
                            {!t.active && <span className="ai-teachers__tag">desativado</span>}
                            {t.cap_reached && !pending && <span className="ai-teachers__tag ai-teachers__tag--cap">no teto</span>}
                          </div>
                          {t.subjects?.length > 0 && <span className="ai-teachers__subjects">{t.subjects.join(' · ')}</span>}
                        </div>
                      </div>
                    </th>
                    <td data-label={`Uso em ${month}`} className="ai-teachers__usagecell">
                      {usage.noQuota ? (
                        <span className="ai-usage__none">
                          {usage.used ? `${formatCredits(usage.used)} usados · ` : ''}
                          sem cota até liberar
                        </span>
                      ) : (
                        <div className={`ai-usage ai-usage--${usage.tone}`}>
                          <span className="ai-usage__nums">
                            <strong>{formatCredits(usage.used)}</strong> / {formatCredits(usage.total)} créditos usados (
                            {percentLabel(usage.used, usage.total)})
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
                          <span className="ai-usage__caption">{formatCredits(Math.max(usage.total - usage.used, 0))} restantes</span>
                        </div>
                      )}
                    </td>
                    <td data-label="Teto / Limite" className="ai-teachers__capcell">
                      <span className={pending ? 'ai-teachers__tag ai-teachers__tag--pending' : 'ai-teachers__caplabel'}>{cap.label}</span>
                      {cap.notes.length > 0 && <span className="ai-teachers__capnotes">{cap.notes.join(' · ')}</span>}
                    </td>
                    <td className="num ai-teachers__prev" data-label={`Em ${prevMonth}`}>
                      <span>{formatCredits(t.prev_credits)} créditos</span>
                      {delta.label && <span className={`ai-teachers__delta ai-teachers__delta--${delta.tone}`}>{delta.label}</span>}
                    </td>
                  </tr>
                  {expanded && (
                    <tr id={`ai-t-${t.user_id}`} className="ai-teachers__detail">
                      <td colSpan={4}>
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
            })}
          </tbody>
        </table>
      )}
    </div>
  )
}

/**
 * Transferência de cota entre professores, só no mês (CR-19): de quem, para
 * quem e quanto. Sai da cota que quem envia ainda não usou. O botão de
 * enviar fica com quem usa o formulário (modal ou aba), ligado por formId.
 */
function TransferForm({ formId, teachers, data, onDone, onError }) {
  const [from, setFrom] = useState('')
  const [to, setTo] = useState('')
  const [amountText, setAmountText] = useState('')
  const [busy, setBusy] = useState(false)
  const fromTeacher = teachers.find((x) => x.user_id === from)
  const available = fromTeacher ? transferable(fromTeacher) : 0
  const month = monthName(data.period).split(' de ')[0]

  const submit = async (e) => {
    e.preventDefault()
    if (busy) return
    if (!from) return onError('Escolha de qual professor sai a transferência.')
    if (!to) return onError('Escolha para qual professor transferir.')
    const parsed = parseCap(amountText)
    if (parsed.error) return onError(parsed.error)
    if (parsed.value < 1) return onError('Informe quantos créditos transferir.')
    if (parsed.value > available)
      return onError(`${fromTeacher.name || 'O professor'} pode transferir até ${formatCredits(available)} créditos neste mês.`)
    const toName = teachers.find((x) => x.user_id === to)?.name || 'o professor'
    setBusy(true)
    try {
      await transferTeacherCredits({ from, to, credits: parsed.value })
      onDone(`${formatCredits(parsed.value)} créditos de ${fromTeacher.name || 'professor'} foram para ${toName} até o fim de ${month}.`)
    } catch (err) {
      onError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <form id={formId} className="ai-modal" onSubmit={submit}>
      <p className="ai-panel__text">
        Passe a sobra da cota de um professor para outro. Vale só até o fim de {month} e não muda o limite de ninguém.
      </p>
      <div className="ai-transfer__fields">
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
            <option value="">Selecione professor</option>
            {teachers.map((x) => (
              <option key={x.user_id} value={x.user_id}>
                {x.name || 'Professor'} (sobra {formatCredits(transferable(x))})
              </option>
            ))}
          </select>
        </label>
        <label className="ai-panel__field">
          <span>Para</span>
          <select className="module-input" value={to} onChange={(e) => setTo(e.target.value)}>
            <option value="">Selecione professor</option>
            {teachers
              .filter((x) => x.user_id !== from)
              .map((x) => (
                <option key={x.user_id} value={x.user_id}>
                  {x.name || 'Professor'}
                </option>
              ))}
          </select>
        </label>
        <label className="ai-panel__field">
          <span>Quantidade</span>
          <span className="ai-panel__amount">
            <input
              className="module-input"
              inputMode="numeric"
              aria-label="Créditos a transferir"
              placeholder="0"
              value={amountText}
              onChange={(e) => setAmountText(e.target.value.replace(/[^\d.]/g, ''))}
            />
            <span className="ai-panel__unit">créditos</span>
          </span>
        </label>
      </div>
      {fromTeacher && (
        <p className="ai-credits__muted">
          {fromTeacher.name || 'O professor'} pode transferir até {formatCredits(available)} créditos (a cota que ainda não usou).
          {data.mode === 'sombra' && ' No piloto a cota só registra o uso: a transferência só bloqueia quem tem limite personalizado.'}
        </p>
      )}
    </form>
  )
}

/**
 * Escolha do professor e ajuste do teto dele (CR-18): cota automática, fora
 * da divisão ou limite personalizado, mais crédito extra do mês.
 */
function TeacherCapPicker({ teachers, data, onDone, onError }) {
  const uid = useId()
  const [userId, setUserId] = useState('')
  const [busy, setBusy] = useState(false)
  const teacher = teachers.find((x) => x.user_id === userId)

  return (
    <div className="ai-modal">
      <label className="ai-panel__field">
        <span>Professor</span>
        <select className="module-input" value={userId} onChange={(e) => setUserId(e.target.value)}>
          <option value="">Selecione professor</option>
          {teachers.map((x) => (
            <option key={x.user_id} value={x.user_id}>
              {x.name || 'Professor'}
            </option>
          ))}
        </select>
      </label>
      {teacher ? (
        <TeacherCapForm
          key={teacher.user_id}
          formId={`${uid}-form`}
          teacher={teacher}
          data={data}
          setBusy={setBusy}
          onSaved={onDone}
          onError={onError}
        />
      ) : (
        <p className="ai-credits__muted">Escolha um professor para ajustar o teto mensal e o crédito extra.</p>
      )}
      <div className="ai-teachers__capactions">
        <button type="submit" form={`${uid}-form`} className="btn btn--primary" disabled={busy || !teacher}>
          Salvar alterações
        </button>
      </div>
    </div>
  )
}

/** Seções A (teto mensal) e B (crédito extra do mês) de um professor. */
function TeacherCapForm({ formId, teacher, data, setBusy, onSaved, onError }) {
  const uid = useId()
  const quota = data.quota ?? 0
  const packagesAvailable = data.packages_available ?? 0
  const pending = teacher.cap_source === 'aguardando'
  const initialMode = pending ? 'aguardando' : teacher.cap_source === 'individual' ? 'valor' : 'automatico'
  // Quem ainda não divide a franquia entra nela: a cota passa a ser a redividida.
  const newQuota = pending ? quotaIfReleased(data.allowance, data.active_teachers) : quota
  const [mode, setMode] = useState(initialMode)
  const [extraText, setExtraText] = useState(teacher.extra ? String(teacher.extra) : '')
  const [askPackage, setAskPackage] = useState(false)
  const name = teacher.name || 'o professor'
  const canExtra = packagesAvailable > 0 || teacher.extra > 0

  const submit = async (e) => {
    e.preventDefault()
    // 'valor' só aparece para quem já tinha limite e não mudou de opção: fica o mesmo.
    const cap = mode === 'valor' ? teacher.cap : 0
    let extra = 0
    if (extraText.trim() !== '') {
      const parsed = parseCap(extraText)
      if (parsed.error) return onError(parsed.error)
      extra = parsed.value
    }
    const capChanged = mode !== initialMode || (mode === 'valor' && cap !== teacher.cap)
    const extraChanged = extra !== (teacher.extra || 0)
    if (!capChanged && !extraChanged) return onError('Nada mudou no teto de ' + name + '.')
    setBusy(true)
    try {
      if (capChanged) await setTeacherCap(teacher.user_id, { mode, cap })
      if (extraChanged) await setTeacherExtra(teacher.user_id, extra)
      if (mode === 'aguardando') {
        onSaved(
          `${name} está fora da divisão da franquia${extra ? `, com ${formatCredits(extra)} de crédito extra neste mês` : ', sem cota'}.`,
        )
      } else {
        const base = mode === 'valor' ? `limite de ${formatCredits(cap)}` : `a cota de ${formatCredits(newQuota)}`
        onSaved(`${name} agora tem ${base} créditos por mês${extra ? ` + ${formatCredits(extra)} de crédito extra neste mês` : ''}.`)
      }
    } catch (err) {
      onError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <form id={formId} className="ai-panel" onSubmit={submit} aria-label={`Créditos de ${name}`}>
      <div className="ai-panel__grid">
        <fieldset className="ai-panel__section">
          <legend className="ai-panel__title">
            <span className="ai-panel__step" aria-hidden="true">
              A
            </span>
            Configuração do Teto Mensal
          </legend>
          <label className="module-check">
            <input type="radio" name={`${uid}-mode`} checked={mode === 'automatico'} onChange={() => setMode('automatico')} />
            Cota automática padrão ({formatCredits(newQuota)} créditos)
          </label>
          <label className="module-check">
            <input type="radio" name={`${uid}-mode`} checked={mode === 'aguardando'} onChange={() => setMode('aguardando')} />
            Fora da divisão (sem cota, só crédito extra)
          </label>
          {/* Limite personalizado saiu da tela; quem já tem um continua com ele até mudar de opção. */}
          {initialMode === 'valor' && mode === 'valor' && (
            <p className="ai-credits__muted" role="note">
              {name} tem hoje um limite personalizado de {formatCredits(teacher.cap)} créditos por mês. Ele continua valendo; escolha a cota
              automática para removê-lo.
            </p>
          )}
          {pending && mode !== 'aguardando' && newQuota < quota && (
            <p className="ai-credits__muted" role="note">
              Ao liberar {name}, a franquia passa a ser dividida por {(data.active_teachers ?? 0) + 1} e a cota de todos cai de{' '}
              {formatCredits(quota)} para {formatCredits(newQuota)} créditos.
            </p>
          )}
          {!pending && mode === 'aguardando' && (
            <p className="ai-credits__muted" role="note">
              {name} sai da divisão: fica sem cota, e a dos outros professores é recalculada para cima.
            </p>
          )}
        </fieldset>

        <fieldset className="ai-panel__section">
          <legend className="ai-panel__title">
            <span className="ai-panel__step" aria-hidden="true">
              B
            </span>
            Crédito Extra neste mês
          </legend>
          <p className="ai-panel__text">Deseja liberar créditos adicionais para {name}?</p>
          {canExtra ? (
            <>
              <label className="module-check ai-teachers__capvalue">
                Mais
                <input
                  className="module-input"
                  inputMode="numeric"
                  aria-label="Crédito extra neste mês"
                  placeholder="0"
                  value={extraText}
                  onChange={(e) => setExtraText(e.target.value.replace(/[^\d.]/g, ''))}
                />
                créditos
              </label>
              <p className="ai-credits__muted">
                Sai dos pacotes extras da escola ({formatCredits(packagesAvailable)} disponíveis), não da cota dos outros professores. Vale
                até o fim do mês; deixe 0 para remover.
              </p>
            </>
          ) : (
            <div className="ai-panel__inline">
              <span className="ai-panel__text">A escola não possui pacote extra ativo.</span>
              <button type="button" className="ai-teachers__edit" aria-expanded={askPackage} onClick={() => setAskPackage(!askPackage)}>
                Pedir pacote à Didax
              </button>
              {askPackage && (
                <p className="ai-credits__muted" role="note">
                  Fale com o atendimento do Didax para contratar um pacote: P (500), M (1.500) ou G (5.000) créditos, válidos por 12 meses.
                </p>
              )}
            </div>
          )}
        </fieldset>
      </div>
      <p className="ai-credits__muted">
        Já usou {formatCredits(teacher.credits)} créditos este mês. Se o novo teto for menor, a IA dele para na hora.
      </p>
    </form>
  )
}
