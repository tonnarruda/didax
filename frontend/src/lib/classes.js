// Turmas sem DOM (SPEC-005 FR-82, FR-83; SPEC-003 FR-41..FR-47).

export const SHIFTS = ['MORNING', 'AFTERNOON', 'EVENING', 'FULL_TIME']
export const MAX_WEEKLY = 20

/**
 * Seleção do editor de disciplinas: uma linha por disciplina da matriz da
 * série. Sem turma (criação), as obrigatórias vêm marcadas; com turma
 * (edição), as ativas da turma, com professor e aulas que ela já tem.
 * Linha: {subjectId, code, name, mandatory, selected, teacherUserId, weeklyLessons, defaultLessons}.
 */
export function initialSelection(matrix, current = null) {
  const byId = new Map((current ?? []).map((s) => [s.subjectId, s]))
  return (matrix ?? []).map((m) => {
    const cur = byId.get(m.id)
    return {
      subjectId: m.id,
      code: m.code,
      name: m.name,
      mandatory: m.isMandatory,
      defaultLessons: m.weeklyLessonsDefault,
      selected: current ? Boolean(cur) : m.isMandatory,
      teacherUserId: cur?.teacher?.id ?? '',
      weeklyLessons: String(cur?.weeklyLessons ?? m.weeklyLessonsDefault),
    }
  })
}

/** Corpo do POST/PUT: só as marcadas; professor e aulas só quando informados. */
export function subjectsPayload(rows) {
  return rows
    .filter((r) => r.selected)
    .map((r) => {
      const out = { subjectId: r.subjectId }
      if (r.teacherUserId) out.teacherUserId = r.teacherUserId
      if (r.weeklyLessons !== '' && Number(r.weeklyLessons) !== r.defaultLessons) out.weeklyLessons = Number(r.weeklyLessons)
      return out
    })
}

/** Erros locais por disciplina (aulas de 0 a 20, inteiras). */
export function rowErrors(rows) {
  const out = {}
  for (const r of rows) {
    if (!r.selected) continue
    const n = Number(r.weeklyLessons)
    if (r.weeklyLessons === '' || !Number.isInteger(n) || n < 0 || n > MAX_WEEKLY) out[r.subjectId] = `Use de 0 a ${MAX_WEEKLY} aulas.`
  }
  return out
}

/**
 * details do 422 ({field: "subjects[1].teacherUserId", reason}) → erro por
 * disciplina, usando o índice no corpo enviado.
 */
export function subjectErrorsFromDetails(details, payload, reasonText) {
  const out = {}
  for (const d of details ?? []) {
    const m = /^subjects\[(\d+)\]/.exec(d.field ?? '')
    if (!m) continue
    const sent = payload[Number(m[1])]
    if (sent && !out[sent.subjectId]) out[sent.subjectId] = reasonText(d.reason)
  }
  return out
}

/** "Matemática (Eva), Língua Portuguesa (sem professor)". */
export function subjectsSummary(subjects) {
  if (!subjects?.length) return 'Sem disciplinas'
  return subjects.map((s) => `${s.name} (${s.teacher?.name ?? 'sem professor'})`).join(', ')
}
