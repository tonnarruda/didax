/**
 * Planilha que o Excel em português abre direto: BOM e separador ";". Texto
 * que começa como fórmula leva um apóstrofo: nome de aluno não é comando.
 */
function cell(v) {
  if (typeof v === 'number') return String(v).replace('.', ',')
  let s = String(v ?? '')
  if (/^[=+\-@\t\r]/.test(s)) s = `'${s}`
  return /[;"\r\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s
}

export function toCSV(rows) {
  return '\uFEFF' + rows.map((r) => r.map(cell).join(';')).join('\r\n')
}

export function downloadCSV(name, rows) {
  const url = URL.createObjectURL(new Blob([toCSV(rows)], { type: 'text/csv;charset=utf-8' }))
  const a = document.createElement('a')
  a.href = url
  a.download = `${name.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/[^a-z0-9]+/g, '-').replace(/-$/, '')}.csv`
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
