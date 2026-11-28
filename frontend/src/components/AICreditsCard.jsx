import { useEffect } from 'react'

import { useAICredits } from '../hooks/useAICredits.jsx'
import { creditsStatus, featureName, formatCredits, monthName, usagePercent, usageTone } from '../lib/aiCredits.js'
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

      {(data.by_user?.length > 0 || data.by_feature?.length > 0) && (
        <div className="ai-credits__lists">
          <div>
            <h3 className="ai-credits__listtitle">Quem mais usou</h3>
            <ul>
              {data.by_user.slice(0, 8).map((u) => (
                <li key={u.user_id || '-'}>
                  <span>{u.name || 'Usuário removido'}</span>
                  <span>{formatCredits(u.credits)}</span>
                </li>
              ))}
            </ul>
          </div>
          <div>
            <h3 className="ai-credits__listtitle">Em quê</h3>
            <ul>
              {data.by_feature.map((f) => (
                <li key={f.feature}>
                  <span>{featureName(f.feature)}</span>
                  <span>{formatCredits(f.credits)}</span>
                </li>
              ))}
            </ul>
          </div>
        </div>
      )}
      <p className="ai-credits__hint">
        Cada ação de IA consome créditos: gerar um plano de aula usa 8, uma avaliação 3, uma mensagem ao Tuco 5. Se a IA
        falhar, o crédito volta.
      </p>
    </section>
  )
}
