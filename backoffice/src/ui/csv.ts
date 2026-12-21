/** Exportação CSV feita no navegador, só do que a tela já mostra (D-21). */
export interface CsvColumn<T> {
  header: string
  value: (row: T) => string | number | null | undefined
}

function cell(v: string | number | null | undefined): string {
  if (v === null || v === undefined) return ''
  const s = String(v)
  // Evita injeção de fórmula ao abrir no Excel.
  const safe = /^[=+\-@\t\r]/.test(s) ? `'${s}` : s
  return /[";\n,]/.test(safe) ? `"${safe.replace(/"/g, '""')}"` : safe
}

export function toCSV<T>(rows: T[], columns: CsvColumn<T>[]): string {
  const lines = [columns.map((c) => cell(c.header)).join(';')]
  for (const r of rows) lines.push(columns.map((c) => cell(c.value(r))).join(';'))
  return '\uFEFF' + lines.join('\r\n')
}

export function downloadCSV<T>(name: string, rows: T[], columns: CsvColumn<T>[]): void {
  const blob = new Blob([toCSV(rows, columns)], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = name.endsWith('.csv') ? name : `${name}.csv`
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}
