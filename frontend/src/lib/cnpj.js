// CNPJ na tela: o backend guarda e confere só os dígitos (SPEC-003 FR-35).

export const cnpjDigits = (s) => (s ?? '').replace(/\D/g, '').slice(0, 14)

/** "11222333000181" → "11.222.333/0001-81"; parcial vai sendo formatado. */
export function formatCNPJ(s) {
  const d = cnpjDigits(s)
  const parts = [d.slice(0, 2), d.slice(2, 5), d.slice(5, 8), d.slice(8, 12), d.slice(12, 14)]
  let out = parts[0]
  if (parts[1]) out += `.${parts[1]}`
  if (parts[2]) out += `.${parts[2]}`
  if (parts[3]) out += `/${parts[3]}`
  if (parts[4]) out += `-${parts[4]}`
  return out
}

/** Verificadores do CNPJ (mesma regra do backend). */
export function validCNPJ(s) {
  const d = cnpjDigits(s)
  if (d.length !== 14 || /^(\d)\1{13}$/.test(d)) return false
  const digit = (n) => {
    const w = n === 12 ? [5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2] : [6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2]
    const sum = w.reduce((acc, x, i) => acc + x * Number(d[i]), 0)
    const r = sum % 11
    return r < 2 ? 0 : 11 - r
  }
  return digit(12) === Number(d[12]) && digit(13) === Number(d[13])
}
