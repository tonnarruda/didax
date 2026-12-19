import { stageOfGrade } from './schoolStage.js'

/**
 * Busca do seletor de habilidades BNCC: a mesma regra do assistente de plano
 * de aula (WizardModal). Ao abrir, a lista do recorte disciplina + série já
 * carrega sem digitar nada; uma letra só não busca; o resto espera 250 ms.
 *
 * Devolve null quando não há o que buscar.
 */
export function bnccSearch({ query = '', subject = '', grade = '', stage = '' } = {}) {
  if (!String(subject).trim() || !String(grade).trim()) return null
  const q = String(query).trim()
  if (q.length === 1) return null
  const etapa = stage || stageOfGrade(grade)
  return {
    q,
    delay: q ? 250 : 0,
    // Infantil: a etapa inteira (93 objetivos), não só os primeiros.
    options: { stage: etapa || undefined, subject, grade, limit: etapa === 'EI' ? 100 : 40 },
  }
}

/** Liga ou desliga uma habilidade da lista de códigos, sem repetir. */
export function toggleCode(codes = [], code) {
  if (!code) return codes
  return codes.includes(code) ? codes.filter((c) => c !== code) : [...codes, code]
}

/**
 * Código BNCC digitado na busca (EF05MA03, EI03EF01, EM13MAT101), em maiúsculas
 * e sem espaços; '' quando o texto não tem cara de código. Serve para oferecer
 * "Vincular mesmo assim" a uma habilidade fora da disciplina ou da série.
 */
export function typedCode(query = '') {
  const code = String(query).replace(/\s+/g, '').toUpperCase()
  return /^E[IFM]\d{2}[A-Z]{2,3}\d{2,3}$/.test(code) ? code : ''
}
