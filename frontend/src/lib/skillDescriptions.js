/**
 * Descrições das habilidades BNCC para o tooltip dos chips. Junta os códigos
 * pedidos no mesmo instante numa chamada só (uma página do banco tem dezenas
 * de cartões) e guarda o que já veio. fetcher recebe a lista de códigos e
 * devolve { items: [{ code, description }] }.
 */
export function createSkillDescriber(fetcher, { batchSize = 100 } = {}) {
  const cache = new Map() // código → descrição ('' = não existe no catálogo)
  let pending = new Set()
  let waiters = []
  let scheduled = false

  const flush = async () => {
    scheduled = false
    const codes = [...pending]
    const done = waiters
    pending = new Set()
    waiters = []
    for (let i = 0; i < codes.length; i += batchSize) {
      const chunk = codes.slice(i, i + batchSize)
      try {
        const res = await fetcher(chunk)
        for (const item of res?.items ?? []) cache.set(item.code, item.description || '')
        for (const code of chunk) if (!cache.has(code)) cache.set(code, '')
      } catch {
        // Sem descrição o chip continua mostrando o código; tenta de novo depois.
      }
    }
    done.forEach((resolve) => resolve())
  }

  return function describe(codes = []) {
    const wanted = [...new Set(codes.filter(Boolean))]
    const missing = wanted.filter((code) => !cache.has(code))
    const read = () => Object.fromEntries(wanted.filter((code) => cache.get(code)).map((code) => [code, cache.get(code)]))
    if (missing.length === 0) return Promise.resolve(read())
    missing.forEach((code) => pending.add(code))
    const ready = new Promise((resolve) => waiters.push(resolve))
    if (!scheduled) {
      scheduled = true
      queueMicrotask(flush)
    }
    return ready.then(read)
  }
}

/** Texto do tooltip: a descrição oficial, ou o código quando ela ainda não veio. */
export function skillTitle(code, descriptions = {}) {
  const description = descriptions[code]
  return description ? `${code}: ${description}` : `Habilidade BNCC ${code}`
}
