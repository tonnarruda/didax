// Edição de uma questão da prova no próprio cartão. Funções puras: recebem a
// questão e devolvem a questão nova. O gabarito da múltipla escolha é o texto
// da alternativa correta (regra do servidor), então editar ou remover a
// alternativa marcada mexe no gabarito junto.

/**
 * Gabarito de V/F como 'true' | 'false' | ''. Provas antigas guardam
 * "Verdadeiro"/"Falso"; a correção automática aceita os dois.
 */
export function tfValue(answer) {
  const v = String(answer ?? '').trim().toLowerCase()
  if (['true', 'verdadeiro', 'v'].includes(v)) return 'true'
  if (['false', 'falso', 'f'].includes(v)) return 'false'
  return ''
}

/** Troca o tipo, aproveitando o que der do tipo anterior. */
export function setType(item, type) {
  if (type === item.type) return item
  if (type === 'mcq') {
    const choices = (item.choices ?? []).length >= 2 ? item.choices : ['', '', '', '']
    return { ...item, type, choices, answer: choices.includes(item.answer) ? item.answer : '' }
  }
  if (type === 'true_false') {
    return { ...item, type, choices: [], answer: tfValue(item.answer) }
  }
  // Aberta: o texto da alternativa certa vira o gabarito; V/F não serve.
  return { ...item, type, choices: [], answer: tfValue(item.answer) ? '' : item.answer ?? '' }
}

/** Edita o texto da alternativa i; se ela é a correta, o gabarito acompanha. */
export function editChoice(item, i, text) {
  const choices = [...(item.choices ?? [])]
  const wasAnswer = item.answer !== '' && choices[i] === item.answer
  choices[i] = text
  return { ...item, choices, answer: wasAnswer ? text : item.answer }
}

export function addChoice(item) {
  return { ...item, choices: [...(item.choices ?? []), ''] }
}

/** Remove a alternativa i; se era a correta, o gabarito fica em aberto. */
export function removeChoice(item, i) {
  const choices = (item.choices ?? []).filter((_, k) => k !== i)
  const removed = (item.choices ?? [])[i]
  return { ...item, choices, answer: removed === item.answer ? '' : item.answer }
}

export function markAnswer(item, i) {
  return { ...item, answer: (item.choices ?? [])[i] ?? '' }
}

/** Acrescenta um código BNCC (maiúsculo, sem repetir). */
export function addSkill(item, raw) {
  const codes = String(raw ?? '')
    .split(/[\s,;]+/)
    .map((c) => c.trim().toUpperCase())
    .filter(Boolean)
  const current = item.skill_codes ?? []
  const next = [...current, ...codes.filter((c) => !current.includes(c))]
  return next.length === current.length ? item : { ...item, skill_codes: next }
}

export function removeSkill(item, code) {
  return { ...item, skill_codes: (item.skill_codes ?? []).filter((c) => c !== code) }
}

/**
 * Aceita uma habilidade sugerida pela IA (F1-17): sai das sugestões e entra
 * nas habilidades da questão, que são as que contam no resultado.
 */
export function acceptSuggestion(item, code) {
  const current = item.skill_codes ?? []
  return {
    ...item,
    skill_codes: current.includes(code) ? current : [...current, code],
    suggested_skill_codes: (item.suggested_skill_codes ?? []).filter((c) => c !== code),
  }
}

/** Aceita todas as sugestões da questão de uma vez. */
export function acceptAllSuggestions(item) {
  return (item.suggested_skill_codes ?? []).reduce(acceptSuggestion, item)
}

/** Quantas sugestões da IA ainda esperam o professor, em toda a prova. */
export function pendingSuggestionCount(items) {
  return (items ?? []).reduce((n, item) => n + (item.suggested_skill_codes ?? []).length, 0)
}

/** Descarta uma habilidade sugerida pela IA sem confirmá-la. */
export function dismissSuggestion(item, code) {
  return { ...item, suggested_skill_codes: (item.suggested_skill_codes ?? []).filter((c) => c !== code) }
}

/** O que falta para a questão ser aceita pelo servidor, em frases curtas. */
export function itemProblems(item) {
  const out = []
  if (!String(item.prompt ?? '').trim()) out.push('Escreva o enunciado.')
  if (item.type === 'mcq') {
    const filled = (item.choices ?? []).filter((c) => String(c).trim())
    if (filled.length < 2) out.push('Preencha ao menos duas alternativas.')
    if (!String(item.answer ?? '').trim() || !filled.includes(item.answer)) out.push('Marque a alternativa correta.')
    else if (filled.filter((c) => c.trim() === item.answer.trim()).length > 1) out.push('Há alternativas repetidas.')
  }
  if (item.type === 'true_false' && !tfValue(item.answer)) out.push('Marque se a afirmação é verdadeira ou falsa.')
  if (!(Number(item.points) > 0)) out.push('O peso precisa ser maior que zero.')
  return out
}

/** Ao concluir: tira espaços e alternativas vazias. */
export function cleanItem(item) {
  const out = { ...item, prompt: String(item.prompt ?? '').trim() }
  if (item.type === 'mcq') {
    const choices = (item.choices ?? []).map((c) => String(c).trim()).filter(Boolean)
    out.choices = choices
    out.answer = String(item.answer ?? '').trim()
  } else if (item.type === 'true_false') {
    // As alternativas "Verdadeiro"/"Falso" de provas antigas ficam como estão.
    out.answer = String(item.answer ?? '').trim()
  } else {
    out.choices = []
    out.answer = String(item.answer ?? '').trim()
  }
  return out
}
