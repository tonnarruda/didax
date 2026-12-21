/**
 * Notificações (F4-01): para onde o aviso leva e como a data aparece. O
 * aviso gravado traz o link; os antigos, sem link, caem nas regras de antes.
 */
export function notificationTarget(n) {
  if (n?.link) return n.link
  if (n?.id?.startsWith('event-')) return '/calendario'
  if (n?.id?.includes('correction')) return '/correcoes'
  // Pacote de correções do Letramento (só a gestão recebe): a aba do saldo.
  if (n?.id?.startsWith('literacy-pack-')) return '/configuracoes?aba=letramento'
  return ''
}

/**
 * Link para fora do app (ex.: WhatsApp do Didax no aviso de mensalidade em
 * atraso, SPEC-026 AV-07): abre em nova aba, sem o prefixo do papel. Só
 * https, para um link gravado nunca virar `javascript:`.
 */
export function isExternalLink(target) {
  return typeof target === 'string' && /^https:\/\//i.test(target)
}

const pad = (v) => String(v).padStart(2, '0')

/** "hoje, 14:30", "ontem, 09:05" ou "03/12, 16:00". */
export function notificationWhen(iso, now = new Date()) {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const time = `${pad(d.getHours())}:${pad(d.getMinutes())}`
  const day = (x) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime()
  const diff = Math.round((day(now) - day(d)) / 86400000)
  if (diff === 0) return `hoje, ${time}`
  if (diff === 1) return `ontem, ${time}`
  return `${pad(d.getDate())}/${pad(d.getMonth() + 1)}, ${time}`
}
