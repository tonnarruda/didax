import type { Plan } from '@/api/commercial'
import type { CatalogItem } from '@/api/modules'
import { Badge } from '@/ui'
import { formatNumber } from '@/utils/format'
import { modulesSummary } from '@/utils/modules'
import { isPrincipal } from './pricing'
import { priceLabel } from './labels'
import '@/components/modules.css'

/**
 * Escolha dos planos da proposta ou do contrato direto (2026-12-23): vários
 * planos, com no máximo um principal. Escolhido um principal, os outros
 * principais ficam desabilitados, dizendo qual já está na proposta.
 */
export function PlanChooser({
  plans,
  catalog,
  value,
  onChange,
  corrections = {},
  onCorrections,
  correctionErrors = {},
  error,
  disabled,
}: {
  plans: Plan[]
  catalog: CatalogItem[]
  value: string[]
  onChange: (ids: string[]) => void
  /** Correções por mês de cada plano por correção (ID → texto digitado). */
  corrections?: Record<string, string>
  onCorrections?: (next: Record<string, string>) => void
  correctionErrors?: Record<string, string>
  error?: string
  disabled?: boolean
}) {
  // Ativos, mais os já escolhidos (proposta antiga com plano que ficou inativo).
  const shown = plans
    .filter((p) => p.status === 'active' || value.includes(p.id))
    .sort((a, b) => Number(isPrincipal(b)) - Number(isPrincipal(a)) || a.name.localeCompare(b.name))
  const principal = shown.find((p) => value.includes(p.id) && isPrincipal(p))

  if (!shown.length) return <p className="muted small">Nenhum plano ativo. Cadastre os planos na aba Planos.</p>
  return (
    <fieldset className="plan-chooser" disabled={disabled}>
      <legend className="sr-only">Planos</legend>
      {shown.map((p) => {
        const checked = value.includes(p.id)
        const blocked = !checked && isPrincipal(p) && !!principal
        const perCorrection = checked && p.pricing === 'por_correcao'
        return (
          <div key={p.id} className="module-item-wrap">
          <label className="check module-item">
            <input
              type="checkbox"
              checked={checked}
              disabled={blocked}
              aria-label={p.name}
              onChange={(e) => onChange(e.target.checked ? [...value, p.id] : value.filter((x) => x !== p.id))}
            />
            <span>
              <span className="row">
                {p.name}
                {isPrincipal(p) ? <Badge tone="info">Principal</Badge> : <Badge>Adicional</Badge>}
              </span>
              <span className="cell-sub">
                {priceLabel(p)} · {modulesSummary(catalog, p.modules)}
                {blocked && <span className="module-item__lock">Já há um plano principal: {principal?.name}.</span>}
              </span>
            </span>
          </label>
          {perCorrection && (
            <div className="plan-chooser__corrections">
              <label className="field__label" htmlFor={`corr-${p.id}`}>
                Correções por mês · {p.name}
              </label>
              <input
                id={`corr-${p.id}`}
                className="input"
                inputMode="numeric"
                value={corrections[p.id] ?? String(p.min_corrections ?? '')}
                onChange={(e) => onCorrections?.({ ...corrections, [p.id]: e.target.value.replace(/\D/g, '') })}
                aria-describedby={`corr-${p.id}-hint`}
              />
              <span className="field__hint" id={`corr-${p.id}-hint`}>
                Mínimo {formatNumber(p.min_corrections ?? 0)}. O que sobra no mês acumula até o fim do contrato.
              </span>
              {correctionErrors[p.id] && (
                <span className="field__error" role="alert">
                  {correctionErrors[p.id]}
                </span>
              )}
            </div>
          )}
          </div>
        )
      })}
      {error && (
        <p className="field__error" role="alert">
          {error}
        </p>
      )}
    </fieldset>
  )
}
