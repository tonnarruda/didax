import { Fragment, useEffect, useId, useState } from 'react'

import { setDefaultCap, setTeacherCap } from '../api/credits.js'

import { useAICredits } from '../hooks/useAICredits.jsx'
import {
  capLabel,
  creditsStatus,
  featureName,
  formatCredits,
  monthName,
  parseCap,
  staffRole,
  teacherRows,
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
        <h2 id="ai-credits-title" className="module-section-title">
          Créditos de IA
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
            <h3 className="ai-credits__listtitle">Em que a escola usou</h3>
            <ul>
              {data.by_feature.map((f) => (
                <li key={f.feature}>
                  <span>{featureName(f.feature)}</span>
                  <span>{formatCredits(f.credits)}</span>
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
        Cada ação de IA consome créditos: gerar um plano de aula usa 8, uma avaliação 3, uma mensagem ao Tuco 5. Se a IA
        falhar, o crédito volta.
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
      <DefaultCapForm
        value={data.default_cap}
        onSaved={(msg) => {
          setNotice({ tone: 'ok', text: msg })
          onChanged()
        }}
        onError={(text) => setNotice({ tone: 'error', text })}
      />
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
              <th scope="col" className="num">
                Este mês
              </th>
              <th scope="col" className="num">
                Em {prevLabel}
              </th>
              <th scope="col" className="num">
                Variação
              </th>
              <th scope="col" className="num">
                Teto mensal
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.map((t) => {
              const delta = usageDelta(t.credits, t.prev_credits)
              const expanded = open === t.user_id
              const canExpand = t.by_feature?.length > 0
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
                          onClick={() => setOpen(expanded ? null : t.user_id)}
                        >
                          <span aria-hidden="true">{expanded ? '▾' : '▸'}</span> {t.name || 'Professor'}
                        </button>
                      ) : (
                        <span className="ai-teachers__name">{t.name || 'Professor'}</span>
                      )}
                      {!t.active && <span className="ai-teachers__tag">desativado</span>}
                      {!t.credits && t.active && <span className="ai-teachers__tag ai-teachers__tag--idle">não usou a IA</span>}
                      {t.cap_reached && <span className="ai-teachers__tag ai-teachers__tag--cap">no teto</span>}
                    </th>
                    <td className="num" data-label="Este mês">
                      {formatCredits(t.credits)}
                    </td>
                    <td className="num" data-label={`Em ${prevLabel}`}>
                      {formatCredits(t.prev_credits)}
                    </td>
                    <td className={`num ai-teachers__delta--${delta.tone}`} data-label="Variação">
                      {delta.label || '—'}
                    </td>
                    <td className="num ai-teachers__cap" data-label="Teto mensal">
                      <span>{capLabel(t)}</span>
                      {t.active && (
                        <button
                          type="button"
                          className="ai-teachers__edit"
                          aria-label={`Definir teto de ${t.name || 'professor'}`}
                          aria-expanded={editing === t.user_id}
                          onClick={() => setEditing(editing === t.user_id ? null : t.user_id)}
                        >
                          Alterar
                        </button>
                      )}
                    </td>
                  </tr>
                  {editing === t.user_id && (
                    <tr className="ai-teachers__detail">
                      <td colSpan={5}>
                        <TeacherCapForm
                          teacher={t}
                          defaultCap={data.default_cap}
                          onCancel={() => setEditing(null)}
                          onSaved={(msg) => {
                            setEditing(null)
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
            })}
          </tbody>
        </table>
      )}
    </div>
  )
}

/** Teto padrão por professor (CR-18): vale para quem não tem teto próprio. */
function DefaultCapForm({ value, onSaved, onError }) {
  const uid = useId()
  const [text, setText] = useState(value == null ? '' : String(value))
  const [busy, setBusy] = useState(false)
  useEffect(() => setText(value == null ? '' : String(value)), [value])

  const save = async (cap) => {
    setBusy(true)
    try {
      await setDefaultCap(cap)
      onSaved(cap == null ? 'Teto padrão removido: quem não tem teto próprio usa sem limite.' : `Teto padrão salvo: ${formatCredits(cap)} créditos por professor por mês.`)
    } catch (err) {
      onError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }
  const submit = (e) => {
    e.preventDefault()
    const { value: cap, error } = parseCap(text)
    if (error) return onError(error)
    save(cap)
  }

  return (
    <form className="ai-teachers__default" onSubmit={submit}>
      <label htmlFor={`${uid}-cap`}>Teto padrão por professor</label>
      <input
        id={`${uid}-cap`}
        className="module-input"
        inputMode="numeric"
        placeholder="sem teto"
        value={text}
        onChange={(e) => setText(e.target.value.replace(/[^\d.]/g, ''))}
        aria-describedby={`${uid}-hint`}
      />
      <span className="ai-credits__muted">créditos/mês</span>
      <button type="submit" className="btn btn--primary" disabled={busy}>
        Salvar
      </button>
      {value != null && (
        <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => save(null)}>
          Remover teto padrão
        </button>
      )}
      <span id={`${uid}-hint`} className="ai-credits__muted ai-teachers__default-hint">
        O saldo da escola continua único: o teto só limita quanto cada professor gasta. Bloqueia ao atingir, mesmo no piloto.
      </span>
    </form>
  )
}

/** Teto de um professor: padrão da escola, sem limite ou valor próprio. */
function TeacherCapForm({ teacher, defaultCap, onCancel, onSaved, onError }) {
  const uid = useId()
  const initial = teacher.cap_source === 'individual' ? (teacher.cap == null ? 'sem_limite' : 'valor') : 'padrao'
  const [mode, setMode] = useState(initial)
  const [text, setText] = useState(teacher.cap_source === 'individual' && teacher.cap != null ? String(teacher.cap) : '')
  const [busy, setBusy] = useState(false)
  const name = teacher.name || 'o professor'

  const submit = async (e) => {
    e.preventDefault()
    let cap = 0
    if (mode === 'valor') {
      const parsed = parseCap(text)
      if (parsed.error) return onError(parsed.error)
      cap = parsed.value
    }
    setBusy(true)
    try {
      await setTeacherCap(teacher.user_id, { mode, cap })
      onSaved(
        mode === 'valor'
          ? `${name} agora tem teto de ${formatCredits(cap)} créditos por mês.`
          : mode === 'sem_limite'
            ? `${name} agora não tem limite de IA.`
            : `${name} agora segue o teto padrão da escola.`,
      )
    } catch (err) {
      onError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="ai-teachers__capform" onSubmit={submit} aria-label={`Teto de ${name}`}>
      <fieldset>
        <legend className="ai-credits__listtitle">Teto mensal de {name}</legend>
        <label className="module-check">
          <input type="radio" name={`${uid}-mode`} checked={mode === 'padrao'} onChange={() => setMode('padrao')} />
          Usar o padrão da escola ({defaultCap == null ? 'sem teto' : `${formatCredits(defaultCap)} créditos`})
        </label>
        <label className="module-check">
          <input type="radio" name={`${uid}-mode`} checked={mode === 'sem_limite'} onChange={() => setMode('sem_limite')} />
          Sem limite
        </label>
        <label className="module-check ai-teachers__capvalue">
          <input type="radio" name={`${uid}-mode`} checked={mode === 'valor'} onChange={() => setMode('valor')} />
          Definir:
          <input
            className="module-input"
            inputMode="numeric"
            aria-label="Créditos por mês"
            value={text}
            onFocus={() => setMode('valor')}
            onChange={(e) => setText(e.target.value.replace(/[^\d.]/g, ''))}
          />
          créditos/mês
        </label>
      </fieldset>
      <p className="ai-credits__muted">Já usou {formatCredits(teacher.credits)} créditos este mês. Se o novo teto for menor, a IA dele para na hora.</p>
      <div className="ai-teachers__capactions">
        <button type="submit" className="btn btn--primary" disabled={busy}>
          Salvar teto
        </button>
        <button type="button" className="btn btn--ghost" disabled={busy} onClick={onCancel}>
          Cancelar
        </button>
      </div>
    </form>
  )
}
