/** Regras puras do plano anual (FR-39..FR-41) — testáveis sem DOM. */

/** Aulas previstas de um período (soma das unidades). */
export function periodLessons(period) {
  return (period?.units ?? []).reduce((n, u) => n + (Number(u.lessons) || 0), 0)
}

/** Totais do ano: aulas previstas, unidades e habilidades BNCC distintas. */
export function annualTotals(annual) {
  const periods = annual?.periods ?? []
  const codes = new Set()
  let lessons = 0
  let units = 0
  for (const p of periods) {
    for (const u of p.units ?? []) {
      units++
      lessons += Number(u.lessons) || 0
      for (const s of u.skills ?? []) if (s?.code) codes.add(s.code.toUpperCase())
    }
  }
  return { lessons, units, skills: codes.size }
}

/** Linha de metadados do plano anual no editor e na lista. */
export function annualMeta(annual) {
  if (!annual) return ''
  const n = annual.periods?.length ?? 0
  const kind = annual.period_kind === 'trimestre' ? 'trimestre' : 'bimestre'
  const parts = [`${n} ${kind}${n === 1 ? '' : 's'}`]
  if (annual.lessons_per_week) parts.push(`${annual.lessons_per_week} aulas/semana`)
  const { lessons } = annualTotals(annual)
  if (lessons) parts.push(`${lessons} aulas previstas`)
  return parts.join(' • ')
}

/** Ações de IA que valem no plano anual (espelha AllowedForAnnual do backend, FR-47). */
export const ANNUAL_AI_ACTIONS = new Set([
  'rewrite',
  'simplify',
  'harden',
  'shorten',
  'lengthen',
  'adapt_adhd',
  'adapt_asd',
  'adapt_low_literacy',
  'generate_slides',
  'generate_assessment',
])

/** Habilidades BNCC distintas de todas as unidades (para chips na lista). */
export function annualSkills(annual) {
  const seen = new Set()
  const out = []
  for (const p of annual?.periods ?? []) {
    for (const u of p.units ?? []) {
      for (const s of u.skills ?? []) {
        const code = s?.code?.toUpperCase()
        if (code && !seen.has(code)) {
          seen.add(code)
          out.push(s)
        }
      }
    }
  }
  return out
}

/**
 * Fato do ano no card da lista, em duas linhas como o "Tempo" do plano de aula:
 * rótulo "4 bimestres" e valor "102 aulas". O card tem pouco espaço; a versão
 * longa, com aulas por semana, fica no cabeçalho do editor.
 */
export function annualCardFact(annual) {
  if (!annual) return { label: 'Ano', value: '—' }
  const n = annual.periods?.length ?? 0
  const kind = annual.period_kind === 'trimestre' ? 'trimestre' : 'bimestre'
  const { lessons } = annualTotals(annual)
  return { label: `${n} ${kind}${n === 1 ? '' : 's'}`, value: lessons === 1 ? '1 aula' : `${lessons} aulas` }
}
