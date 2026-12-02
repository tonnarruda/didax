import { Fragment, useEffect, useId, useState } from 'react'

import { setTeacherCap, setTeacherExtra, transferTeacherCredits } from '../api/credits.js'

import { useAICredits } from '../hooks/useAICredits.jsx'
import {
  capChip,
  costExamples,
  creditsStatus,
  featureName,
  formatCredits,
  monthName,
  parseCap,
  quotaIfReleased,
  staffRole,
  teacherRows,
  teacherUsage,
  transferable,
  usageDelta,
  usagePercent,
  usageTone,
} from '../lib/aiCredits.js'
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
  const percent = usagePercent(data.used, data.allowance)
  const tone = usageTone(percent)
  const extra = (data.grants ?? []).reduce((sum, g) => sum + g.remaining, 0)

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

      <div className="ai-credits__numbers">
        <div>
          <span className="ai-credits__label">Franquia usada</span>
          <span className="ai-credits__value">
            {formatCredits(data.used)} <small>de {formatCredits(data.allowance)}</small>
          </span>
          <div
            className={`ai-credits__meter ai-credits__meter--${tone}`}
            role="meter"
            aria-label="Uso da franquia do mês"
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={percent ?? 0}
          >
            <span style={{ width: `${percent ?? 0}%` }} />
          </div>
          <span className="ai-credits__sub">
            {data.allowance ? 'franquia mensal contratada pela escola' : 'escola sem franquia contratada'}
          </span>
        </div>
        <div>
          <span className="ai-credits__label">Créditos extras</span>
          <span className="ai-credits__value">{formatCredits(extra)}</span>
          <span className="ai-credits__sub">
            {data.grants?.length
              ? `válidos até ${new Date(data.grants[0].expires_at + 'T12:00:00').toLocaleDateString('pt-BR')}`
              : 'nenhum pacote ativo'}
          </span>
        </div>
        <div>
          <span className="ai-credits__label">Disponível agora</span>
          <span className="ai-credits__value">{formatCredits(data.available)}</span>
        </div>
      </div>

      <TeachersTable data={data} onChanged={refresh} />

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
                    <span style={{ width: `${Math.max(2, Math.round((f.credits / data.by_feature[0].credits) * 100))}%` }} />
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
        Cada ação de IA consome créditos{costExamples(data.credits_per_action) ? `: ${costExamples(data.credits_per_action)}` : ''}. Se a
        IA falhar, o crédito volta.
      </p>
    </section>
  )
}

/**
 * Uso por professor (CR-11): todos os professores, inclusive quem não usou a
 * IA, com o mês anterior e o detalhe por funcionalidade ao abrir a linha.
 */
function TeachersTable({ data, onChanged }) {
  const [filter, setFilter] = useState('todos')
  const [open, setOpen] = useState(null)
  const [editing, setEditing] = useState(null)
  const [notice, setNotice] = useState(null)
  const { rows, total, unused } = teacherRows(data, filter)
  const activeTeachers = (data.by_teacher ?? []).filter((t) => t.active)
  if (!total) return null
  const prevLabel = monthName(data.prev_period).split(' de ')[0]

  return (
    <div className="ai-teachers">
      <div className="ai-teachers__head">
        <h3 className="ai-credits__listtitle">Uso por professor</h3>
        <div className="ai-teachers__filter" role="group" aria-label="Filtrar professores">
          <button type="button" aria-pressed={filter === 'todos'} onClick={() => setFilter('todos')}>
            Todos ({total})
          </button>
          <button type="button" aria-pressed={filter === 'sem-uso'} onClick={() => setFilter('sem-uso')}>
            Não usaram ({unused})
          </button>
        </div>
      </div>
      <QuotaInfo data={data} />
      {notice && (
        <p className={`ai-teachers__notice ai-teachers__notice--${notice.tone}`} role={notice.tone === 'error' ? 'alert' : 'status'}>
          {notice.text}
        </p>
      )}
      {rows.length === 0 ? (
        <p className="ai-credits__muted">Todos os professores usaram a IA neste mês.</p>
      ) : (
        <table className="ai-teachers__table">
          <thead>
            <tr>
              <th scope="col">Professor</th>
              <th scope="col">Uso em {monthName(data.period).split(' de ')[0]}</th>
              <th scope="col" className="num">
                Em {prevLabel}
              </th>
              <th scope="col">
                <span className="ai-teachers__sr">Ajustar</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.map((t) => {
              const delta = usageDelta(t.credits, t.prev_credits)
              const usage = teacherUsage(t)
              const expanded = open === t.user_id
              const canExpand = t.by_feature?.length > 0
              const pending = t.active && t.cap_source === 'aguardando'
              return (
                <Fragment key={t.user_id}>
                  <tr className={t.credits ? '' : 'ai-teachers__row--idle'}>
                    <th scope="row" data-label="Professor">
                      {canExpand ? (
                        <button
                          type="button"
                          className="ai-teachers__toggle"
                          aria-expanded={expanded}
                          aria-controls={`ai-t-${t.user_id}`}
                          title="Ver em que usou"
                          onClick={() => setOpen(expanded ? null : t.user_id)}
                        >
                          <span className="ai-teachers__chevron" aria-hidden="true">
                            {expanded ? '▾' : '▸'}
                          </span>
                          {t.name || 'Professor'}
                        </button>
                      ) : (
                        <span className="ai-teachers__name">{t.name || 'Professor'}</span>
                      )}
                      {!t.active && <span className="ai-teachers__tag">desativado</span>}
                      {pending && <span className="ai-teachers__tag ai-teachers__tag--pending">aguardando liberação</span>}
                      {t.cap_reached && !pending && <span className="ai-teachers__tag ai-teachers__tag--cap">no teto</span>}
                    </th>
                    <td data-label="Uso no mês" className="ai-teachers__usagecell">
                      {usage.noQuota ? (
                        <span className="ai-usage__none">
                          {usage.used ? `${formatCredits(usage.used)} usados · ` : ''}sem cota até liberar
                        </span>
                      ) : (
                        <div className={`ai-usage ai-usage--${usage.tone}`}>
                          <span className="ai-usage__nums">
                            <strong>{formatCredits(usage.used)}</strong> de {formatCredits(usage.total)}
                          </span>
                          <span
                            className="ai-usage__bar"
                            role="meter"
                            aria-label={`Uso de ${t.name || 'professor'} no mês`}
                            aria-valuemin={0}
                            aria-valuemax={100}
                            aria-valuenow={usage.percent ?? 0}
                          >
                            <span style={{ width: `${usage.percent ?? 0}%` }} />
                          </span>
                          <span className="ai-usage__caption">{usage.caption}</span>
                        </div>
                      )}
                    </td>
                    <td className="num ai-teachers__prev" data-label={`Em ${prevLabel}`}>
                      <span>{formatCredits(t.prev_credits)}</span>
                      {delta.label && <span className={`ai-teachers__delta ai-teachers__delta--${delta.tone}`}>{delta.label}</span>}
                    </td>
                    <td className="ai-teachers__actions">
                      {t.active && (
                        <div className="ai-teachers__actionrow">
                          <span className={`ai-teachers__chip ai-teachers__chip--${t.cap_source || 'automatico'}`}>{capChip(t)}</span>
                          <button
                            type="button"
                            className={`ai-teachers__edit${pending ? ' ai-teachers__edit--primary' : ''}`}
                            aria-label={`${pending ? 'Liberar' : 'Ajustar'} cota de ${t.name || 'professor'}`}
                            aria-expanded={editing === t.user_id}
                            onClick={() => setEditing(editing === t.user_id ? null : t.user_id)}
                          >
                            {pending ? 'Liberar' : 'Ajustar Cota'}
                          </button>
                        </div>
                      )}
                    </td>
                  </tr>
                  {editing === t.user_id && (
                    <tr className="ai-teachers__detail">
                      <td colSpan={4}>
                        <TeacherCapForm
                          teacher={t}
                          teachers={activeTeachers}
                          mode={data.mode}
                          period={data.period}
                          quota={data.quota}
                          allowance={data.allowance}
                          splitCount={data.active_teachers}
                          packagesAvailable={data.packages_available}
                          onCancel={() => setEditing(null)}
                          onSaved={(msg) => {
                            setEditing(null)
                            setNotice({ tone: 'ok', text: msg })
                            onChanged()
                          }}
                          onTransferred={(msg) => {
                            setNotice({ tone: 'ok', text: msg })
                            onChanged()
                          }}
                          onError={(text) => setNotice({ tone: 'error', text })}
                        />
                      </td>
                    </tr>
                  )}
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
 * Cota automática (CR-18) numa linha; como funciona fica num "saiba mais"
 * fechado, para não empurrar a tabela para baixo a cada visita.
 */
function QuotaInfo({ data }) {
  const teachers = data.active_teachers ?? 0
  return (
    <div className="ai-teachers__default">
      <p className="ai-teachers__quota">
        <span className="ai-teachers__quota-label">Cota automática</span>
        <strong>{formatCredits(data.quota ?? 0)} créditos por professor</strong>
        <span className="ai-credits__muted">
          franquia de {formatCredits(data.allowance)} ÷ {teachers} {teachers === 1 ? 'professor' : 'professores'}
        </span>
      </p>
      <details className="ai-teachers__how">
        <summary>Como funciona a cota</summary>
        <ul>
          <li>A franquia do mês é dividida igualmente entre os professores, arredondando para baixo.</li>
          <li>
            Professor novo entra <strong>sem cota</strong>, para não reduzir a de quem já está. Em “Liberar”, inclua-o na divisão (a cota
            de todos é recalculada) ou dê crédito extra dos pacotes.
          </li>
          <li>Em “Ajustar Cota”, defina um limite menor que a cota ou libere crédito extra para o mês.</li>
          <li>
            Também em “Ajustar Cota”, transfira a sobra da cota de um professor para outro. Vale só até o fim do mês e não muda o limite
            de ninguém.
          </li>
          {data.mode === 'sombra' && <li>No piloto a cota só registra o uso; o limite menor bloqueia.</li>}
        </ul>
      </details>
    </div>
  )
}

/**
 * Painel do professor: (A) teto mensal, (B) crédito extra do mês e (C)
 * transferência rápida de cota entre professores, só no mês (CR-18, CR-19).
 * A e B salvam juntos; C é uma ação à parte, confirmada no próprio botão.
 */
function TeacherCapForm({
  teacher,
  teachers = [],
  mode: schoolMode,
  period,
  quota = 0,
  allowance = 0,
  splitCount = 0,
  packagesAvailable = 0,
  onCancel,
  onSaved,
  onTransferred,
  onError,
}) {
  const uid = useId()
  const pending = teacher.cap_source === 'aguardando'
  const initialMode = pending ? 'aguardando' : teacher.cap_source === 'individual' ? 'valor' : 'automatico'
  // Quem ainda não divide a franquia entra nela: a cota passa a ser a redividida.
  const newQuota = pending ? quotaIfReleased(allowance, splitCount) : quota
  const [mode, setMode] = useState(initialMode)
  const [text, setText] = useState(teacher.cap_source === 'individual' ? String(teacher.cap) : '')
  const [extraText, setExtraText] = useState(teacher.extra ? String(teacher.extra) : '')
  const [askPackage, setAskPackage] = useState(false)
  const [busy, setBusy] = useState(false)
  const name = teacher.name || 'o professor'
  const canExtra = packagesAvailable > 0 || teacher.extra > 0

  // Transferência (C): de quem, para quem, quanto.
  const [from, setFrom] = useState(teacher.user_id)
  const [to, setTo] = useState('')
  const [amountText, setAmountText] = useState('')
  const fromTeacher = teachers.find((x) => x.user_id === from) ?? teacher
  const available = transferable(fromTeacher)
  const month = monthName(period).split(' de ')[0]

  const submit = async (e) => {
    e.preventDefault()
    let cap = 0
    if (mode === 'valor') {
      const parsed = parseCap(text)
      if (parsed.error) return onError(parsed.error)
      if (parsed.value > newQuota) return onError(`O limite vai até a cota de ${formatCredits(newQuota)} créditos. Para dar mais, libere crédito extra ou transfira de outro professor.`)
      cap = parsed.value
    }
    let extra = 0
    if (extraText.trim() !== '') {
      const parsed = parseCap(extraText)
      if (parsed.error) return onError(parsed.error)
      extra = parsed.value
    }
    const capChanged = mode !== initialMode || (mode === 'valor' && cap !== teacher.cap)
    const extraChanged = extra !== (teacher.extra || 0)
    if (!capChanged && !extraChanged) return onCancel()
    setBusy(true)
    try {
      if (capChanged) await setTeacherCap(teacher.user_id, { mode, cap })
      if (extraChanged) await setTeacherExtra(teacher.user_id, extra)
      if (mode === 'aguardando') {
        onSaved(`${name} está fora da divisão da franquia${extra ? `, com ${formatCredits(extra)} de crédito extra neste mês` : ', sem cota'}.`)
      } else {
        const base = mode === 'valor' ? `limite de ${formatCredits(cap)}` : `a cota de ${formatCredits(newQuota)}`
        onSaved(`${name} agora tem ${base} créditos por mês${extra ? ` + ${formatCredits(extra)} de crédito extra neste mês` : ''}.`)
      }
    } catch (err) {
      onError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  const transfer = async () => {
    if (!to) return onError('Escolha para qual professor transferir.')
    const parsed = parseCap(amountText)
    if (parsed.error) return onError(parsed.error)
    if (parsed.value < 1) return onError('Informe quantos créditos transferir.')
    if (parsed.value > available) {
      return onError(`${fromTeacher.name || 'O professor'} pode transferir até ${formatCredits(available)} créditos neste mês.`)
    }
    const toName = teachers.find((x) => x.user_id === to)?.name || 'o professor'
    setBusy(true)
    try {
      await transferTeacherCredits({ from, to, credits: parsed.value })
      setAmountText('')
      onTransferred(`${formatCredits(parsed.value)} créditos de ${fromTeacher.name || 'professor'} foram para ${toName} até o fim de ${month}.`)
    } catch (err) {
      onError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="ai-panel" onSubmit={submit} aria-label={`Créditos de ${name}`}>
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
          <label className="module-check ai-teachers__capvalue">
            <input type="radio" name={`${uid}-mode`} checked={mode === 'valor'} onChange={() => setMode('valor')} />
            Limite personalizado:
            <input
              className="module-input"
              inputMode="numeric"
              aria-label="Limite em créditos por mês"
              placeholder={String(newQuota)}
              value={text}
              onFocus={() => setMode('valor')}
              onChange={(e) => setText(e.target.value.replace(/[^\d.]/g, ''))}
            />
            créditos/mês (máx. {formatCredits(newQuota)})
          </label>
          {pending && mode !== 'aguardando' && newQuota < quota && (
            <p className="ai-credits__muted" role="note">
              Ao liberar {name}, a franquia passa a ser dividida por {splitCount + 1} e a cota de todos cai de {formatCredits(quota)} para{' '}
              {formatCredits(newQuota)} créditos.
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
                Sai dos pacotes extras da escola ({formatCredits(packagesAvailable)} disponíveis), não da cota dos outros professores. Vale até o
                fim do mês; deixe 0 para remover.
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

      {teachers.length > 1 && (
        <fieldset className="ai-panel__section ai-panel__section--wide">
          <legend className="ai-panel__title">
            <span className="ai-panel__step" aria-hidden="true">
              C
            </span>
            Transferência Rápida de Cotas
          </legend>
          <div className="ai-panel__transfer">
            <label className="ai-panel__field">
              <span>Transferir de</span>
              <select
                className="module-input"
                value={from}
                onChange={(e) => {
                  setFrom(e.target.value)
                  if (e.target.value === to) setTo('')
                }}
              >
                {teachers.map((x) => (
                  <option key={x.user_id} value={x.user_id}>
                    {x.name || 'Professor'}
                  </option>
                ))}
              </select>
            </label>
            <span className="ai-panel__arrow" aria-hidden="true">
              →
            </span>
            <label className="ai-panel__field">
              <span>Transferir para</span>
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
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') {
                      e.preventDefault()
                      transfer()
                    }
                  }}
                />
                <span className="ai-panel__unit">créditos</span>
              </span>
            </label>
            <button type="button" className="ai-teachers__edit ai-panel__confirm" disabled={busy} onClick={transfer}>
              Confirmar Transferência
            </button>
          </div>
          <p className="ai-credits__muted">
            {fromTeacher.name || 'O professor'} pode transferir até {formatCredits(available)} créditos (a cota que ainda não usou). Vale só
            até o fim de {month} e não muda o limite de ninguém.
            {schoolMode === 'sombra' && ' No piloto a cota só registra o uso: a transferência só bloqueia quem tem limite personalizado.'}
          </p>
        </fieldset>
      )}

      <p className="ai-credits__muted">Já usou {formatCredits(teacher.credits)} créditos este mês. Se o novo teto for menor, a IA dele para na hora.</p>
      <div className="ai-teachers__capactions">
        <button type="submit" className="btn btn--primary" disabled={busy}>
          Salvar Alterações
        </button>
        <button type="button" className="btn btn--ghost" disabled={busy} onClick={onCancel}>
          Cancelar
        </button>
      </div>
    </form>
  )
}
