/**
 * Apresentação dos indicadores (F1-09 a F1-11). As contas são do backend
 * (GET /v1/analytics, catálogo em specs/019-evolucao-prd/indicadores.md);
 * aqui só se escolhe o que cada papel vê e como se mostra.
 */

import { BELOW_MIN, isSmallSample, withGrade } from './indicatorTerms.js'

/** Nota com uma casa, em pt-BR; "—" quando não há valor. */
export function score(value) {
  if (value === null || value === undefined) return '—'
  const n = Number(value)
  if (!Number.isFinite(n)) return '—'
  return n.toLocaleString('pt-BR', { minimumFractionDigits: 1, maximumFractionDigits: 1 })
}

/** Percentual sem casas ("85%"); "—" sem valor. */
export function percent(value) {
  if (value === null || value === undefined || !Number.isFinite(Number(value))) return '—'
  return `${Math.round(Number(value))}%`
}

/** Variantes do painel: o que cada papel vê. */
export const VARIANTS = ['teacher', 'coordinator', 'director', 'class']

/**
 * Cartões do topo. Professor (F1-09): alunos, avaliações, atividades,
 * corrigidas, média e atenção. Coordenação (F1-10): turmas, professores,
 * alunos, média e atenção. Direção (F1-11): turmas, alunos, professores,
 * média, atenção e correção.
 */
export function kpis(variant, data) {
  const o = data?.overview ?? {}
  const cut = `média abaixo de ${score(data?.min_grade ?? 6)}`
  const small = isSmallSample(o.students, data?.small_sample)
  const average = { id: 'average', label: 'Média', value: score(o.average), sub: withGrade(o.students), small }
  const attention = {
    id: 'attention', label: BELOW_MIN, value: String(o.attention ?? 0), sub: `de ${withGrade(o.students)} · ${cut}`, small,
    tone: (o.attention ?? 0) > 0 ? 'warn' : null,
  }
  const graded = {
    id: 'graded', label: 'Corrigidas', value: String(o.graded ?? 0),
    sub: o.pending ? `${o.pending} pendente(s) · ${percent(o.correction_rate)}` : (o.graded ? 'nenhuma pendente' : null),
  }
  const classes = {
    id: 'classes', label: 'Turmas em andamento', value: String(o.classes ?? 0),
    sub: o.inactive_classes ? `${o.inactive_classes} encerrada(s) ou arquivada(s)` : null,
  }
  // I-11: quem não tem nota fica fora da média e da atenção; o cartão avisa.
  const missing = o.without_grade ?? 0
  const students = {
    id: 'students', label: 'Alunos', value: String(o.enrolled ?? 0),
    sub: missing > 0 ? `${missing} sem nota no período` : 'matriculados nas turmas',
    tone: missing > 0 ? 'warn' : null,
  }
  const teachers = { id: 'teachers', label: 'Professores', value: String(o.teachers ?? 0), sub: 'vinculados às turmas' }
  switch (variant) {
    case 'teacher':
      return [
        students,
        { id: 'exams', label: 'Avaliações', value: String(o.exams ?? 0), sub: 'provas e simulados' },
        { id: 'activities', label: 'Atividades', value: String(o.activities ?? 0), sub: 'trabalhos e atividades' },
        graded, average, attention,
      ]
    case 'coordinator':
      return [classes, teachers, students, average, attention]
    case 'class':
      return [
        missing > 0 ? students : { ...students, sub: 'matriculados na turma' },
        { id: 'exams', label: 'Avaliações', value: String(o.exams ?? 0), sub: 'provas e simulados' },
        { id: 'activities', label: 'Atividades', value: String(o.activities ?? 0), sub: 'trabalhos e atividades' },
        graded, average, attention,
      ]
    default:
      return [classes, students, teachers, average, attention,
        { id: 'rate', label: 'Correção', value: percent(o.correction_rate), sub: `${o.graded ?? 0} corrigida(s), ${o.pending ?? 0} pendente(s)` }]
  }
}

/** Seções do painel, por papel, na ordem da tela. */
export function sections(variant) {
  switch (variant) {
    case 'teacher':
      return ['classes', 'attention']
    case 'coordinator':
      return ['classes', 'subjects', 'distribution', 'attention']
    case 'class':
      return ['subjects', 'attention', 'evolution', 'difficult']
    default:
      return ['evolution', 'grades', 'subjects', 'classes', 'difficult']
  }
}

/**
 * Turmas, da mais grave: mais alunos abaixo da média mínima, depois a
 * menor média; sem nota, no fim.
 */
export function rankGroups(groups = []) {
  return [...groups].sort((a, b) => {
    if ((b.attention ?? 0) !== (a.attention ?? 0)) return (b.attention ?? 0) - (a.attention ?? 0)
    const an = a.average == null, bn = b.average == null
    if (an !== bn) return an ? 1 : -1
    if (!an && a.average !== b.average) return a.average - b.average
    return String(a.label).localeCompare(String(b.label), 'pt-BR')
  })
}

/** Barras da distribuição (I-05), com a parte de cada faixa em %. */
export function distributionBars(data) {
  const bands = data?.distribution ?? []
  const total = bands.reduce((s, b) => s + (b.count ?? 0), 0)
  return bands.map((b) => ({
    label: b.label,
    count: b.count ?? 0,
    pct: total ? Math.round(((b.count ?? 0) * 100) / total) : 0,
    below: b.max < (data?.min_grade ?? 6),
  }))
}

/**
 * Evolução (I-08): uma coluna por período; período sem nota fica sem barra
 * (e não com zero). height é a média em % da escala 0–10.
 */
export function evolutionColumns(data) {
  const current = data?.period?.id
  return (data?.evolution ?? []).map((p) => ({
    id: p.period_id,
    name: p.name,
    value: p.average,
    label: score(p.average),
    height: p.average == null ? 0 : Math.max(2, Math.min(100, p.average * 10)),
    below: p.average != null && p.average < (data?.min_grade ?? 6),
    current: p.period_id === current,
  }))
}

/** Rótulo de "atualizado em" na hora local. */
export function updatedLabel(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleString('pt-BR', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' })
}
