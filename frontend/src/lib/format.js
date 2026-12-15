// Formatos de exibição em português do Brasil (SPEC-005 BR-61).

export const shiftLabel = { MORNING: 'Manhã', AFTERNOON: 'Tarde', EVENING: 'Noite', FULL_TIME: 'Integral' }

export const planKindLabel = { LESSON: 'Plano de aula', ANNUAL: 'Plano anual' }

export const originLabel = { AI: 'Gerado com IA', MANUAL: 'Escrito à mão', ADAPTATION: 'Adaptação' }

/** "1 crédito", "6 créditos", "1.000 créditos". */
export function credits(n) {
  const v = Number(n) || 0
  return `${v.toLocaleString('pt-BR')} ${v === 1 ? 'crédito' : 'créditos'}`
}

/**
 * Data relativa curta: "agora", "há 5 min", "há 3 h", "ontem", "há 4 dias";
 * depois de uma semana, a data ("12/03/2026"). now injetável nos testes.
 */
export function relativeDate(iso, now = new Date()) {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const s = Math.round((now - d) / 1000)
  if (s < 60) return 'agora'
  const m = Math.floor(s / 60)
  if (m < 60) return `há ${m} min`
  const h = Math.floor(m / 60)
  if (h < 24) return `há ${h} h`
  const days = Math.floor(h / 24)
  if (days === 1) return 'ontem'
  if (days < 7) return `há ${days} dias`
  return d.toLocaleDateString('pt-BR', { timeZone: 'America/Sao_Paulo' })
}

/** Primeiro nome, para a saudação. */
export function firstName(name) {
  return (name ?? '').trim().split(/\s+/)[0] ?? ''
}

/** Iniciais do avatar: "Ana Diretora" → "AD"; "ana" → "A". */
export function initials(name) {
  const parts = (name ?? '').trim().split(/\s+/).filter(Boolean)
  if (parts.length === 0) return '?'
  const first = parts[0][0]
  const last = parts.length > 1 ? parts[parts.length - 1][0] : ''
  return (first + last).toUpperCase()
}
