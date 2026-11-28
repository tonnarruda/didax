import { Fragment, useEffect, useState } from 'react'

import { useAICredits } from '../hooks/useAICredits.jsx'
import {
  creditsStatus,
  featureName,
  formatCredits,
  monthName,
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
            {data.teachers} professor(es) × {formatCredits(data.per_teacher)} créditos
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

      <TeachersTable data={data} />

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
function TeachersTable({ data }) {
  const [filter, setFilter] = useState('todos')
  const [open, setOpen] = useState(null)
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
