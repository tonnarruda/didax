/** Endereços de didaxedu.app que não são de escola (backend: reservedSlugs). */
const RESERVED = new Set(['www', 'app', 'api', 'admin', 'backoffice'])

/**
 * Endereço por escola: colegio-azul.didaxedu.app é a escola colegio-azul. O
 * endereço antigo (colegio-azul-didax.app-edu.workers.dev) segue valendo na
 * transição. Qualquer outro host (o geral, o de desenvolvimento) não é de
 * nenhuma escola.
 */
export function schoolSlugFromHost(hostname = '') {
  const host = hostname.toLowerCase()
  const slug =
    /^([a-z0-9](?:[a-z0-9-]*[a-z0-9])?)\.didaxedu\.app$/.exec(host)?.[1] ??
    /^([a-z0-9](?:[a-z0-9-]*[a-z0-9])?)-didax\./.exec(host)?.[1] ??
    ''
  return RESERVED.has(slug) ? '' : slug
}

/** Marca, no endereço certo, que a pessoa veio do endereço de outra escola. */
export const FROM_OTHER_SCHOOL = 'outra-escola'

/**
 * Para onde levar quem entrou pelo endereço de outra escola; '' = está no
 * lugar certo. No endereço geral a pessoa fica onde está.
 */
export function rightSchoolAddress(hostname, schoolURL) {
  const slug = schoolSlugFromHost(hostname)
  if (!schoolURL || !slug) return ''
  let own
  try {
    own = new URL(schoolURL)
  } catch {
    return ''
  }
  // Mesma escola, no endereço novo ou no antigo: já está no lugar certo.
  if (schoolSlugFromHost(own.hostname) === slug) return ''
  return `${own.origin}/login?${FROM_OTHER_SCHOOL}=1`
}
