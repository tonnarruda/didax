/**
 * Endereço por escola: colegio-azul-didax.app-edu.workers.dev é a escola
 * colegio-azul. Qualquer outro host (o geral, o de desenvolvimento) não é de
 * nenhuma escola.
 */
export function schoolSlugFromHost(hostname = '') {
  return /^([a-z0-9](?:[a-z0-9-]*[a-z0-9])?)-didax\./.exec(hostname.toLowerCase())?.[1] ?? ''
}

/** Marca, no endereço certo, que a pessoa veio do endereço de outra escola. */
export const FROM_OTHER_SCHOOL = 'outra-escola'

/**
 * Para onde levar quem entrou pelo endereço de outra escola; '' = está no
 * lugar certo. No endereço geral a pessoa fica onde está.
 */
export function rightSchoolAddress(hostname, schoolURL) {
  if (!schoolURL || !schoolSlugFromHost(hostname)) return ''
  let own
  try {
    own = new URL(schoolURL)
  } catch {
    return ''
  }
  if (own.hostname === hostname.toLowerCase()) return ''
  return `${own.origin}/login?${FROM_OTHER_SCHOOL}=1`
}
