/**
 * Nome, explicação e base dos indicadores (F-04): um lugar só, para a mesma
 * conta ter o mesmo nome em toda tela. Cada nome diz o próprio critério,
 * porque nota, habilidade e turma são contas diferentes: "em atenção" sozinho
 * não diz qual delas é, e por isso não se usa.
 */

const grade = (v) => Number(v ?? 6).toLocaleString('pt-BR', { minimumFractionDigits: 1, maximumFractionDigits: 1 })

/** Nota: média do aluno abaixo da média mínima do ano letivo. */
export const BELOW_MIN = 'Alunos abaixo da média mínima'

/** A mesma conta em coluna estreita, com o corte da escola: "Abaixo de 6,0". */
export function belowCut(minGrade) {
  return `Abaixo de ${grade(minGrade)}`
}

/** Habilidade: dificuldade identificada ou hipótese, no Diagnóstico. */
export const SKILL_FLAGGED = 'Alunos com dificuldade ou hipótese'

/**
 * Turma, na Gestão: com alerta (nota ou queda), habilidade em dificuldade ou
 * hipótese. Não é o "Turmas com alerta" do PDF, que conta só os alertas.
 */
export const CLASSES_FLAGGED = 'Turmas com alerta ou dificuldade'

/** Base dos números de nota: "12 alunos com nota". */
export function withGrade(n) {
  const count = n ?? 0
  return `${count} ${count === 1 ? 'aluno' : 'alunos'} com nota`
}

/** Poucos alunos para o número valer sozinho. O corte vem da API; sem ele, não marca. */
export function isSmallSample(students, cut) {
  return Boolean(cut) && students > 0 && students < cut
}

export function smallSampleHelp(cut) {
  return `Menos de ${cut ?? 5} alunos com resultado: um aluno só já muda muito o número.`
}

const HELP = {
  average: () => 'Média das médias dos alunos. A média de cada aluno pesa os pontos de cada avaliação. Aluno sem nota fica de fora.',
  attention: ({ minGrade }) => `Alunos com média abaixo de ${grade(minGrade)}, a média mínima do ano letivo. É sobre a nota: a dificuldade por habilidade aparece no Diagnóstico.`,
  students: () => 'Alunos matriculados nas turmas que você vê. Quem não tem nota no período fica fora da média.',
  graded_students: () => 'Alunos com pelo menos uma nota corrigida no período. São a base da média.',
  without_grade: () => 'Alunos matriculados sem nenhuma nota corrigida no período. Ficam fora da média.',
  difference: () => 'Média do período mais recente menos a do mais antigo, em pontos.',
  unequal_assessments: () => 'Linhas em que os dois períodos têm quantidades diferentes de avaliações. Parte da diferença de média pode vir disso.',
  assessments: () => 'Avaliações do período que contam para a média.',
  exams: () => 'Provas e simulados do período.',
  activities: () => 'Trabalhos e atividades do período.',
  graded: () => 'Envios já corrigidos no período. Os pendentes ainda não entram na média.',
  rate: () => 'Envios corrigidos sobre o total de envios do período.',
  classes: () => 'Turmas ativas que você vê. As encerradas e arquivadas não contam.',
  teachers: () => 'Professores vinculados às turmas que você vê.',
  classes_flagged: () => 'Turmas com alerta de nota ou de queda no período, ou com habilidade em dificuldade ou em hipótese no ano. O PDF mostra em separado só as que têm alerta.',
  difficulty: ({ criteria: c }) => `Acerto abaixo de ${c?.difficulty_below ?? 50}%, com pelo menos ${c?.min_questions ?? 3} questões em ${c?.min_assessments ?? 2} avaliações.`,
  hypothesis: ({ criteria: c }) => `Acerto entre ${c?.difficulty_below ?? 50}% e ${c?.hypothesis_below ?? 70}%, com evidência suficiente. Pode ser dificuldade; falta confirmar.`,
  insufficient_evidence: ({ criteria: c }) => `Menos de ${c?.min_questions ?? 3} questões ou de ${c?.min_assessments ?? 2} avaliações. Ainda não dá para concluir.`,
  adequate: ({ criteria: c }) => `Acerto de ${c?.hypothesis_below ?? 70}% ou mais, com evidência suficiente.`,
  skill_flagged: ({ criteria: c }) => `Alunos com acerto abaixo de ${c?.hypothesis_below ?? 70}% em pelo menos uma habilidade, com evidência suficiente. É sobre habilidade, não sobre a nota.`,
}

/** A explicação do indicador; '' quando ele não tem uma. */
export function explain(id, ctx = {}) {
  return HELP[id]?.(ctx) ?? ''
}
