// Pacotes de correções do Letramento, para a gestão (coordenação, direção e
// administração). 1 correção = 1 texto de aluno corrigido pela IA. O professor
// nunca vê estes números. Funções puras, testadas em literacyPacks.test.js.

/** Texto quando a escola não tem correção disponível. */
export const NO_PACK_MESSAGE =
  'A escola está sem correções do Letramento. As redações enviadas aguardam até a Didax liberar um novo pacote.'

const int = (n) => (Number.isFinite(n) ? n : 0).toLocaleString('pt-BR')

/** "1 correção", "1.000 correções". */
export function correctionsLabel(n) {
  const v = Number.isFinite(n) ? n : 0
  return `${int(v)} ${v === 1 ? 'correção' : 'correções'}`
}

/** "880 correções vencem em 01/06/2027" (singular: "vence"). */
function expiryLabel(n, date) {
  return `${correctionsLabel(n)} ${n === 1 ? 'vence' : 'vencem'} em ${date}`
}

/** Data do pacote em dd/mm/aaaa, no fuso de quem vê. */
export function packDate(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit', year: 'numeric' })
}

/** Situação do pacote, para a etiqueta da linha. */
export function packStatus(p, now = new Date()) {
  if (p?.expired) return { key: 'expired', label: 'Vencido', tone: 'neutral' }
  if (p?.starts_at && new Date(p.starts_at) > now) return { key: 'future', label: 'A partir de ' + packDate(p.starts_at), tone: 'neutral' }
  if ((p?.remaining ?? 0) <= 0) return { key: 'used', label: 'Esgotado', tone: 'neutral' }
  return { key: 'active', label: 'Em uso', tone: 'teal' }
}

/**
 * Resumo de GET /v1/literacy/packs para o cartão: o saldo, o próximo
 * vencimento (com quantas vencem nele) e as linhas dos pacotes, os válidos
 * primeiro e, entre eles, o que vence antes.
 */
export function packsView(data, now = new Date()) {
  const remaining = Math.max(0, data?.remaining ?? 0)
  const packs = Array.isArray(data?.packs) ? data.packs : []
  const rows = packs
    .map((p) => ({
      id: p.id,
      name: p.name || 'Pacote de correções',
      usage: `${int(p.used ?? 0)} de ${int(p.corrections ?? 0)} usadas`,
      validity: [packDate(p.starts_at), packDate(p.expires_at)].filter(Boolean).join(' a '),
      status: packStatus(p, now),
      expiresAt: p.expires_at ? new Date(p.expires_at).getTime() : Infinity,
    }))
    .sort((a, b) => Number(a.status.key === 'expired') - Number(b.status.key === 'expired') || a.expiresAt - b.expiresAt)
    .map(({ expiresAt: _expiresAt, ...r }) => r)
  const next = remaining > 0 && data?.next_expiry ? packDate(data.next_expiry) : ''
  return {
    empty: remaining === 0,
    remaining: correctionsLabel(remaining),
    // { date, count, text }: a data, quantas vencem nela e a frase inteira.
    nextExpiry: next
      ? { date: next, count: correctionsLabel(data.next_expiry_remaining ?? 0), text: expiryLabel(data.next_expiry_remaining ?? 0, next) }
      : null,
    rows,
  }
}
