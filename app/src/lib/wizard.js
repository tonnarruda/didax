/** Regras do assistente de criação do plano. */

export const WIZARD_STEPS = [
  { id: 'briefing', label: 'Briefing essencial' },
  { id: 'refine', label: 'Alinhamento com Tuco' },
  { id: 'generate', label: 'Geração do plano' },
]

export const WIZARD_SCOPES = [
  { value: 'aula', label: 'Aula', hint: 'Etapas e atividades' },
  { value: 'bimestre', label: 'Bimestre', hint: 'Unidades de um bimestre' },
  { value: 'trimestre', label: 'Trimestre', hint: 'Unidades de um trimestre' },
  { value: 'semestre', label: 'Semestre', hint: 'Unidades de um semestre' },
  { value: 'ano', label: 'Ano', hint: 'O ano letivo inteiro' },
]

export const MAX_WIZARD_FILE_BYTES = 12 * 1024 * 1024

/** O briefing só avança com disciplina, série e tema — ou resumo, no livro. */
export function wizardCanAdvance(step, form = {}) {
  if (step !== 0) return true
  if (!String(form.subject ?? '').trim() || !String(form.grade ?? '').trim()) return false
  if (form.base === 'livro') return Boolean(String(form.book_summary ?? '').trim())
  return Boolean(String(form.theme ?? '').trim())
}

export const WIZARD_SUBJECTS = [
  'Matemática',
  'Português',
  'História',
  'Ciências',
  'Geografia',
  'Inglês',
  'Arte',
  'Educação Física',
  'Biologia',
  'Ensino Religioso',
]

export const WIZARD_DURATIONS = [30, 45, 50, 100, 120, 150]

const EXAMPLES = {
  Matemática: {
    theme: 'Frações equivalentes',
    methodology: 'Aula dialogada com material concreto',
    learning_objectives: 'Reconhecer que frações diferentes podem representar a mesma quantidade e comparar frações usando material concreto.',
    class_context: 'Turma participativa; parte dos alunos ainda confunde numerador e denominador.',
  },
  Português: {
    theme: 'Elementos da narrativa',
    methodology: 'Leitura compartilhada e conversa',
    learning_objectives: 'Identificar narrador, personagens, tempo, espaço e enredo em um conto curto.',
    class_context: 'Alunos leem bem em voz alta, mas têm dificuldade em produzir resumos.',
  },
  Ciências: {
    theme: 'Ciclo da água',
    methodology: 'Investigação com experimento simples',
    learning_objectives: 'Explicar as etapas do ciclo da água e relacioná-las a fenômenos do cotidiano.',
    class_context: 'A escola tem pátio com plantas e uma pia disponível para experimentos simples.',
  },
  História: {
    theme: 'Revolução Industrial',
    methodology: 'Debate com fontes',
    learning_objectives: 'Relacionar as mudanças no trabalho durante a Revolução Industrial com o cotidiano atual.',
    class_context: 'Turma gosta de debates; há alunos com TDAH que se beneficiam de atividades curtas.',
  },
  Geografia: {
    theme: 'Leitura de mapas e escalas',
    methodology: 'Leitura de mapas impressos',
    learning_objectives: 'Ler a escala de um mapa e calcular distâncias reais entre dois pontos.',
    class_context: 'Sala com projetor; alunos têm acesso a mapas impressos do município.',
  },
}

/** Briefing de exemplo para o professor ver o fluxo antes de escrever. */
export function wizardExample(subject) {
  return EXAMPLES[subject] ?? {
    theme: `Introdução a um tema central de ${subject}`,
    methodology: 'Aula dialogada',
    learning_objectives: `Compreender e aplicar um conceito fundamental de ${subject} em situações do cotidiano.`,
    class_context: 'Turma heterogênea; alguns alunos precisam de apoio visual.',
  }
}

/** Recusa arquivo acima do teto do legado. */
export function wizardFileError(file) {
  if (!file) return ''
  return file.size > MAX_WIZARD_FILE_BYTES ? 'O arquivo passa de 12 MB.' : ''
}

function briefingAnswers(form = {}) {
  const answers = [...(form.answers ?? [])]
  if (String(form.learning_objectives ?? '').trim()) answers.push(`Objetivos: ${form.learning_objectives.trim()}`)
  if (String(form.class_context ?? '').trim()) answers.push(`Contexto da turma: ${form.class_context.trim()}`)
  if (String(form.knowledge_objects ?? '').trim()) answers.push(`Objetos de conhecimento: ${form.knowledge_objects.trim()}`)
  if (String(form.book_summary ?? '').trim()) answers.push(`Livro: ${form.book_summary.trim()}`)
  if (form.ref_file?.name) answers.push(`Material de referência: ${form.ref_file.name}`)
  if ((form.skills ?? []).length) answers.push(`BNCC: ${form.skills.map((skill) => skill.code).join(', ')}`)
  return answers
}

/** Corpo da geração no contrato da API nova. */
export function wizardGenerateBody(form = {}) {
  const theme = String(form.theme ?? '').trim() || String(form.book_title ?? '').trim() || String(form.book_summary ?? '').trim()
  return {
    subject: form.subject ?? '',
    grade: form.grade ?? '',
    theme,
    duration: Number(form.duration) || 50,
    methodology: form.methodology ?? '',
    answers: briefingAnswers(form),
  }
}
