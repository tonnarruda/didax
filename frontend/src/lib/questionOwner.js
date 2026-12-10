/**
 * Banco de questões por disciplina: o professor vê também as questões dos
 * colegas que dão a mesma disciplina. Só o autor edita e exclui.
 */

/** A questão é de quem está vendo? Resposta antiga, sem o campo, conta como sim. */
export function isMine(q) {
  return q?.mine !== false
}

/** "De Prof. Ana" para a questão de um colega; vazio para as próprias. */
export function authorLabel(q) {
  if (isMine(q)) return ''
  return q.owner_name ? `De ${q.owner_name}` : 'De um colega'
}
