import { useRef } from 'react'

/**
 * Valores de um campo que já apareceram nos itens carregados, acumulados entre
 * consultas: com um filtro ativo a lista encolhe, mas a opção que levou até
 * ali não pode sumir do filtro.
 */
export function useSeenValues(items, field) {
  const seen = useRef(new Set())
  for (const item of items ?? []) {
    const v = item?.[field]
    if (v) seen.current.add(v)
  }
  return [...seen.current]
}
