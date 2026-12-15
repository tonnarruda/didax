/**
 * Link de convite pronto para enviar. Em produção o backend já manda a URL
 * completa (APP_BASE_URL obrigatória); localmente, sem APP_BASE_URL, vem
 * "/convite/…" e completamos com a origem da página.
 */
export function absoluteLink(link, origin) {
  if (!link) return ''
  if (/^https?:\/\//i.test(link)) return link
  return `${origin.replace(/\/$/, '')}/${link.replace(/^\//, '')}`
}
