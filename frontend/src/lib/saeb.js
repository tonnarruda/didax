// Descritores do Saeb alinhado à BNCC na questão (SPEC-022 SA-02/SA-04).
// Funções puras: recebem a questão e devolvem a questão nova. Os descritores
// vivem em saeb_codes, separados das habilidades BNCC (skill_codes): são
// listas diferentes e um não se deriva do outro.

/** Acrescenta um descritor sem repetir. */
export function addSaeb(item, code) {
  const c = String(code ?? '').trim()
  const current = item.saeb_codes ?? []
  if (!c || current.includes(c)) return item
  return { ...item, saeb_codes: [...current, c] }
}

export function removeSaeb(item, code) {
  return { ...item, saeb_codes: (item.saeb_codes ?? []).filter((c) => c !== code) }
}

/** Aceita o descritor sugerido pela IA: sai das sugestões e passa a contar. */
export function acceptSaebSuggestion(item, code) {
  return {
    ...addSaeb(item, code),
    suggested_saeb_codes: (item.suggested_saeb_codes ?? []).filter((c) => c !== code),
  }
}

export function dismissSaebSuggestion(item, code) {
  return { ...item, suggested_saeb_codes: (item.suggested_saeb_codes ?? []).filter((c) => c !== code) }
}

export function acceptAllSaebSuggestions(item) {
  return (item.suggested_saeb_codes ?? []).reduce(acceptSaebSuggestion, item)
}

/** Quantos descritores sugeridos ainda esperam o professor, na prova toda. */
export function pendingSaebCount(items) {
  return (items ?? []).reduce((n, item) => n + (item.suggested_saeb_codes ?? []).length, 0)
}

/** Alguma questão da prova tem descritor confirmado. */
export function hasSaeb(items) {
  return (items ?? []).some((item) => (item.saeb_codes ?? []).length > 0)
}

/**
 * Ano da matriz do Saeb que cobre a série, a mesma regra do servidor: 1º e 2º
 * → 2; 3º ao 5º → 5; 6º ao 9º → 9. Ensino Médio e Infantil não têm matriz
 * alinhada à BNCC: 0.
 */
export function saebCycleGrade(grade) {
  const g = String(grade ?? '').toLowerCase()
  if (!g.trim() || /\bem\b|m[eé]dio|infantil|pr[eé]\b/.test(g)) return 0
  const m = g.match(/\d+/)
  const n = m ? Number(m[0]) : 0
  if (n >= 1 && n <= 2) return 2
  if (n >= 3 && n <= 5) return 5
  if (n >= 6 && n <= 9) return 9
  return 0
}

/**
 * Agrupa os descritores pelo componente e eixo do conhecimento, na ordem em
 * que vieram (a ordem da matriz), para os <optgroup> do seletor.
 */
export function groupDescriptors(items) {
  const groups = []
  const byLabel = new Map()
  for (const d of items ?? []) {
    const axis = d.knowledge_axis || 'Outros'
    const label = d.component_name && d.component_name !== axis ? `${d.component_name} · ${axis}` : axis
    let group = byLabel.get(label)
    if (!group) {
      group = { label, items: [] }
      byLabel.set(label, group)
      groups.push(group)
    }
    group.items.push(d)
  }
  return groups
}

/** Texto da opção do seletor: código, eixo cognitivo e descrição. */
export function descriptorLabel(d) {
  const cog = d.cognitive_axis ? ` (${d.cognitive_axis.split(' (')[0]})` : ''
  return `${d.code}${cog} — ${d.description}`
}

/**
 * Por que o seletor não oferece descritor, ou '' quando oferece. Sem
 * disciplina ou série a busca nem acontece; com elas, lista vazia é o Saeb
 * não avaliando o recorte.
 */
export function saebUnavailableReason({ subject, grade, count }) {
  if (!String(subject ?? '').trim() || !String(grade ?? '').trim()) {
    return 'Preencha a disciplina e a série da avaliação para escolher o descritor.'
  }
  if (!saebCycleGrade(grade)) return 'O Saeb alinhado à BNCC avalia só o 2º, o 5º e o 9º ano do Fundamental (e as séries até eles).'
  if (count === 0) return 'O Saeb não avalia esta disciplina nesta série.'
  return ''
}
