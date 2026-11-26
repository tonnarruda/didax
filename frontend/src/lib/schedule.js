/**
 * Grade de aulas da turma (P1.0) e datas das aulas de uma unidade (P1.2).
 * Os dias da semana seguem Date#getDay: 0 = domingo … 6 = sábado.
 */

export const WEEKDAYS = [
  { value: 1, short: 'Seg', long: 'segunda' },
  { value: 2, short: 'Ter', long: 'terça' },
  { value: 3, short: 'Qua', long: 'quarta' },
  { value: 4, short: 'Qui', long: 'quinta' },
  { value: 5, short: 'Sex', long: 'sexta' },
  { value: 6, short: 'Sáb', long: 'sábado' },
]

/** "Seg, Qua • 07:30" ou null quando a turma não tem grade. */
export function scheduleLabel(klass) {
  const days = klass?.weekdays ?? []
  if (!days.length) return null
  const names = WEEKDAYS.filter((d) => days.includes(d.value)).map((d) => d.short)
  return `${names.join(', ')} • ${klass.start_time || '07:30'}`
}

/** AAAA-MM-DD de uma data local, sem passar por UTC. */
export function isoDay(date) {
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

function parseDay(iso) {
  const [y, m, d] = String(iso).split('-').map(Number)
  if (!y || !m || !d) return null
  return new Date(y, m - 1, d)
}

/**
 * Próximas `count` datas de aula a partir de `from` (inclusive), nos dias da
 * semana da turma. Para em `until` (inclusive), quando informado: o período
 * do plano anual termina e as aulas não passam dele.
 */
export function lessonDates({ weekdays = [], from, count, until } = {}) {
  const start = parseDay(from)
  const end = until ? parseDay(until) : null
  if (!start || !weekdays.length || !(count > 0)) return []
  const out = []
  const cur = new Date(start)
  // Um ano de busca é teto de segurança contra laço infinito.
  for (let i = 0; i < 366 && out.length < count; i++) {
    if (end && cur > end) break
    if (weekdays.includes(cur.getDay())) out.push(isoDay(cur))
    cur.setDate(cur.getDate() + 1)
  }
  return out
}

/** "seg., 01/06" para listar as datas. */
export function dayLabel(iso) {
  const d = parseDay(iso)
  if (!d) return iso
  return d.toLocaleDateString('pt-BR', { weekday: 'short', day: '2-digit', month: '2-digit' })
}
