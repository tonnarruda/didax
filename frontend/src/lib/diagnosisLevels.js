/**
 * Diagnóstico do Radar: níveis de apoio, lista de alunos e os grupos de quem
 * ainda não está em intervenção. A classificação é do servidor.
 */
import { boardTags, pct, statusInfo } from './diagnosis.js'
import { shares } from './radarOverview.js'

/** O servidor aceita de 1 a 3 habilidades por intervenção. */
export const MAX_SKILLS = 3

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`
const list = (items) => new Intl.ListFormat('pt-BR').format(items)
const plain = (s) => (s ?? '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()

/**
 * Quantos alunos em cada nível. Quem ainda tem poucas questões fica fora do
 * total: não é adequado nem está em risco. Aluno de duas turmas conta uma vez,
 * no pior nível (a lista já vem do mais urgente para o menos).
 */
export function levelSummary(roster = []) {
  const n = { critical: 0, hypothesis: 0, adequate: 0, insufficient: 0 }
  const seen = new Set()
  let several = 0
  for (const st of roster) {
    if (seen.has(st.student_id)) continue
    seen.add(st.student_id)
    n[st.level] += 1
    if (st.level === 'critical' && st.difficulties + st.hypotheses > 1) several += 1
  }
  const parts = [n.critical, n.hypothesis, n.adequate]
  const pct = shares(parts)
  return {
    ...n, several, total: parts[0] + parts[1] + parts[2], alert: parts[0] + parts[1], alertPct: pct[0] + pct[1],
    levels: [
      { id: 'critical', label: 'Crítico (Dificuldade)', tone: 'bad', n: parts[0], pct: pct[0] },
      { id: 'hypothesis', label: 'Em hipótese (Apoio)', tone: 'warn', n: parts[1], pct: pct[1] },
      { id: 'adequate', label: 'Adequado (Consolidado)', tone: 'good', n: parts[2], pct: pct[2] },
    ],
  }
}

/** O selo do nível: "Crítico · 3 habilidades em defasagem". */
export function levelTag(st) {
  const flagged = st.difficulties + st.hypotheses
  if (st.level === 'critical') return { tone: 'neg', text: `Crítico · ${plural(flagged, 'habilidade', 'habilidades')} em defasagem` }
  if (st.level === 'hypothesis') return { tone: 'warn', text: `Em hipótese · ${plural(flagged, 'habilidade', 'habilidades')}` }
  if (st.level === 'adequate') return { tone: 'ok', text: 'Adequado' }
  return { tone: 'muted', text: 'Poucas questões' }
}

/** Os selos das habilidades; no adequado, uma frase basta. */
export function skillTags(st) {
  if (st.level !== 'critical' && st.level !== 'hypothesis') return []
  return (st.skills ?? []).map((s) => ({ tone: statusInfo(s.status).tone, text: `${s.skill_code} · ${statusInfo(s.status).short}` }))
}

export const ORDERS = [
  { value: 'urgencia', label: 'Nível de urgência' },
  { value: 'nome', label: 'Nome' },
  { value: 'turma', label: 'Turma' },
]

/** A lista na tela: busca pelo nome, sem acento, e a ordem escolhida. */
export function rosterView(roster = [], { q = '', order = 'urgencia', onlyDifficulty = false } = {}) {
  const want = plain(q.trim())
  const out = roster.filter((st) => (!want || plain(st.student_name).includes(want)) && (!onlyDifficulty || st.level === 'critical'))
  const name = (a, b) => (a.student_name ?? '').localeCompare(b.student_name ?? '', 'pt-BR')
  if (order === 'nome') return out.sort(name)
  if (order === 'turma') return out.sort((a, b) => a.class_name.localeCompare(b.class_name, 'pt-BR', { numeric: true }) || name(a, b))
  return out
}

/** A intervenção em andamento que já trabalha a habilidade com o aluno. */
export function coveringIntervention(interventions, classId, studentId, skill) {
  return (interventions ?? []).find((it) => it.status === 'active' && it.class_id === classId && it.skill_codes?.includes(skill) &&
    (it.students ?? []).some((s) => s.id === studentId))
}

/**
 * Os grupos prontos para uma intervenção: um por turma (a intervenção é de uma
 * turma), com as até três habilidades que mais pesam e os alunos ainda sem
 * intervenção nelas. O maior grupo vem primeiro.
 */
export function interventionGroups(attention, interventions, { onlyCritical = false, studentId = '', classId = '' } = {}) {
  const rooms = new Map()
  for (const g of attention?.groups ?? []) {
    for (const st of g.students) {
      if ((studentId && st.student_id !== studentId) || (classId && st.class_id !== classId)) continue
      if (onlyCritical && !(st.difficulties > 0)) continue
      if (coveringIntervention(interventions, st.class_id, st.student_id, g.skill_code)) continue
      if (!rooms.has(st.class_id)) rooms.set(st.class_id, { class_id: st.class_id, class_name: st.class_name, skills: new Map() })
      const { skills } = rooms.get(st.class_id)
      if (!skills.has(g.skill_code)) skills.set(g.skill_code, { skill_code: g.skill_code, description: g.description ?? '', students: [] })
      skills.get(g.skill_code).students.push(st)
    }
  }
  const hard = (s) => s.students.filter((st) => st.status === 'difficulty').length
  return [...rooms.values()].map((r) => {
    const skills = [...r.skills.values()].sort((a, b) => hard(b) - hard(a) || b.students.length - a.students.length).slice(0, MAX_SKILLS)
    return {
      class_id: r.class_id, class_name: r.class_name,
      skills: skills.map(({ skill_code, description }) => ({ skill_code, description })),
      students: groupStudents(skills),
    }
  }).sort((a, b) => b.students.length - a.students.length || a.class_name.localeCompare(b.class_name, 'pt-BR', { numeric: true }))
}

/** Um aluno por linha, com a situação dele em cada habilidade. */
function groupStudents(skills) {
  const out = new Map()
  for (const s of skills) {
    for (const st of s.students) {
      if (!out.has(st.student_id)) out.set(st.student_id, { student_id: st.student_id, student_name: st.student_name, skills: [] })
      out.get(st.student_id).skills.push({ skill_code: s.skill_code, status: st.status, percent: st.percent })
    }
  }
  return [...out.values()].sort((a, b) => (a.student_name ?? '').localeCompare(b.student_name ?? '', 'pt-BR'))
}

/** Alunos diferentes em todos os grupos. */
export function groupedStudents(groups) {
  return new Set(groups.flatMap((g) => g.students.map((st) => st.student_id))).size
}

/** "EF05MA08, EF06MA03 e EF06MA07". */
export function groupCodes(group) {
  return list(group.skills.map((s) => s.skill_code))
}

/** "João, Letícia e mais 2 alunos". */
export function groupNames(group, max = 2) {
  const names = group.students.map((st) => (st.student_name || 'Aluno sem nome').split(' ')[0])
  if (names.length <= max + 1) return list(names)
  return `${names.slice(0, max).join(', ')} e mais ${names.length - max} alunos`
}

/** As barras por habilidade, na escala da que tem mais alunos. */
export function skillBars(skills, max = 6) {
  const shown = skills.filter((s) => s.difficulty + s.hypothesis > 0).slice(0, max)
  const top = Math.max(1, ...shown.map((s) => s.difficulty + s.hypothesis))
  return shown.map((s) => ({
    code: s.skill_code, difficulty: s.difficulty, hypothesis: s.hypothesis,
    bad: (s.difficulty / top) * 100, warn: (s.hypothesis / top) * 100,
  }))
}

/** A tela em planilha. */
export function skillRows(skills, subject) {
  return [
    ['Habilidade', 'Descrição', 'Disciplina', 'Turmas', 'Com dificuldade', 'Em hipótese', 'Alunos avaliados', 'Situação'],
    ...skills.map((s) => [s.skill_code, s.description, subject, s.classes.map((c) => c.name).join(', '), s.difficulty, s.hypothesis, s.evaluated, boardTags(s).map((t) => t.text).join(', ')]),
  ]
}

export function studentRows(roster, subject) {
  return [
    ['Aluno', 'Turma', 'Disciplina', 'Nível', 'Dificuldades', 'Hipóteses', 'Habilidades mais graves'],
    ...roster.map((st) => [st.student_name, st.class_name, subject, levelTag(st).text.split(' · ')[0], st.difficulties, st.hypotheses, skillTags(st).map((t) => t.text).join(', ')]),
  ]
}

/** As habilidades de um aluno. */
export function studentSkillRows(student, className, subject) {
  return [
    ['Aluno', 'Turma', 'Disciplina', 'Habilidade', 'Descrição', 'Acerto', 'Situação'],
    ...(student?.skills ?? []).map((s) => [student.student_name, className, subject, s.skill_code, s.description, pct(s.percent), statusInfo(s.status).label]),
  ]
}
