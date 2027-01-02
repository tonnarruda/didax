/**
 * Evolução histórica: o que a tela diz sobre a média de cada turma, período a
 * período. As médias e a nota mínima são do servidor.
 */
import { score } from './management.js'

/** Turmas à vista no gráfico e nas barras: acima disso, os rótulos se cobrem. */
export const CHART_CLASSES = 6

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`
const list = (items) => new Intl.ListFormat('pt-BR').format(items)

/** "4º bimestre" → "4º bim."; nome livre fica como está. */
export function shortPeriod(name = '') {
  return name.replace(/\b(bi|tri|se)mestre\b/i, (w) => `${w.slice(0, 3)}.`)
}

/** "1º"; sem número, o nome inteiro. */
const ordinal = (name) => /^\d+[ºª°]/.exec(name)?.[0] ?? name

/**
 * O retrato no último período com nota (nem sempre o de hoje): a média geral,
 * quem está abaixo da mínima e as turmas para mostrar. Null sem nenhuma nota.
 */
export function historySummary(data) {
  const at = (data?.overall ?? []).findLastIndex((p) => p.average !== null)
  if (at < 0) return null
  const rows = data.classes.map((c) => {
    const p = c.points[at]
    return { id: c.class_id, name: c.class_name, average: p.average, students: p.students, attention: p.attention, low: p.average !== null && p.average < data.min_grade, points: c.points }
  })
  const graded = rows.filter((r) => r.average !== null)
  const low = graded.filter((r) => r.low).sort((a, b) => a.average - b.average)
  const ok = graded.filter((r) => !r.low)
  const drawn = graded.length <= CHART_CLASSES ? graded : [...graded].sort((a, b) => a.average - b.average).slice(0, CHART_CLASSES)
  return { at, period: data.periods[at], average: data.overall[at].average, rows, graded, low, ok, drawn, hidden: graded.length - drawn.length }
}

/** "6º ano A e 7º ano B"; com muitas, "6º ano A, 6º ano B e mais 3". */
export function names(rows, max = 2) {
  if (rows.length <= max) return list(rows.map((r) => r.name))
  return `${rows.slice(0, max).map((r) => r.name).join(', ')} e mais ${rows.length - max}`
}

/**
 * Quais períodos já começados têm nota. `missing` são os sem nenhuma; `partial`,
 * os em que falta alguma turma. Período futuro não é falta.
 */
export function coverage(data) {
  const past = data.periods.map((p, i) => ({ ...p, i })).filter((p) => !p.future || data.overall[p.i].average !== null)
  const done = past.filter((p) => data.overall[p.i].average !== null)
  const missing = past.filter((p) => data.overall[p.i].average === null)
  const partial = done.filter((p) => data.classes.some((c) => c.points[p.i].average === null))
  if (missing.length > 0) {
    return { ok: false, value: `${span(missing)} sem registro`, text: done.length === 1 ? `Apenas ${done[0].name} lançado` : `${done.length} de ${past.length} períodos com nota` }
  }
  if (partial.length > 0) {
    const last = partial.at(-1)
    return { ok: false, value: `${done.length} de ${past.length} períodos`, text: `No ${last.name}, falta nota de ${names(data.classes.filter((c) => c.points[last.i].average === null).map((c) => ({ name: c.class_name })))}` }
  }
  return { ok: true, value: 'Completa', text: `${plural(done.length, 'período', 'períodos')} com nota em todas as turmas` }
}

/** "1º–3º" em sequência; "1º e 3º" com buraco. */
function span(periods) {
  if (periods.length === 1) return periods[0].name
  const inRow = periods.every((p, k) => k === 0 || p.i === periods[k - 1].i + 1)
  if (inRow && periods.length > 2) return `${ordinal(periods[0].name)}–${ordinal(periods.at(-1).name)}`
  return list(periods.map((p) => ordinal(p.name)))
}

/** A escala do gráfico, em pontos inteiros ao redor das médias e da mínima. */
export function chartScale(rows, min) {
  const all = [min, ...rows.flatMap((r) => r.points.map((p) => p.average)).filter((v) => v !== null)]
  const lo = Math.max(0, Math.floor(Math.min(...all)) - 1)
  const hi = Math.min(10, Math.ceil(Math.max(...all)) + 1)
  return { lo, hi, y: (v) => ((hi - v) / (hi - lo)) * 100 }
}

/** Trechos com nota em períodos seguidos: período sem nota interrompe a linha. */
export function chartRuns(points) {
  const runs = [[]]
  points.forEach((p, i) => (p.average === null ? runs.push([]) : runs.at(-1).push({ i, average: p.average })))
  return runs.filter((r) => r.length > 1)
}

/** Afasta rótulos que se cobririam; entra e sai na mesma ordem, em pixels. */
export function spread(tops, gap, max) {
  const order = tops.map((top, i) => ({ top, i })).sort((a, b) => a.top - b.top)
  order.forEach((o, k) => { if (k > 0) o.top = Math.max(o.top, order[k - 1].top + gap) })
  for (let k = order.length - 1; k >= 0; k -= 1) order[k].top = Math.min(order[k].top, k === order.length - 1 ? max : order[k + 1].top - gap)
  const out = []
  for (const o of order) out[o.i] = o.top
  return out
}

/** A leitura em uma frase: a pior turma abaixo da mínima ou a maior queda. */
export function reading(data, s) {
  const min = score(data.min_grade)
  const worst = s.low[0]
  if (worst) {
    const more = s.low.length > 1 ? ` Outras ${s.low.length - 1} também estão abaixo.`.replace('Outras 1 também estão', 'Outra turma também está') : ''
    return {
      room: worst, action: true,
      text: `${worst.name} está com média ${score(worst.average)}, abaixo da mínima de ${min}: ${worst.attention} de ${plural(worst.students, 'aluno', 'alunos')} com média abaixo.${more} Recomenda-se um plano de intervenção.`,
    }
  }
  const falls = s.graded.map((r) => {
    const before = r.points.slice(0, s.at).findLast((p) => p.average !== null)
    return { r, before, fall: before ? before.average - r.average : 0 }
  }).filter((x) => x.fall >= 0.5).sort((a, b) => b.fall - a.fall)
  if (falls[0]) {
    const { r, before } = falls[0]
    return { room: r, action: false, text: `Nenhuma turma abaixo da mínima. ${r.name} caiu de ${score(before.average)} no ${before.name} para ${score(r.average)}.` }
  }
  return { room: null, action: false, text: `Nenhuma turma está abaixo da mínima de ${min} no ${s.period.name}.` }
}

/** A tabela em planilha. */
export function historyRows(data, s) {
  return [
    ['Turma', ...data.periods.flatMap((p) => [p.name, `Alunos (${p.name})`]), `Situação no ${s.period.name}`],
    ...s.rows.map((r) => [r.name, ...r.points.flatMap((p) => [p.average ?? '', p.average === null ? '' : p.students]), r.average === null ? 'Sem nota' : r.low ? 'Abaixo da mínima' : 'Na média']),
  ]
}
