// Contraste WCAG 2.x entre duas cores hex (SPEC-005 NF-15).

/** Luminância relativa de "#rrggbb". */
export function luminance(hex) {
  const m = /^#([0-9a-f]{6})$/i.exec(hex.trim())
  if (!m) throw new Error(`cor inválida: ${hex}`)
  const [r, g, b] = [0, 2, 4].map((i) => parseInt(m[1].slice(i, i + 2), 16) / 255)
  const lin = (c) => (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4)
  return 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b)
}

/** Razão de contraste (1 a 21). */
export function contrast(a, b) {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x)
  return (hi + 0.05) / (lo + 0.05)
}

/**
 * Lê os tokens de cor de um CSS (`--nome: #hex` ou `--nome: var(--outro)`) e
 * devolve o hex final de cada um.
 */
export function parseColorTokens(css) {
  const raw = {}
  for (const m of css.matchAll(/--([a-z0-9-]+):\s*([^;]+);/gi)) raw[m[1]] = m[2].trim()
  const out = {}
  const resolve = (name, seen = new Set()) => {
    if (seen.has(name)) throw new Error(`token circular: ${name}`)
    seen.add(name)
    const v = raw[name]
    if (v === undefined) return undefined
    const ref = /^var\(--([a-z0-9-]+)\)$/i.exec(v)
    if (ref) return resolve(ref[1], seen)
    return /^#[0-9a-f]{6}$/i.test(v) ? v.toLowerCase() : undefined
  }
  for (const name of Object.keys(raw)) {
    const v = resolve(name)
    if (v) out[name] = v
  }
  return out
}
