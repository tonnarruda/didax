import { SKILL_FLAGGED } from './indicatorTerms.js'

/**
 * Diagnóstico por habilidade (F2-03): rótulos e agrupamentos das telas. As
 * contas e a classificação vêm prontas da API (F2-02); aqui só se arruma.
 */

export const STATUS = {
  difficulty: { label: 'Dificuldade identificada', short: 'Dificuldade', tone: 'neg' },
  hypothesis: { label: 'Hipótese de dificuldade', short: 'Hipótese', tone: 'warn' },
  insufficient_evidence: { label: 'Evidência insuficiente', short: 'Insuficiente', tone: 'muted' },
  adequate: { label: 'Adequado', short: 'Adequado', tone: 'ok' },
}

export const CONFIDENCE = { low: 'baixa', medium: 'média', high: 'alta' }

export const VIEWS = [
  { id: 'escola', label: 'Escola' },
  { id: 'atencao', label: SKILL_FLAGGED },
  { id: 'turma', label: 'Turma' },
  { id: 'aluno', label: 'Aluno' },
]

export function isView(v) {
  return VIEWS.some((x) => x.id === v)
}

/** Situação sinalizada: dificuldade ou hipótese. */
export function isFlagged(status) {
  return status === 'difficulty' || status === 'hypothesis'
}

export function statusInfo(status) {
  return STATUS[status] ?? { label: status ?? '—', short: status ?? '—', tone: 'muted' }
}

/** "62,5%"; sem número, "—". */
export function pct(value) {
  if (typeof value !== 'number' || Number.isNaN(value)) return '—'
  return `${value.toLocaleString('pt-BR', { maximumFractionDigits: 1 })}%`
}

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

/** "3 questões em 2 avaliações". */
export function evidenceLabel(skill) {
  if (!skill) return ''
  return `${plural(skill.questions, 'questão', 'questões')} em ${plural(skill.assessments, 'avaliação', 'avaliações')}`
}

/** O que a situação exige, dito com os critérios do ano letivo. */
export function criteriaNote(c) {
  if (!c) return ''
  return `Evidência suficiente: ${plural(c.min_questions, 'questão', 'questões')} em ${plural(c.min_assessments, 'avaliação', 'avaliações')}. ` +
    `Com ela, acerto abaixo de ${pct(c.difficulty_below)} é dificuldade identificada e abaixo de ${pct(c.hypothesis_below)} é hipótese. ` +
    'Uma resposta errada isolada nunca sinaliza o aluno.'
}

/** Quantas habilidades em cada situação, na ordem de gravidade. */
export function statusCounts(skills = []) {
  const out = { difficulty: 0, hypothesis: 0, insufficient_evidence: 0, adequate: 0 }
  for (const s of skills) if (s.status in out) out[s.status]++
  return out
}

/**
 * Escola: para cada habilidade, as turmas em dificuldade e em hipótese
 * ("turmas com a mesma dificuldade"). Só entram habilidades sinalizadas em
 * alguma turma; da mais espalhada para a menos.
 */
export function sharedDifficulties(data) {
  const bySkill = new Map()
  for (const c of data?.classes ?? []) {
    for (const s of c.skills) {
      if (!isFlagged(s.status)) continue
      if (!bySkill.has(s.skill_code)) bySkill.set(s.skill_code, { difficulty: [], hypothesis: [] })
      bySkill.get(s.skill_code)[s.status].push({ id: c.class_id, name: c.class_name, percent: s.percent })
    }
  }
  const school = new Map((data?.skills ?? []).map((s) => [s.skill_code, s]))
  const rows = []
  for (const [code, g] of bySkill) {
    const skill = school.get(code)
    if (!skill) continue
    const byName = (a, b) => a.name.localeCompare(b.name, 'pt-BR')
    rows.push({ skill, difficulty: g.difficulty.sort(byName), hypothesis: g.hypothesis.sort(byName) })
  }
  return rows.sort((a, b) =>
    b.difficulty.length - a.difficulty.length ||
    b.hypothesis.length - a.hypothesis.length ||
    a.skill.percent - b.skill.percent ||
    a.skill.skill_code.localeCompare(b.skill.skill_code))
}

/**
 * Turma: para cada habilidade da turma, os alunos em dificuldade e em
 * hipótese. Mantém a ordem da API (gravidade da turma).
 */
export function classSkillRows(data) {
  const students = new Map()
  for (const st of data?.students ?? []) {
    for (const s of st.skills) {
      if (!isFlagged(s.status)) continue
      if (!students.has(s.skill_code)) students.set(s.skill_code, { difficulty: [], hypothesis: [] })
      students.get(s.skill_code)[s.status].push({ id: st.student_id, name: st.student_name || 'Aluno sem nome' })
    }
  }
  const byName = (a, b) => a.name.localeCompare(b.name, 'pt-BR')
  return (data?.skills ?? []).map((skill) => {
    const g = students.get(skill.skill_code) ?? { difficulty: [], hypothesis: [] }
    return { skill, difficulty: g.difficulty.sort(byName), hypothesis: g.hypothesis.sort(byName) }
  })
}

/**
 * Aluno: uma linha por habilidade (na ordem do ano), com o resultado de cada
 * período do histórico (null quando a habilidade não foi avaliada nele).
 */
export function historyRows(student) {
  if (!student) return { periods: [], rows: [] }
  const periods = (student.history ?? []).map((h) => h.period)
  const byPeriod = (student.history ?? []).map((h) => new Map(h.skills.map((s) => [s.skill_code, s])))
  const rows = student.skills.map((skill) => ({
    skill,
    cells: byPeriod.map((m) => m.get(skill.skill_code) ?? null),
  }))
  return { periods, rows }
}

/**
 * Evidências de uma habilidade com o título da avaliação, na ordem da API.
 * "Questão 3" é a posição na prova (item_index + 1).
 */
export function evidenceRows(skill, assessments = []) {
  const byId = new Map(assessments.map((a) => [a.id, a]))
  return (skill?.evidence ?? []).map((e) => {
    const a = byId.get(e.assessment_id)
    return {
      key: `${e.assessment_id}|${e.item_index}`,
      assessmentId: e.assessment_id,
      title: a?.title ?? 'Avaliação removida',
      subject: a?.subject ?? '',
      question: `Questão ${e.item_index + 1}`,
      points: e.points,
      max: e.max,
      percent: e.max > 0 ? Math.round((e.points / e.max) * 1000) / 10 : null,
      students: e.students,
    }
  })
}

/**
 * Recorrência do aluno (PRD §7.2): "em dificuldade em 3 habilidades e em
 * hipótese em 1". Sem nada, vazio.
 */
export function recurrenceLabel(difficulties = 0, hypotheses = 0) {
  const parts = []
  if (difficulties > 0) parts.push(`em dificuldade em ${plural(difficulties, 'habilidade', 'habilidades')}`)
  if (hypotheses > 0) parts.push(`em hipótese em ${plural(hypotheses, 'habilidade', 'habilidades')}`)
  return parts.join(' e ')
}

/** Os primeiros n códigos e quantos ficaram de fora ("+3"). */
export function skillsPreview(skills = [], n = 4) {
  return { shown: skills.slice(0, n), more: Math.max(0, skills.length - n) }
}

/** Resumo da lista: "12 de 30 alunos com correção têm dificuldade ou hipótese." */
export function attentionSummary(data, onlyDifficulty = false) {
  if (!data) return ''
  const flagged = data.students?.length ?? 0
  const total = data.students_considered ?? 0
  if (total === 0) return 'Nenhum aluno com correção neste recorte.'
  const what = onlyDifficulty ? 'dificuldade identificada' : 'dificuldade ou hipótese'
  if (flagged === 0) return `Nenhum dos ${plural(total, 'aluno', 'alunos')} com correção tem ${what} neste recorte.`
  return `${flagged} de ${plural(total, 'aluno', 'alunos')} com correção ${flagged === 1 ? 'tem' : 'têm'} ${what} neste recorte.`
}

/**
 * Disciplinas das abas do diagnóstico, em ordem alfabética: as da turma
 * escolhida ou, sem turma, as de todas as turmas do usuário. Usa my_subjects
 * (o professor, as que dá; coordenação e direção, todas), a mesma regra das
 * opções do servidor: as abas saem sem esperar a primeira resposta, que
 * custaria um pedido a mais só para descobri-las. Repetidas por maiúscula ou
 * espaço contam uma vez.
 */
export function subjectTabs(classes = [], classId = '') {
  const pool = classId ? classes.filter((c) => c.id === classId) : classes
  const seen = new Map()
  for (const c of pool) {
    for (const raw of c.my_subjects ?? c.subjects ?? []) {
      const s = (raw ?? '').trim()
      if (s && !seen.has(s.toLocaleLowerCase('pt-BR'))) seen.set(s.toLocaleLowerCase('pt-BR'), s)
    }
  }
  return [...seen.values()].sort((a, b) => a.localeCompare(b, 'pt-BR'))
}

/** A disciplina da aba aberta: a pedida, se existir; senão, a primeira. */
export function activeSubject(tabs = [], wanted = '') {
  const hit = tabs.find((s) => s.toLocaleLowerCase('pt-BR') === (wanted ?? '').trim().toLocaleLowerCase('pt-BR'))
  return hit ?? tabs[0] ?? ''
}
