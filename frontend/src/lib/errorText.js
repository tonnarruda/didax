/**
 * Texto de erro do servidor pronto para a tela: primeira letra maiúscula e
 * ponto final. Mensagens que não explicam nada ("negado") ficam de fora e a
 * tela usa a genérica.
 */
const UNHELPFUL = new Set(['negado', 'forbidden', 'acesso negado'])

export function serverReason(message) {
  const text = String(message ?? '').trim()
  if (!text || UNHELPFUL.has(text.toLowerCase())) return ''
  const sentence = text.charAt(0).toUpperCase() + text.slice(1)
  return /[.!?]$/.test(sentence) ? sentence : `${sentence}.`
}

/** Mensagem do 403 (F0-05): o motivo do servidor ou a genérica. */
export function forbiddenMessage(message) {
  return serverReason(message) || 'Você não tem permissão para isso.'
}
