/**
 * Cálculos da agenda (visões Semana e Mês): datas da grade, eventos de cada
 * dia e posição dos blocos na grade de horários. Tudo no fuso do navegador;
 * a semana começa no domingo.
 */

const DAY_MS = 24 * 60 * 60 * 1000

export function startOfDay(d) {
  const out = new Date(d)
  out.setHours(0, 0, 0, 0)
  return out
}

export function addDays(d, n) {
  const out = new Date(d)
  out.setDate(out.getDate() + n)
  return out
}

export function sameDay(a, b) {
  return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate()
}

/** Domingo da semana da data. */
export function startOfWeek(d) {
  const s = startOfDay(d)
  return addDays(s, -s.getDay())
}

/** Os 7 dias (domingo a sábado) da semana da data. */
export function weekDays(d) {
  const s = startOfWeek(d)
  return Array.from({ length: 7 }, (_, i) => addDays(s, i))
}

/** As 6 semanas (42 dias) que cobrem o mês da data, do domingo ao sábado. */
export function monthGrid(d) {
  const first = new Date(d.getFullYear(), d.getMonth(), 1)
  const s = startOfWeek(first)
  return Array.from({ length: 42 }, (_, i) => addDays(s, i))
}

/** Intervalo [from, to) buscado na API para a visão. */
export function rangeFor(view, anchor) {
  if (view === 'week' || view === 'list') {
    const from = startOfWeek(anchor)
    return { from, to: addDays(from, 7) }
  }
  const days = monthGrid(anchor)
  return { from: days[0], to: addDays(days[41], 1) }
}

/** Avança ou volta uma semana ou um mês. */
export function shift(view, anchor, dir) {
  if (view === 'week' || view === 'list') return addDays(anchor, 7 * dir)
  return new Date(anchor.getFullYear(), anchor.getMonth() + dir, 1)
}

const cap = (s) => s.charAt(0).toUpperCase() + s.slice(1)

/** "Novembro de 2026"; na semana que cruza meses, "Nov. – dez. de 2026". */
export function titleFor(view, anchor) {
  if (view === 'month') {
    return cap(anchor.toLocaleDateString('pt-BR', { month: 'long', year: 'numeric' }))
  }
  const days = weekDays(anchor)
  const a = days[0]
  const b = days[6]
  if (a.getMonth() === b.getMonth()) {
    return cap(a.toLocaleDateString('pt-BR', { month: 'long', year: 'numeric' }))
  }
  const short = (d) => d.toLocaleDateString('pt-BR', { month: 'short' })
  if (a.getFullYear() === b.getFullYear()) return `${cap(short(a))} – ${short(b)} de ${b.getFullYear()}`
  return `${cap(short(a))} de ${a.getFullYear()} – ${short(b)} de ${b.getFullYear()}`
}

/** Evento que dura um dia inteiro ou mais: vai para a faixa do topo. */
export function isAllDay(ev) {
  return new Date(ev.ends_at) - new Date(ev.starts_at) >= DAY_MS
}

/** "6 – 12 de dez. de 2026": a semana exata, para a lista (sem a grade, o mês não basta). */
export function weekRangeLabel(anchor) {
  const [a, , , , , , b] = weekDays(anchor)
  const month = (d) => d.toLocaleDateString('pt-BR', { month: 'short' })
  if (a.getFullYear() !== b.getFullYear()) {
    return `${a.getDate()} de ${month(a)} de ${a.getFullYear()} – ${b.getDate()} de ${month(b)} de ${b.getFullYear()}`
  }
  if (a.getMonth() !== b.getMonth()) return `${a.getDate()} de ${month(a)} – ${b.getDate()} de ${month(b)} de ${b.getFullYear()}`
  return `${a.getDate()} – ${b.getDate()} de ${month(b)} de ${b.getFullYear()}`
}

/** Dias da semana que têm evento, com os eventos de cada um: a visão Lista. */
export function agendaDays(events, anchor) {
  return weekDays(anchor)
    .map((day) => ({ day, events: eventsOnDay(events, day) }))
    .filter((d) => d.events.length > 0)
}

/**
 * Novo fim quando o início muda no formulário: mantém a duração que estava
 * (sem isso, adiantar o início deixa o fim para trás e o envio falha).
 * Entradas e saída no formato do datetime-local ("2026-12-09T14:00").
 */
export function followEnd(prevStart, prevEnd, nextStart) {
  const toLocal = (d) => {
    const pad = (n) => String(n).padStart(2, '0')
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
  }
  const next = new Date(nextStart)
  if (Number.isNaN(next.getTime())) return prevEnd
  const a = new Date(prevStart)
  const b = new Date(prevEnd)
  const duration = !Number.isNaN(a.getTime()) && !Number.isNaN(b.getTime()) && b > a ? b - a : 60 * 60 * 1000
  return toLocal(new Date(next.getTime() + duration))
}

/** Eventos que tocam o dia, em ordem de início. */
export function eventsOnDay(events, day) {
  const from = startOfDay(day)
  const to = addDays(from, 1)
  return events
    .filter((ev) => new Date(ev.starts_at) < to && new Date(ev.ends_at) > from)
    .sort((x, y) => new Date(x.starts_at) - new Date(y.starts_at))
}

/**
 * Blocos de um dia na grade de horários, com coluna (lane) para eventos que
 * se sobrepõem. top/height em minutos desde o início da grade.
 */
export function layoutDay(events, day, { startHour = 0, endHour = 24 } = {}) {
  const dayStart = startOfDay(day)
  const gridStart = new Date(dayStart.getTime() + startHour * 3600 * 1000)
  const gridEnd = new Date(dayStart.getTime() + endHour * 3600 * 1000)
  const timed = eventsOnDay(events, day).filter((ev) => !isAllDay(ev))
  const blocks = timed
    .map((ev) => {
      const s = Math.max(new Date(ev.starts_at), gridStart)
      const e = Math.min(new Date(ev.ends_at), gridEnd)
      return { ev, start: (s - gridStart) / 60000, end: (e - gridStart) / 60000 }
    })
    .filter((b) => b.end > b.start)

  // Agrupa blocos que se sobrepõem e distribui em colunas.
  const out = []
  let group = []
  let groupEnd = -1
  const flush = () => {
    const lanes = []
    for (const b of group) {
      let lane = lanes.findIndex((end) => end <= b.start)
      if (lane === -1) {
        lane = lanes.length
        lanes.push(b.end)
      } else {
        lanes[lane] = b.end
      }
      b.lane = lane
    }
    for (const b of group) out.push({ ...b, lanes: lanes.length, height: Math.max(b.end - b.start, 15) })
    group = []
    groupEnd = -1
  }
  for (const b of blocks) {
    if (group.length && b.start >= groupEnd) flush()
    group.push(b)
    groupEnd = Math.max(groupEnd, b.end)
  }
  if (group.length) flush()
  return out
}

export function timeLabel(iso) {
  return new Date(iso).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })
}
