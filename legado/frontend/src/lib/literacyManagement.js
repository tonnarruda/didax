// Painel da coordenação do Letramento (não confundir com lib/management.js, do painel de gestão), PRD §3.3 e §12.3): filtro por série e
// rótulos e dados dos gráficos. Funções puras, testadas em literacyManagement.test.js.

/** Séries presentes nas turmas do painel, na ordem da escola. */
export function gradeOptions(classes = []) {
  const seen = new Map()
  for (const c of classes) if (!seen.has(c.grade)) seen.set(c.grade, c)
  return [...seen.keys()]
}

/**
 * Recorta o painel por série (rótulo da turma, ex.: "5º ano"). Redação parada
 * vale para a série se alguma das turmas dela é da série.
 */
export function filterByGrade(data, grade) {
  if (!data || !grade) return data
  const classes = data.classes.filter((c) => c.grade === grade)
  const ids = new Set(classes.map((c) => c.class_id))
  const names = new Set(classes.map((c) => c.name))
  return {
    ...data,
    classes,
    flagged: data.flagged.filter((f) => ids.has(f.class_id)),
    stalled: data.stalled.filter((s) => s.class_names.some((n) => names.has(n))),
    interventions: data.interventions.filter((i) => names.has(i.class_name)),
    idle_classes: data.idle_classes.filter((c) => ids.has(c.class_id)),
    difficulties: data.difficulties.filter((d) => classes.some((c) => sameGrade(c.grade, d.grade))),
  }
}

// O painel manda a série da turma como texto ("5º ano") e a das dificuldades como código ("EF5").
const CODE = { '1': 'EF1', '2': 'EF2', '3': 'EF3', '4': 'EF4', '5': 'EF5', '6': 'EF6', '7': 'EF7', '8': 'EF8', '9': 'EF9' }
export function gradeCode(label = '') {
  const s = label.toLowerCase()
  const n = (s.match(/\d+/) || [''])[0]
  if (/m[eé]dio|em\b|s[eé]rie/.test(s)) return n ? `EM${n}` : ''
  return CODE[n] ?? ''
}
function sameGrade(label, code) {
  return gradeCode(label) === code
}

/** "há 9 dias", "há 1 dia". */
export function daysAgo(n) {
  return n === 1 ? 'há 1 dia' : `há ${n} dias`
}

// ---- Gráficos da visão geral -------------------------------------------------

/** Níveis de escrita na ordem da escala (do mais baixo ao mais alto). */
export const LEVEL_ORDER = ['inicial', 'em_desenvolvimento', 'adequado', 'avancado']
/** Abaixo disso a barra da turma não aparece: poucos alunos para tirar conclusão. */
export const MIN_STUDENTS = 5
const ENEM_KEYS = ['c1', 'c2', 'c3', 'c4', 'c5']

/** Alunos por nível, na ordem da escala, com a fatia de cada um (0 a 100). */
export function levelShares(levels = {}) {
  const total = LEVEL_ORDER.reduce((n, k) => n + (levels[k] || 0), 0)
  const segments = LEVEL_ORDER.map((key) => ({ key, count: levels[key] || 0, pct: total ? Math.round(((levels[key] || 0) / total) * 1000) / 10 : 0 }))
  return { total, segments }
}

/** Porcentagem (inteira) de alunos no nível adequado ou avançado. */
export function onTrackPct(levels = {}) {
  const { total } = levelShares(levels)
  if (!total) return 0
  return Math.round((((levels.adequado || 0) + (levels.avancado || 0)) / total) * 100)
}

/**
 * Separa as turmas do gráfico de escrita: com alunos suficientes (barra), com
 * poucos (lista com o número) e sem nenhuma correção de escrita publicada.
 */
export function writingChart(classes = [], min = MIN_STUDENTS) {
  const rows = []
  const few = []
  const none = []
  for (const c of classes) {
    const { total, segments } = levelShares(c.levels)
    if (!total) none.push(c)
    else if (total < min) few.push({ ...c, total })
    else rows.push({ ...c, total, segments, onTrack: onTrackPct(c.levels) })
  }
  return { rows, few, none }
}

/** Competências ENEM por série (só as séries com aluno corrigido), e a mais fraca. */
export function enemChart(difficulties = [], min = MIN_STUDENTS) {
  return difficulties
    .filter((d) => d.enem_students > 0)
    .map((d) => ({
      grade: d.grade,
      students: d.enem_students,
      few: d.enem_students < min,
      weakest: d.enem_weakest,
      bars: ENEM_KEYS.map((key) => ({ key, value: d.enem_averages?.[key] ?? 0 })),
    }))
}

/**
 * Os três números do topo, somando as turmas do recorte: quantos alunos têm
 * avaliação (o quanto os números representam a escola), quantos estão no nível
 * adequado ou acima na escrita e a média ENEM por aluno. Aluno em duas turmas
 * conta nas duas.
 */
export function overviewSummary(classes = []) {
  let students = 0
  let evaluated = 0
  let writing = 0
  let onTrack = 0
  let enemStudents = 0
  let enemSum = 0
  for (const c of classes) {
    students += c.students || 0
    evaluated += c.participating || 0
    const { total } = levelShares(c.levels)
    writing += total
    onTrack += (c.levels?.adequado || 0) + (c.levels?.avancado || 0)
    if (c.enem_students > 0 && c.enem_avg != null) {
      enemStudents += c.enem_students
      enemSum += c.enem_avg * c.enem_students
    }
  }
  return {
    students,
    evaluated,
    coverage: students ? Math.round((evaluated / students) * 100) : 0,
    writing,
    onTrack: writing ? Math.round((onTrack / writing) * 100) : null,
    enemStudents,
    enemAvg: enemStudents ? Math.round(enemSum / enemStudents) : null,
  }
}

const MONTHS = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez']
/** "2026-03" vira "mar". */
export function monthLabel(ym = '') {
  return MONTHS[Number(ym.slice(5, 7)) - 1] ?? ym
}

/**
 * Fluência por turma para o gráfico: só do 1º ao 5º ano, onde a leitura oral é
 * da turma toda; cada turma comparada com ela mesma (primeira e última leitura
 * do ano), sem faixa de referência. Do 6º ano em diante a leitura é sob
 * demanda e vira só a contagem de alunos acompanhados.
 */
export function fluencyChart(classes = [], min = MIN_STUDENTS) {
  const rows = []
  const few = []
  const none = []
  const onDemand = []
  for (const c of classes) {
    const months = c.reading ?? []
    if (c.stage && c.stage !== 'ef_iniciais') {
      if (c.readers > 0) onDemand.push({ name: c.name, readers: c.readers })
      continue
    }
    if (!months.length) none.push(c)
    else if ((c.readers ?? 0) < min) few.push({ ...c, total: c.readers ?? 0 })
    else {
      const first = months[0]
      const last = months[months.length - 1]
      rows.push({ ...c, first, last, delta: Math.round(last.avg_wcpm - first.avg_wcpm), single: months.length === 1 })
    }
  }
  const top = Math.max(0, ...rows.flatMap((r) => [r.first.avg_wcpm, r.last.avg_wcpm]))
  const scale = Math.max(20, Math.ceil(top / 20) * 20)
  return { rows, few, none, onDemand, scale }
}
