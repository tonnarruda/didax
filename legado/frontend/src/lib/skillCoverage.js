/**
 * Posições (1, 2, …) das questões sem habilidade BNCC. Elas ficam fora do
 * resultado por habilidade (F1-16), então o editor avisa quais são.
 */
export function missingSkillPositions(items = []) {
  const out = []
  items.forEach((item, index) => {
    const codes = (item?.skill_codes ?? []).filter((code) => String(code).trim() !== '')
    if (codes.length === 0) out.push(index + 1)
  })
  return out
}

/** Frase do aviso do editor; vazia quando todas têm habilidade. */
export function missingSkillsNotice(items = []) {
  const positions = missingSkillPositions(items)
  if (positions.length === 0) return ''
  const list = positions.join(', ')
  return positions.length === 1
    ? `A questão ${list} não tem habilidade BNCC e fica fora do resultado por habilidade.`
    : `As questões ${list} não têm habilidade BNCC e ficam fora do resultado por habilidade.`
}
