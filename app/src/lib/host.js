/**
 * Lê o host do navegador e diz se é escola, admin de suporte ou desconhecido.
 * A porta não entra na decisão.
 */

const reserved = new Set(['admin', 'www', 'api', 'backoffice'])
const slugPattern = /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$/

export function parseHost(raw) {
  const value = String(raw ?? '')
    .trim()
    .toLowerCase()
    .replace(/:\d+$/, '')

  if (value === 'admin.localhost') return { kind: 'admin', slug: '' }

  if (!value.endsWith('.localhost')) return { kind: 'unknown', slug: '' }
  const slug = value.slice(0, -'.localhost'.length)
  if (!slug || slug.includes('.') || reserved.has(slug) || !slugPattern.test(slug)) {
    return { kind: 'unknown', slug: '' }
  }
  return { kind: 'school', slug }
}
