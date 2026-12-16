/**
 * Aviso de questões geradas sem habilidade BNCC (QA IA-PROFESSOR A-19): a IA
 * só põe habilidade quando a BNCC da disciplina e da série trata do assunto.
 * Quando alguma questão sai sem, o professor precisa saber quantas e por quê.
 * Devolve null quando todas têm habilidade.
 */
export function bnccNotice(items, { subject, grade, theme } = {}) {
  const list = Array.isArray(items) ? items : []
  const without = list.filter((q) => !(q?.skill_codes?.length > 0)).length
  if (without === 0) return null
  const all = without === list.length
  const who = all
    ? `${without === 1 ? 'A questão ficou' : `As ${without} questões ficaram`} sem habilidade BNCC`
    : `${without} de ${list.length} questões ficaram sem habilidade BNCC`
  const where = subject && grade ? ` de ${subject} do ${grade}` : ''
  const about = theme ? ` sobre "${theme}"` : ' sobre o assunto'
  const suggested = list.filter((q) => !(q?.skill_codes?.length > 0) && q?.suggested_skill_codes?.length > 0).length
  const hint = suggested > 0
    ? ` A IA sugeriu uma habilidade próxima em ${suggested === 1 ? '1 delas' : `${suggested} delas`}: confira antes de aceitar.`
    : ''
  return `${who}: a BNCC${where} não tem habilidade${about}.${hint} Veja pelo filtro "Sem habilidade BNCC".`
}
