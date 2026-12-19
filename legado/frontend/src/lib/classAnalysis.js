/**
 * Cartões da "Análise da turma" (Home do professor). As contas são do
 * backend (GET /v1/analytics filtrado pela turma); aqui só se monta o que
 * cada cartão mostra.
 */
import { score } from './indicators.js'

/** Diferença com sinal e uma casa ("+0,8", "-1,2", "0,0"). */
export function signedScore(diff) {
  if (diff === null || diff === undefined || !Number.isFinite(diff)) return '—'
  const rounded = Math.round(diff * 10) / 10
  const sign = rounded > 0 ? '+' : rounded < 0 ? '-' : ''
  return `${sign}${score(Math.abs(rounded))}`
}

/**
 * Períodos do ano até o atual, só os que têm nota: é a série dos
 * sparklines e de onde sai a comparação com o período anterior.
 */
export function pastPoints(data) {
  const evolution = data?.evolution ?? []
  const idx = evolution.findIndex((p) => p.period_id === data?.period?.id)
  const upTo = idx >= 0 ? evolution.slice(0, idx + 1) : evolution
  return upTo.filter((p) => p.average !== null && p.average !== undefined)
}

/**
 * Turma em que o painel abre: a com mais alunos com nota no período (empate:
 * mais alunos em atenção); sem nota em nenhuma, a primeira da lista.
 */
export function defaultClassId(data) {
  const classes = data?.options?.classes ?? []
  if (classes.length === 0) return ''
  const visible = new Set(classes.map((c) => c.id))
  const best = [...(data?.by_class ?? [])]
    .filter((g) => visible.has(g.key) && (g.students ?? 0) > 0)
    .sort((a, b) => (b.students - a.students) || ((b.attention ?? 0) - (a.attention ?? 0)))[0]
  return best ? best.key : classes[0].id
}

/** Nota de 0 a 10 como percentual ("7,5" → "75%"); "—" sem valor. */
export function pct(grade) {
  if (grade === null || grade === undefined || !Number.isFinite(grade)) return '—'
  return `${Math.round(grade * 10)}%`
}

/** Diferença de nota em pontos percentuais com sinal ("+0,8" → "+8%"). */
export function signedPct(diff) {
  if (diff === null || diff === undefined || !Number.isFinite(diff)) return '—'
  const n = Math.round(diff * 10)
  return `${n > 0 ? '+' : n < 0 ? '-' : ''}${Math.abs(n)}%`
}

/**
 * Médias das avaliações do período, na ordem em que foram criadas: é a série
 * quando a turma ainda não tem dois períodos com nota (início do ano).
 */
export function assessmentPoints(data) {
  return (data?.by_assessment ?? [])
    .filter((a) => a.average !== null && a.average !== undefined)
    .sort((a, b) => String(a.created_at ?? '').localeCompare(String(b.created_at ?? '')))
}

/** Título sem o tipo na frente ("Prova – Frações" → "Frações"). */
export function topicOf(title) {
  return String(title ?? '').replace(/^\s*(prova|simulado|atividade|trabalho|avalia[çc][ãa]o)\s*[–—:-]\s*/i, '').trim()
}

export function analysisCards(data) {
  const o = data?.overview ?? {}
  const min = data?.min_grade ?? 6
  const points = pastPoints(data)
  const currentId = data?.period?.id
  const last = points[points.length - 1]
  const hasCurrent = last && last.period_id === currentId
  const previous = hasCurrent ? points[points.length - 2] : last
  const vs = previous ? ` vs ${previous.name}` : ''
  // Dois ou mais períodos com nota: série por período. Senão, por avaliação.
  const byPeriod = points.length > 1
  const tests = byPeriod ? [] : assessmentPoints(data)
  const serie = byPeriod
    ? points.map((p) => p.average)
    : tests.length > 1 ? tests.map((t) => t.average) : null

  const average = o.average ?? null
  const diff = average !== null && previous ? average - previous.average : null

  const performance = {
    id: 'average',
    label: 'Desempenho médio',
    value: pct(average),
    foot: diff !== null ? `${signedPct(diff)}${vs}` : `${o.students ?? 0} aluno(s) com nota`,
    tone: average !== null && average < min ? 'negative' : 'positive',
    serie,
  }

  const riskCount = o.attention ?? 0
  const riskDiff = previous && hasCurrent ? riskCount - (previous.attention ?? 0) : null
  const risk = {
    id: 'risk',
    label: 'Alunos em risco',
    value: String(riskCount),
    alert: riskCount > 0,
    foot: riskDiff !== null
      ? `${riskDiff > 0 ? '+' : ''}${riskDiff}${vs}`
      : `média abaixo de ${pct(min)}`,
    tone: riskCount > 0 ? 'negative' : 'positive',
    serie: points.length > 1 ? points.map((p) => p.attention ?? 0) : null,
  }

  // I-09: avaliação com a pior média (mín. de 5 notas); erro = 100% − média.
  const hardest = (data?.difficult ?? [])[0]
  const errors = {
    id: 'errors',
    label: 'Assuntos com mais erro',
    value: topicOf(hardest?.title) || '—',
    small: true,
    foot: hardest ? `${100 - Math.round(hardest.average * 10)}% de erro` : `nenhum abaixo de ${pct(min)}`,
    tone: hardest ? 'negative' : 'positive',
  }

  const firstTest = tests[0]
  const lastTest = tests[tests.length - 1]
  const testDiff = !byPeriod && tests.length > 1 ? lastTest.average - firstTest.average : null
  const evolution = {
    id: 'evolution',
    label: 'Evolução da turma',
    value: signedPct(diff ?? testDiff),
    foot: diff !== null
      ? `${pct(previous.average)} → ${pct(average)}`
      : testDiff !== null ? `da 1ª à última avaliação (${tests.length})` : 'precisa de duas avaliações com nota',
    tone: (diff ?? testDiff ?? 0) < 0 ? 'negative' : 'positive',
    serie,
  }

  return [performance, risk, errors, evolution]
}
