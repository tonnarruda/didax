// Etapa de ensino do plano: decide o recorte da BNCC. Na Educação Infantil a
// BNCC não tem disciplina nem ano (são campos de experiência e grupos
// etários), então a busca traz toda a etapa. Fundamental e Médio seguem a
// série. Os valores são os prefixos dos códigos da BNCC (EI, EF, EM).

export const SCHOOL_STAGES = [
  { value: 'EI', label: 'Educação Infantil', hint: 'Todos os objetivos da etapa' },
  { value: 'EF', label: 'Ensino Fundamental', hint: 'Habilidades da série' },
  { value: 'EM', label: 'Ensino Médio', hint: 'Habilidades da série' },
]

export const GRADES_BY_STAGE = {
  EI: ['Berçário', 'Maternal I', 'Maternal II', 'Infantil 4', 'Infantil 5'],
  EF: ['1º ano', '2º ano', '3º ano', '4º ano', '5º ano', '6º ano', '7º ano', '8º ano', '9º ano'],
  EM: ['1º ano EM', '2º ano EM', '3º ano EM'],
}

export const ALL_GRADES = [...GRADES_BY_STAGE.EI, ...GRADES_BY_STAGE.EF, ...GRADES_BY_STAGE.EM]

const INFANTIL_WORDS = new Set([
  'infantil', 'pre', 'maternal', 'bercario', 'creche', 'jardim', 'nivel', 'grupo', 'g1', 'g2', 'g3', 'g4', 'g5',
])

function fold(s) {
  return String(s ?? '')
    .trim()
    .toLowerCase()
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
}

/**
 * Etapa deduzida do nome da série, a mesma regra do backend
 * (lessonplan.SchoolStageOf): "Infantil 5", "Pré II" → EI; "1º ano EM" → EM;
 * o resto com número → EF. Sem pista, ''.
 * @param {string} grade
 * @returns {'EI' | 'EF' | 'EM' | ''}
 */
export function stageOfGrade(grade) {
  const g = fold(grade)
  if (!g) return ''
  for (const w of g.split(/[^\p{L}\p{N}]+/u)) {
    if (INFANTIL_WORDS.has(w)) return 'EI'
    if (w === 'em' || w === 'medio') return 'EM'
  }
  return /\d/.test(g) ? 'EF' : ''
}

/**
 * Séries de uma etapa dentre as opções do professor. Série sem etapa
 * reconhecível ("Turma Azul") aparece em todas, para não sumir.
 * @param {string} stage
 * @param {string[]} grades
 */
export function gradesForStage(stage, grades) {
  return (grades ?? []).filter((g) => {
    const s = stageOfGrade(g)
    return s === stage || s === ''
  })
}

/**
 * Etapas que o professor pode escolher: as que têm alguma série entre as
 * opções dele. Sem nenhuma reconhecível, todas.
 * @param {string[]} grades
 */
export function stagesFor(grades) {
  const found = new Set((grades ?? []).map(stageOfGrade).filter(Boolean))
  if (found.size === 0) return SCHOOL_STAGES
  return SCHOOL_STAGES.filter((s) => found.has(s.value))
}

/**
 * Grupos do select de série da turma: uma etapa por grupo, com as séries
 * padrão. Uma série salva fora da lista (turma antiga, digitada à mão)
 * entra num grupo "Série atual" para não sumir nem ser apagada ao salvar.
 * @param {string} [current]
 * @returns {{ label: string, grades: string[] }[]}
 */
export function gradeGroups(current) {
  const groups = SCHOOL_STAGES.map((s) => ({ label: s.label, grades: GRADES_BY_STAGE[s.value] }))
  const value = String(current ?? '').trim()
  if (value && !ALL_GRADES.includes(value)) groups.unshift({ label: 'Série atual', grades: [value] })
  return groups
}
