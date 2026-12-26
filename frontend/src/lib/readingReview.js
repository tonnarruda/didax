// Correção por palavra da Fluência Leitora (PRD FL-001 §6.2). Funções puras,
// testadas em readingReview.test.js.

/** Marcação que tira uma palavra a mais que o aluno não disse. */
export const REMOVE = 'remover'

const TEXT_OPS = [
  ['correta', 'Leu certo'],
  ['substituicao', 'Leu outra palavra'],
  ['omissao', 'Pulou'],
]
const EXTRA_OPS = [
  ['adicao', 'Acrescentou'],
  ['repeticao', 'Repetiu'],
  ['autocorrecao', 'Tentou e se corrigiu'],
  [REMOVE, 'Não disse (tirar)'],
]

/** A palavra ouvida, sem a pontuação que o reconhecedor cola nela. */
export const bareWord = (w = '') => w.replace(/^[^\p{L}\p{N}]+|[^\p{L}\p{N}]+$/gu, '')

/** Marcações possíveis: palavra do texto e palavra a mais têm listas diferentes. */
export const wordOptions = (word) => (word.ref ? TEXT_OPS : EXTRA_OPS)

/** A palavra com a correção ainda não salva. */
export function preview(word, edit) {
  if (!edit) return word
  const read = edit.op === 'correta' ? word.ref : edit.op === 'omissao' ? undefined : edit.op === 'substituicao' ? edit.read : word.read
  return { op: edit.op, ref: word.ref, read }
}

/** A correção muda alguma coisa? Confirmar uma palavra duvidosa também conta. */
export function changes(word, edit) {
  if (edit.op !== word.op) return true
  if (edit.op === 'substituicao') return edit.read.trim() !== bareWord(word.read)
  return edit.op === 'correta' && !!word.accent_doubt
}

/** Lista para a API, sem as correções que não mudam nada. */
export const editsToSend = (alignment, edits) =>
  Object.entries(edits)
    .map(([i, e]) => [Number(i), e])
    .filter(([i, e]) => changes(alignment[i], e))
    .map(([index, e]) => ({ index, op: e.op, read: e.op === 'substituicao' ? e.read.trim() : '' }))

/** Troca sem a palavra lida não pode ser salva. */
export const incomplete = (edits) => Object.values(edits).some((e) => e.op === 'substituicao' && !e.read.trim())

/** O que substituiu uma versão anterior da leitura. */
export const VERSION_CAUSE = { nova_analise: 'nova análise', nova_gravacao: 'nova gravação' }
/** Situação em que a versão estava quando foi guardada. */
export const VERSION_STATUS = { completed: 'Em revisão', published: 'Publicada', rejected: 'Rejeitada' }

/** Situação na lista do professor, com o que a versão nova está esperando. */
export function attemptStatus(t) {
  if (t.reanalyzing) return 'Analisando de novo'
  if (t.rerecording) return 'Aguardando nova gravação'
  return { in_progress: 'Gravando', submitted: 'Enviada', completed: 'Medida, aguardando revisão', published: 'Publicada', rejected: 'Rejeitada', failed: 'Falhou' }[t.status]
}

const DAY = 24 * 60 * 60 * 1000

/** Tempo de espera na fila: "hoje", "há 1 dia", "há 12 dias". */
export function waitingFor(iso, now = Date.now()) {
  const days = Math.floor((now - new Date(iso).getTime()) / DAY)
  if (days < 1) return 'há menos de 1 dia'
  return days === 1 ? 'há 1 dia' : `há ${days} dias`
}

const count = (n, one, many) => `${n} ${n === 1 ? one : many}`

/** Resumo da conferência por amostragem, em frases. */
export function sampleSummary(s) {
  const out = [s.undrawn ? `${count(s.undrawn, 'leitura aprovada ainda não passou', 'leituras aprovadas ainda não passaram')} por sorteio.` : 'Nenhuma leitura aprovada nova para sortear.']
  if (s.done) out.push(`${count(s.done, 'conferida', 'conferidas')}.`)
  if (s.dropped) out.push(`${count(s.dropped, 'sorteada foi rejeitada', 'sorteadas foram rejeitadas')} pelo professor.`)
  if (s.expired) out.push(`${count(s.expired, 'aprovada ficou', 'aprovadas ficaram')} sem sorteio e já não ${s.expired === 1 ? 'tem' : 'têm'} áudio para ouvir.`)
  return out.join(' ')
}

const AROUND = 0.4 // s de folga: o corte seco não deixa ouvir a palavra
const BESIDE = 1.5 // s ouvidos quando só há uma palavra vizinha

/**
 * Trecho da gravação com a palavra i, em segundos. A palavra pulada não tem
 * tempo: toca da anterior à seguinte, onde ela deveria estar.
 */
export function clipOf(alignment, i) {
  const timed = (w) => w?.end != null
  const w = alignment[i]
  if (timed(w)) return { from: Math.max(0, w.start - AROUND), to: w.end + AROUND }
  const before = alignment.slice(0, i).findLast(timed)
  const after = alignment.slice(i + 1).find(timed)
  if (!before && !after) return null
  return { from: Math.max(0, before ? before.start - AROUND : after.start - BESIDE), to: after ? after.end + AROUND : before.end + BESIDE }
}

const NOTE = {
  correta: () => 'leu certo',
  substituicao: (w) => `leu “${bareWord(w.read)}”`,
  omissao: () => 'pulou',
  adicao: () => 'acrescentou',
  repeticao: () => 'repetiu',
  autocorrecao: () => 'tentou e se corrigiu',
}

/** O que foi marcado na palavra, em texto (não depende de cor nem de mouse). */
export const wordNotes = (w) =>
  [
    w.accent_doubt ? `confira o acento: o sistema ouviu “${bareWord(w.read)}”` : NOTE[w.op]?.(w),
    w.hesitation && 'pausa longa antes desta palavra',
    w.low_recognition && 'o sistema não ouviu bem',
  ]
    .filter(Boolean)
    .join('; ')

const LEGEND = [
  ['substituicao', 'Trocou'],
  ['omissao', 'Pulou'],
  ['adicao', 'Acrescentou'],
  ['repeticao', 'Repetiu ou se corrigiu'],
]

/** Legenda só com as marcações que aparecem na leitura. */
export function legendOf(alignment) {
  const ops = new Set(alignment.map((w) => (w.op === 'autocorrecao' ? 'repeticao' : w.op)))
  const out = LEGEND.filter(([op]) => ops.has(op))
  if (alignment.some((w) => w.accent_doubt)) out.push(['accent', 'Confira o acento'])
  if (alignment.some((w) => w.low_recognition)) out.push(['low', 'O sistema não ouviu bem'])
  return out
}

/** A leitura seguinte da fila, dando a volta no fim; null se não há outra. */
export function nextInQueue(items = [], id) {
  const at = items.findIndex((it) => it.attempt_id === id)
  return [...items.slice(at + 1), ...items.slice(0, Math.max(at, 0))][0] ?? null
}
