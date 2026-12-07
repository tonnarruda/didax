/**
 * Regras do editor e da partida do quiz ao vivo (SPEC-020), sem React: o que
 * dá para testar com node --test fica aqui.
 */

export const TIME_LIMITS = [5, 10, 20, 30, 60, 90]
export const DEFAULT_TIME = 20
export const MAX_QUESTIONS = 50
export const MAX_PROMPT = 300
export const MAX_CHOICE = 120
export const MAX_CHOICES = 4
export const MIN_CHOICES = 2
export const TRUE_FALSE = ['Verdadeiro', 'Falso']

export const QUESTION_TYPES = [
  { value: 'quiz', label: 'Múltipla escolha' },
  { value: 'true_false', label: 'Verdadeiro ou falso' },
  { value: 'poll', label: 'Enquete' },
]

export const typeLabel = (type) => QUESTION_TYPES.find((t) => t.value === type)?.label ?? type

/**
 * Alternativas: cor da paleta do Didax + forma + letra. Nunca só a cor
 * (acessibilidade, SPEC-020 seção 5).
 */
export const CHOICE_STYLES = [
  { letter: 'A', shape: 'triangle', color: '#5138cd', name: 'triângulo' },
  { letter: 'B', shape: 'circle', color: '#0f8f7e', name: 'círculo' },
  { letter: 'C', shape: 'square', color: '#b45309', name: 'quadrado' },
  { letter: 'D', shape: 'star', color: '#be185d', name: 'estrela' },
]

export const MODES = [
  { value: 'classic', label: 'Clássico', description: 'Cada aluno joga por si. Acerto e rapidez dão pontos; pódio com os três primeiros.' },
  { value: 'teams', label: 'Times', description: 'Cada aluno responde no próprio celular; o time soma a média dos pontos dos membros.' },
  { value: 'no_points', label: 'Sem pontos', description: 'Sem placar: só a distribuição das respostas. Bom para diagnóstico e turma tímida.' },
  { value: 'survival', label: 'Sobrevivência', description: 'Errou, sai e passa a assistir. Rodada curta para revisar o conteúdo.' },
]

/**
 * Modos oferecidos na tela "Como vai ser a partida?" (decisão de produto de
 * 07/12/2026): só Clássico e Times. Sem pontos e Sobrevivência seguem no
 * backend e nos rótulos (partidas antigas), mas não se abrem mais pela tela.
 */
export const SETUP_MODES = MODES.filter((m) => m.value === 'classic' || m.value === 'teams')

export const modeLabel = (mode) => MODES.find((m) => m.value === mode)?.label ?? mode

/**
 * ID de pergunta gerado no cliente. O servidor aceita qualquer ID único no
 * quiz: com o ID nascendo aqui, o salvamento automático não troca o ID de uma
 * pergunta que estava sendo salva (a seleção do editor não pula).
 */
export function newQuestionId() {
  const rnd = globalThis.crypto?.randomUUID?.() ?? `${Date.now().toString(36)}${Math.random().toString(36).slice(2)}`
  return `qq_c${rnd.replace(/-/g, '').slice(0, 16)}`
}

/** Pergunta nova em branco, do tipo pedido. */
export function blankQuestion(type = 'quiz', timeLimit = DEFAULT_TIME) {
  const id = newQuestionId()
  if (type === 'true_false') return { id, type, prompt: '', choices: [...TRUE_FALSE], correct: 0, time_limit: timeLimit, image_id: '', skill_codes: [] }
  if (type === 'poll') return { id, type, prompt: '', choices: ['', ''], correct: null, time_limit: timeLimit, image_id: '', skill_codes: [] }
  return { id, type: 'quiz', prompt: '', choices: ['', '', '', ''], correct: 0, time_limit: timeLimit, image_id: '', skill_codes: [] }
}

/**
 * Troca o tipo de uma pergunta. De/para verdadeiro ou falso as alternativas
 * são descartadas (QZ-03); por isso o editor confirma antes. Enquete nunca tem
 * correta.
 */
export function changeType(q, type) {
  if (q.type === type) return q
  if (type === 'true_false') return { ...q, type, choices: [...TRUE_FALSE], correct: 0 }
  if (q.type === 'true_false') {
    return { ...q, type, choices: type === 'poll' ? ['', ''] : ['', '', '', ''], correct: type === 'poll' ? null : 0 }
  }
  if (type === 'poll') return { ...q, type, correct: null }
  return { ...q, type, correct: 0 }
}

/** A troca de tipo apaga texto que o professor escreveu? */
export function typeChangeLosesText(q, type) {
  if (q.type === type) return false
  const touchesTF = type === 'true_false' || q.type === 'true_false'
  return touchesTF && q.type !== 'true_false' && q.choices.some((c) => c.trim() !== '')
}

export function setChoice(q, index, text) {
  const choices = q.choices.map((c, i) => (i === index ? text : c))
  return { ...q, choices }
}

export function addChoice(q) {
  if (q.type === 'true_false' || q.choices.length >= MAX_CHOICES) return q
  return { ...q, choices: [...q.choices, ''] }
}

/** Remove a alternativa; a correta acompanha a posição. */
export function removeChoice(q, index) {
  if (q.type === 'true_false' || q.choices.length <= MIN_CHOICES) return q
  const choices = q.choices.filter((_, i) => i !== index)
  let correct = q.correct
  if (correct !== null && correct !== undefined) {
    if (correct === index) correct = 0
    else if (correct > index) correct -= 1
  }
  return { ...q, choices, correct }
}

export function markCorrect(q, index) {
  if (q.type === 'poll') return q
  return { ...q, correct: index }
}

/** "Aplicar o tempo a todas" (QZ-03). */
export function applyTimeToAll(questions, seconds) {
  return questions.map((q) => ({ ...q, time_limit: seconds }))
}

export function moveQuestion(questions, from, to) {
  if (to < 0 || to >= questions.length || from === to) return questions
  const out = [...questions]
  const [item] = out.splice(from, 1)
  out.splice(to, 0, item)
  return out
}

/** Duplica logo depois da original, com ID novo. */
export function duplicateQuestion(questions, index) {
  if (questions.length >= MAX_QUESTIONS) return questions
  const copy = { ...questions[index], id: newQuestionId(), choices: [...questions[index].choices], skill_codes: [...(questions[index].skill_codes ?? [])] }
  return [...questions.slice(0, index + 1), copy, ...questions.slice(index + 1)]
}

export function removeQuestion(questions, index) {
  if (questions.length <= 1) return questions
  return questions.filter((_, i) => i !== index)
}

/** Problemas do servidor agrupados por pergunta: { 0: ['prompt', …], quiz: [...] }. */
export function problemsByQuestion(problems = []) {
  const out = {}
  for (const p of problems) {
    const key = p.question < 0 ? 'quiz' : p.question
    out[key] = [...(out[key] ?? []), p.field]
  }
  return out
}

const PROBLEM_TEXT = {
  prompt: 'falta o enunciado',
  correct: 'marque a resposta certa',
  questions: 'o quiz precisa de ao menos uma pergunta',
}

/** Texto curto do que falta numa pergunta (para o ponto vermelho do editor). */
export function problemText(fields = []) {
  const parts = new Set(fields.map((f) => (f.startsWith('choices') ? 'falta texto em alternativa' : PROBLEM_TEXT[f] ?? f)))
  return [...parts].join('; ')
}

/** O que vai no PATCH: só os campos do contrato (QuizQuestion). */
export function toPayload(q) {
  return {
    id: q.id || '',
    type: q.type,
    prompt: q.prompt,
    choices: q.choices,
    correct: q.type === 'poll' ? null : q.correct,
    time_limit: q.time_limit,
    image_id: q.image_id || '',
    skill_codes: q.skill_codes ?? [],
  }
}

// ---------------------------------------------------------------- partida --

/**
 * Diferença entre o relógio do servidor e o do aparelho, em ms. O prazo da
 * pergunta é do servidor (princípio 1): o contador local só o mostra.
 */
export function clockOffset(serverTime, now = Date.now()) {
  const t = Date.parse(serverTime)
  return Number.isFinite(t) ? t - now : 0
}

/** Segundos que faltam até o prazo, arredondados para cima, nunca negativos. */
export function secondsLeft(deadline, offset = 0, now = Date.now()) {
  const d = Date.parse(deadline)
  if (!Number.isFinite(d)) return 0
  return Math.max(0, Math.ceil((d - (now + offset)) / 1000))
}

/** Percentual de cada alternativa na distribuição da revelação. */
export function distributionPercents(distribution = []) {
  const total = distribution.reduce((a, b) => a + b, 0)
  return distribution.map((n) => (total ? Math.round((n / total) * 100) : 0))
}

/** Código de 6 dígitos, com espaço no meio para ler no projetor: "482 913". */
export function formatCode(code = '') {
  return code.length === 6 ? `${code.slice(0, 3)} ${code.slice(3)}` : code
}

/** Só os dígitos do código digitado (o aluno cola "482 913" ou "482-913"). */
export function cleanCode(raw = '') {
  return raw.replace(/\D/g, '').slice(0, 6)
}

export function joinURL(code, origin = globalThis.location?.origin ?? '') {
  return `${origin}/jogar/${code}`
}

export function ordinal(n) {
  return `${n}º`
}

// --------------------------------------------------------------------- SSE --

/**
 * Leitor incremental de SSE: recebe pedaços de texto e devolve os eventos
 * completos ({ event, data }); o resto fica guardado até o próximo pedaço.
 */
export function createSSEParser() {
  let buffer = ''
  return (chunk) => {
    buffer += chunk
    const events = []
    let cut
    while ((cut = buffer.indexOf('\n\n')) >= 0) {
      const raw = buffer.slice(0, cut)
      buffer = buffer.slice(cut + 2)
      let event = 'message'
      let data = ''
      for (const line of raw.split('\n')) {
        if (line.startsWith('event: ')) event = line.slice(7)
        else if (line.startsWith('data: ')) data += line.slice(6)
      }
      let parsed = null
      try {
        parsed = data ? JSON.parse(data) : null
      } catch {
        parsed = null
      }
      events.push({ event, data: parsed })
    }
    return events
  }
}

/** Espera antes de reconectar o stream: 1 s, 2 s, 4 s… até 10 s. */
export function reconnectDelay(attempt) {
  return Math.min(10_000, 1000 * 2 ** Math.max(0, attempt))
}
