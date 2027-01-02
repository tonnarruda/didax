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

/**
 * A próxima disciplina a tentar quando ninguém escolheu e a atual veio sem
 * nenhuma correção: abrir vazio, com dados na seguinte, parece falta de dado.
 * Vazio quando a atual tem dados ou não há mais o que tentar.
 */
export function nextSubjectToTry(tabs, current, result) {
  if (!result || !tabs.includes(current)) return ''
  const has = result.facts_considered > 0 || result.groups?.length > 0 || result.students?.length > 0 || result.investigate?.length > 0
  return has ? '' : tabs[tabs.indexOf(current) + 1] ?? ''
}

/** A disciplina da aba aberta: a pedida, se existir; senão, a primeira. */
export function activeSubject(tabs = [], wanted = '') {
  const hit = tabs.find((s) => s.toLocaleLowerCase('pt-BR') === (wanted ?? '').trim().toLocaleLowerCase('pt-BR'))
  return hit ?? tabs[0] ?? ''
}

/**
 * O quadro por habilidade: junta os alunos sinalizados (lista de atenção), os
 * que vale investigar e o resultado de cada turma. `flagged` é o que pede
 * ação, na ordem do servidor; `others`, o resto. Sem a lista de atenção (a
 * administração não vê aluno), vale a situação das turmas.
 */
export function skillBoard(diagnosis, attention) {
  const items = new Map()
  const item = (code, description) => {
    if (!items.has(code)) items.set(code, { skill_code: code, description: description ?? '', difficulty: 0, hypothesis: 0, evaluated: 0, classes: new Map() })
    const it = items.get(code)
    it.description ||= description ?? ''
    return it
  }
  const room = (it, id, name) => {
    if (!it.classes.has(id)) it.classes.set(id, { id, name, percent: null, status: '', size: 0, students: [], doubts: [] })
    return it.classes.get(id)
  }
  for (const g of attention?.groups ?? []) {
    const it = item(g.skill_code, g.description)
    it.difficulty = g.difficulty
    it.hypothesis = g.hypothesis
    it.evaluated = g.evaluated ?? 0
    for (const st of g.students) room(it, st.class_id, st.class_name).students.push(st)
  }
  for (const g of attention?.investigate ?? []) {
    const it = item(g.skill_code, g.description)
    for (const st of g.students) room(it, st.class_id, st.class_name).doubts.push(st)
  }
  for (const c of diagnosis?.classes ?? []) {
    for (const s of c.skills) {
      if (!items.has(s.skill_code) && !isFlagged(s.status)) continue
      const it = item(s.skill_code, s.description)
      if (!it.classes.has(c.class_id) && !isFlagged(s.status)) continue
      Object.assign(room(it, c.class_id, c.class_name), { percent: s.percent, status: s.status, size: s.students })
    }
  }
  const weight = (c) => c.students.filter((st) => st.status === 'difficulty').length * 1000 + c.students.length
  const flagged = [...items.values()].map((it) => ({
    ...it,
    classes: [...it.classes.values()].sort((a, b) => weight(b) - weight(a) || a.name.localeCompare(b.name, 'pt-BR', { numeric: true })),
  }))
  return { flagged, others: (diagnosis?.skills ?? []).filter((s) => !items.has(s.skill_code)) }
}

/** O que a linha da habilidade diz: alunos; sem eles, a dúvida ou as turmas. */
export function boardTags(item) {
  const out = []
  if (item.difficulty > 0) out.push({ tone: 'neg', text: `${item.difficulty} com dificuldade` })
  if (item.hypothesis > 0) out.push({ tone: 'warn', text: `${item.hypothesis} em hipótese` })
  if (out.length > 0) return out
  const doubts = item.classes.reduce((n, c) => n + c.doubts.length, 0)
  if (doubts > 0) return [{ tone: 'muted', text: `${doubts} a investigar` }]
  for (const [status, tone, word] of [['difficulty', 'neg', 'com dificuldade'], ['hypothesis', 'warn', 'em hipótese']]) {
    const n = item.classes.filter((c) => c.status === status).length
    if (n > 0) out.push({ tone, text: `${plural(n, 'turma', 'turmas')} ${word}` })
  }
  return out
}

/** "6º ano A e 7º ano B"; com muitas, "6º ano A, 6º ano B e mais 3". */
export function classNames(classes, max = 3) {
  const names = classes.map((c) => c.name)
  if (names.length <= max) return new Intl.ListFormat('pt-BR').format(names)
  return `${names.slice(0, max - 1).join(', ')} e mais ${names.length - max + 1}`
}

/** "1º bimestre 40% → 2º bimestre 62,5%"; '' sem dois períodos para comparar. */
export function historyText(student, code) {
  const seen = (student?.history ?? []).flatMap((h) => {
    const s = h.skills.find((x) => x.skill_code === code)
    return s ? [`${h.period.name} ${pct(s.percent)}`] : []
  })
  return seen.length > 1 ? seen.join(' → ') : ''
}
