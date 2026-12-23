import type { CatalogItem, ModuleGroup } from '@/api/modules'

/**
 * Regras de tela dos recursos (DIDAX-COM-004). Marcar um recurso marca junto
 * o que ele precisa (correção → avaliações; intervenções → diagnóstico →
 * correção → avaliações). Desmarcar é livre.
 */

export const GROUP_LABELS: Record<ModuleGroup, string> = { core: 'Core', gestao: 'Gestão', letramento: 'Letramento' }

const requiresOf = (catalog: CatalogItem[], key: string) => catalog.find((c) => c.key === key)?.requires ?? []

/** Ordena na ordem do catálogo, sem repetir e sem chave desconhecida. */
export function normalize(catalog: CatalogItem[], keys: string[]): string[] {
  const set = new Set(keys)
  return catalog.map((c) => c.key).filter((k) => set.has(k))
}

/**
 * Liga ou desliga um recurso (decisão de 2026-12-23). Ligar traz junto, em
 * cadeia, os recursos de que ele depende (Correção liga Questões e
 * avaliações). Desligar só vale para recurso de que nenhum outro marcado
 * depende (requiredBy vazio): a dependência fica presa enquanto o
 * dependente estiver marcado.
 */
export function toggleModule(catalog: CatalogItem[], selected: string[], key: string, on: boolean): string[] {
  const set = new Set(selected)
  if (!on) {
    if (requiredBy(catalog, selected, key).length === 0) set.delete(key)
    return normalize(catalog, [...set])
  }
  const stack = [key]
  while (stack.length) {
    const k = stack.pop()!
    if (set.has(k) && k !== key) continue
    set.add(k)
    stack.push(...requiresOf(catalog, k).filter((r) => !set.has(r)))
  }
  return normalize(catalog, [...set])
}

/** Recursos marcados que dependem de key (e por isso o prendem). */
export function requiredBy(catalog: CatalogItem[], selected: string[], key: string): string[] {
  return normalize(
    catalog,
    selected.filter((k) => requiresOf(catalog, k).includes(key)),
  )
}

/** Recursos sem o par com que funcionam, dentro da lista: chave → o que falta. */
export function missingRequirements(catalog: CatalogItem[], selected: string[]): Record<string, string[]> {
  const set = new Set(selected)
  const out: Record<string, string[]> = {}
  for (const k of selected) {
    const miss = requiresOf(catalog, k).filter((r) => !set.has(r))
    if (miss.length) out[k] = miss
  }
  return out
}

export const labelOf = (catalog: CatalogItem[], key: string) => catalog.find((c) => c.key === key)?.label ?? key

/** Resumo do que o plano libera: os recursos, na ordem do catálogo. */
export function modulesSummary(catalog: CatalogItem[], selected: string[]): string {
  if (!selected.length) return 'Nenhum recurso'
  return normalize(catalog, selected)
    .map((k) => labelOf(catalog, k))
    .join(', ')
}

export const sameModules = (a: string[], b: string[]) => a.slice().sort().join() === b.slice().sort().join()
