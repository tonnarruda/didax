/**
 * CSV gerado no cliente a partir do que a tela mostra, no formato do Excel em
 * português: BOM, ";" e vírgula decimal (igual ao /fair-use.csv do backend).
 */
export function csvCell(v: unknown): string {
  const s = String(v ?? '')
  // Evita fórmula no Excel ao abrir texto vindo do cadastro (=, +, -, @).
  const safe = /^[=+\-@]/.test(s) && !/^-?\d/.test(s) ? `'${s}` : s
  return /[";\r\n]/.test(safe) ? `"${safe.replace(/"/g, '""')}"` : safe
}

export function toCsv(header: string[], rows: unknown[][]): string {
  const lines = [header, ...rows].map((r) => r.map(csvCell).join(';'))
  return `﻿${lines.join('\r\n')}\r\n`
}

/** Centavos → "1234,56". */
export const csvReais = (cents: number | null | undefined) => (cents == null ? '' : (cents / 100).toFixed(2).replace('.', ','))
/** Micro-dólares → "12,3456". */
export const csvUSD = (micro: number | null | undefined) => (micro == null ? '' : (micro / 1e6).toFixed(4).replace('.', ','))

export function saveCsv(content: string, filename: string): void {
  const url = URL.createObjectURL(new Blob([content], { type: 'text/csv;charset=utf-8' }))
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}
