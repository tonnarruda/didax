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
