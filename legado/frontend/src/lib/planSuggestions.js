/**
 * P3.2: próximos passos sugeridos no editor. Heurística sobre o conteúdo, sem
 * chamar a IA: só propõe o que falta no plano. No máximo dois, para não virar
 * mais um rail de botões.
 */

const RULES = [
  {
    action: 'generate_exercises',
    text: 'O plano não tem exercícios. Quer que eu crie alguns para a turma praticar?',
    missing: (c) => (c.activities ?? []).length === 0,
  },
  {
    action: 'generate_homework',
    text: 'Ainda não há dever de casa. Gerar um alinhado aos objetivos?',
    missing: (c) => !String(c.homework ?? '').trim(),
  },
  {
    action: 'generate_rubric',
    text: 'A avaliação tem poucos critérios. Gerar uma rubrica?',
    missing: (c) => (c.assessment ?? []).filter((a) => String(a).trim()).length < 2,
  },
  {
    action: 'generate_slides',
    text: 'Montar os slides desta aula a partir do plano?',
    // Os slides não ficam no plano: são materiais associados a ele. Enquanto a
    // lista não chega (null), não sugere, para não oferecer o que já existe.
    missing: (_c, materials) => Array.isArray(materials) && !materials.some((m) => m.type === 'slides'),
  },
]

export const MAX_SUGGESTIONS = 2

/**
 * Sugestões para o conteúdo, sem as dispensadas. Vazio se o plano não tem etapas.
 * `materials` são os materiais associados ao plano; null enquanto carregam.
 */
export function planSuggestions(content, dismissed = [], materials = null) {
  if (!content || (content.stages ?? []).length === 0) return []
  const skip = new Set(dismissed)
  return RULES.filter((r) => !skip.has(r.action) && r.missing(content, materials))
    .slice(0, MAX_SUGGESTIONS)
    .map(({ action, text }) => ({ action, text }))
}

const key = (planId) => `didax:plan-suggestions:${planId}`

export function loadDismissed(planId) {
  try {
    const v = JSON.parse(localStorage.getItem(key(planId)) ?? '[]')
    return Array.isArray(v) ? v : []
  } catch {
    return []
  }
}

export function saveDismissed(planId, list) {
  try {
    localStorage.setItem(key(planId), JSON.stringify(list))
  } catch {
    // Sem storage (aba anônima): a dispensa vale só nesta visita.
  }
}
