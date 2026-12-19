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

/** O professor vê o item Letramento? Com limite no contrato, manda a escolha da escola; sem limite, a turma de Português. */
export function showLetramentoItem(access, hasPortuguese) {
  if (access?.restricted) return Boolean(access.allowed)
  return hasPortuguese
}

/**
 * Tira o item Letramento do menu quando não vale para o usuário: flag da
 * escola desligada (`enabled`), ou sem licença/turma de Português (`visible`).
 * A gestão acompanha a escola toda, sem turma própria (`manager`).
 */
export function filterLetramentoItems(items, { enabled, visible, manager = false }) {
  return items.filter((item) => item.id !== 'letramento' || (enabled && (visible || manager)))
}

/**
 * Endereço novo de um endereço de antes do módulo único: /producao-textual,
 * /redacao-enem e /evolucao passam para /letramento/…, e /fluencia (a Fluência
 * antiga, removida) para /letramento/leitura, com o prefixo do papel.
 */
export function legacyLetramentoPath(pathname) {
  // A Fluência antiga não tem equivalente por id: vai para a lista de leituras.
  if (/\/fluencia(?=\/|$)/.test(pathname)) return pathname.replace(/\/fluencia(\/.*)?$/, '/letramento/leitura')
  return pathname.replace(/\/(producao-textual|redacao-enem|evolucao)(?=\/|$)/, '/letramento/$1')
}
