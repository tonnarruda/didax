import type { Plan } from '@/api/commercial'
import type { CatalogItem } from '@/api/modules'
import { Badge } from '@/ui'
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
  error,
  disabled,
}: {
  plans: Plan[]
  catalog: CatalogItem[]
  value: string[]
  onChange: (ids: string[]) => void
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
        return (
          <label key={p.id} className="check module-item">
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
