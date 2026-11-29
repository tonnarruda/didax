import { useEffect } from 'react'
import { useLocation } from 'react-router-dom'

import { useAICredits } from '../hooks/useAICredits.jsx'
import { actionCosts, costLabel, formatCredits, monthName, teacherBalance, usageTone } from '../lib/aiCredits.js'
import './AICreditsCard.css'

/**
 * "Seus créditos de IA" em Configurações, para o professor: quanto tem no
 * mês, quanto já usou, quanto resta e quanto custa cada ação (SPEC-018 CR-18).
 */
export default function TeacherCreditsCard() {
  const { data, refresh } = useAICredits()
  const { hash } = useLocation()
  useEffect(refresh, [refresh])
  const b = teacherBalance(data)
  const ready = Boolean(b)
  // Vindo do selo de créditos no topo (#creditos-ia): rola até o cartão.
  useEffect(() => {
    if (ready && hash === '#creditos-ia') document.getElementById('creditos-ia')?.scrollIntoView({ block: 'start' })
  }, [ready, hash])
  if (!b) return null
  const tone = usageTone(b.percent)
  const costs = actionCosts(data.credits_per_action)

  const pending = b.source === 'aguardando'
  const origin = pending
    ? `${formatCredits(b.extra)} de crédito extra liberado pela coordenação`
    : b.source === 'individual'
      ? `${formatCredits(b.base)} do limite que a coordenação definiu para você`
      : `${formatCredits(b.base)} da sua parte da franquia da escola, dividida igualmente entre os professores`
  const extra = !pending && b.extra > 0 ? ` + ${formatCredits(b.extra)} de crédito extra liberado pela coordenação` : ''

  return (
    <section id="creditos-ia" className="card module-card ai-credits" aria-labelledby="teacher-credits-title">
      <header className="ai-credits__head">
        <h2 id="teacher-credits-title" className="module-section-title">
          Seus créditos de IA
        </h2>
        <span className="ai-credits__period">{monthName(data.period)}</span>
      </header>

      {b.total === 0 ? (
        <p className="ai-credits__status">
          {pending
            ? 'Seus créditos de IA ainda não foram liberados. Peça à coordenação para liberar a sua parte da franquia.'
            : 'A escola ainda não tem créditos de IA para você neste mês. Fale com a coordenação.'}
        </p>
      ) : (
        <p className={`ai-credits__status${data.teacher_blocked || data.blocked ? ' ai-credits__status--blocked' : ''}`}>
          {data.teacher_blocked
            ? 'Você usou todos os seus créditos deste mês. Fale com a coordenação para liberar crédito extra.'
            : data.blocked
              ? 'A escola está sem créditos de IA neste mês. Fale com a coordenação.'
              : `Você tem ${formatCredits(b.total)} créditos neste mês: ${origin}${extra}. Renova no dia 1.`}
        </p>
      )}

      <div className="ai-credits__numbers ai-credits__numbers--two">
        <div>
          <span className="ai-credits__label">Restam</span>
          <span className="ai-credits__value">{formatCredits(b.remaining)}</span>
          <span className="ai-credits__sub">créditos para usar até o fim do mês</span>
        </div>
        <div>
          <span className="ai-credits__label">Já usou</span>
          <span className="ai-credits__value">
            {formatCredits(b.used)} <small>de {formatCredits(b.total)}</small>
          </span>
          <div
            className={`ai-credits__meter ai-credits__meter--${tone}`}
            role="meter"
            aria-label="Uso dos seus créditos no mês"
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={b.percent ?? 0}
          >
            <span style={{ width: `${b.percent ?? 0}%` }} />
          </div>
        </div>
      </div>

      {costs.length > 0 && (
        <div className="ai-credits__lists">
          <div>
            <h3 className="ai-credits__listtitle">Quanto custa cada ação</h3>
            <ul>
              {costs.map((a) => (
                <li key={a.feature}>
                  <span>{a.label}</span>
                  <span>{costLabel(a.credits, a.perFile)}</span>
                </li>
              ))}
            </ul>
          </div>
        </div>
      )}
      <p className="ai-credits__hint">O custo aparece também ao lado de cada botão de IA. Se a IA falhar, o crédito volta para você.</p>
    </section>
  )
}
