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

const PERIOD_KINDS = new Set(['bimestre', 'trimestre', 'semestre'])

/** Tipo de período do plano: bimestre (padrão), trimestre ou semestre. */
export function periodKind(annual) {
  return PERIOD_KINDS.has(annual?.period_kind) ? annual.period_kind : 'bimestre'
}

/** Plano de um período só (period_number > 0), não do ano inteiro. */
export function isSinglePeriod(annual) {
  return Number(annual?.period_number) > 0
}

/** "4 bimestres" no plano do ano; "2º bimestre" no plano de um período. */
export function periodsLabel(annual) {
  const kind = periodKind(annual)
  if (isSinglePeriod(annual)) return `${annual.period_number}º ${kind}`
  const n = annual?.periods?.length ?? 0
  return `${n} ${kind}${n === 1 ? '' : 's'}`
}

/** Selo do tipo de plano na lista: "Anual", "Bimestre", "Trimestre" ou "Semestre". */
export function scopeChip(annual) {
  if (!isSinglePeriod(annual)) return 'Anual'
  const kind = periodKind(annual)
  return kind[0].toUpperCase() + kind.slice(1)
}

/** Linha de metadados do plano anual no editor e na lista. */
export function annualMeta(annual) {
  if (!annual) return ''
  const parts = [periodsLabel(annual)]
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
  const { lessons } = annualTotals(annual)
  return { label: periodsLabel(annual), value: lessons === 1 ? '1 aula' : `${lessons} aulas` }
}
