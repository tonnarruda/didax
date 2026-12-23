import { useId } from 'react'
import type { CatalogItem } from '@/api/modules'
import { labelOf, requiredBy, toggleModule } from '@/utils/modules'
import './modules.css'

/**
 * Escolha dos recursos de um plano ou de uma escola (DIDAX-COM-004): só a
 * lista de recursos, sem grupos nem atalhos (a montagem é de quem usa). A
 * marcar um recurso marca junto o que ele precisa (ex.: Correção de provas
 * marca Questões e avaliações), e essa dependência fica presa enquanto o
 * recurso que precisa dela estiver marcado.
 */
export function ModulePicker({
  catalog,
  value,
  onChange,
  disabled,
  error,
}: {
  catalog: CatalogItem[]
  value: string[]
  onChange: (next: string[]) => void
  disabled?: boolean
  error?: string
}) {
  const id = useId()

  return (
    <fieldset className="module-picker" disabled={disabled} aria-describedby={error ? `${id}-err` : undefined}>
      <legend className="sr-only">Recursos</legend>
      {catalog.map((c) => {
        const checked = value.includes(c.key)
        // Dependência de um recurso marcado fica presa (decisão de 2026-12-23).
        const lockedBy = checked ? requiredBy(catalog, value, c.key) : []
        return (
          <div key={c.key} className="module-item-wrap">
            <label className="check module-item">
              <input
                type="checkbox"
                checked={checked}
                disabled={lockedBy.length > 0}
                aria-label={c.label}
                aria-describedby={`${id}-${c.key}`}
                onChange={(e) => onChange(toggleModule(catalog, value, c.key, e.target.checked))}
              />
              <span>
                {c.label}
                <span className="cell-sub" id={`${id}-${c.key}`}>
                  {c.description}
                  {lockedBy.length > 0 && (
                    <span className="module-item__lock">Necessário para {lockedBy.map((k) => labelOf(catalog, k)).join(', ')}.</span>
                  )}
                </span>
              </span>
            </label>
          </div>
        )
      })}
      {error && (
        <p id={`${id}-err`} className="field__error" role="alert">
          {error}
        </p>
      )}
    </fieldset>
  )
}
