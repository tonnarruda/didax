/**
 * Letramento por professor: o contrato cobre `limit` professores (0 = todos)
 * e a escola escolhe quais. Mesmas regras do servidor (domain/school/fluency.go).
 */

/** Pode marcar mais um? Acima do limite só se desmarca. */
export function canAdd(selected, limit) {
  return limit === 0 || selected.size < limit
}

/** Liga ou desliga um professor respeitando o limite; devolve um Set novo. */
export function toggleTeacher(selected, id, on, limit) {
  const next = new Set(selected)
  if (on && canAdd(selected, limit)) next.add(id)
  if (!on) next.delete(id)
  return next
}

/** Salvar é aceito? Dentro do limite, ou só tirando gente de uma lista acima dele. */
export function canSave(selected, saved, limit) {
  if (limit === 0) return false
  if (selected.size <= limit) return true
  return selected.size < saved.size && [...selected].every((id) => saved.has(id))
}

/** "3 de 8 professores escolhidos" e o tom do contador. */
export function counter(selected, limit) {
  const n = selected.size
  const text = `${n} de ${limit} ${limit === 1 ? 'professor escolhido' : 'professores escolhidos'}`
  return { text, tone: n > limit ? 'over' : n === limit ? 'full' : 'ok' }
}

/** Busca por nome ou e-mail, sem acento nem caixa. */
export function filterTeachers(teachers, text) {
  const fold = (s) => String(s ?? '').normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase()
  const q = fold(text.trim())
  return q ? teachers.filter((t) => fold(t.name).includes(q) || fold(t.email).includes(q)) : teachers
}

/** O professor vê o item Fluência? Sem limite, vale a turma de Português. */
export function showFluencyItem(access, hasPortuguese) {
  if (access?.restricted) return Boolean(access.allowed)
  return hasPortuguese
}
