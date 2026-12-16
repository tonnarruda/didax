/**
 * Atribuição de turmas a um coordenador (F1-01b): turmas agrupadas por série,
 * para marcar a série inteira de uma vez (ex.: todas do 6º ano).
 */

/** Grupos por série, na ordem da série e do nome; sem série vai para o fim. */
export function groupByGrade(classes = []) {
  const groups = new Map()
  for (const c of classes) {
    const grade = c.grade || ''
    if (!groups.has(grade)) groups.set(grade, [])
    groups.get(grade).push(c)
  }
  const collator = new Intl.Collator('pt-BR', { numeric: true })
  return [...groups.entries()]
    .sort(([a], [b]) => (a === '' ? 1 : b === '' ? -1 : collator.compare(a, b)))
    .map(([grade, list]) => ({ grade, label: grade || 'Sem série', classes: list.sort((x, y) => collator.compare(x.name, y.name)) }))
}

/** Marca ou desmarca a série inteira. */
export function toggleGroup(selected, group, on) {
  const next = new Set(selected)
  for (const c of group.classes) {
    if (on) next.add(c.id)
    else next.delete(c.id)
  }
  return next
}

/** Estado do "marcar todas" da série: all | some | none. */
export function groupState(selected, group) {
  const n = group.classes.filter((c) => selected.has(c.id)).length
  if (n === 0) return 'none'
  return n === group.classes.length ? 'all' : 'some'
}

/**
 * Coordenação vista pela turma: quem já acompanha a turma e quem pode ser
 * adicionado. coordinators é a lista de GET /school/coordinators.
 */
export function splitByClass(coordinators = [], classId) {
  const assigned = []
  const available = []
  for (const c of coordinators) (c.class_ids.includes(classId) ? assigned : available).push(c)
  return { assigned, available }
}

/** Turmas do coordenador depois de pôr (on) ou tirar a turma. */
export function withClass(coordinator, classId, on) {
  const rest = coordinator.class_ids.filter((id) => id !== classId)
  return on ? [...rest, classId] : rest
}

/**
 * O que muda no alcance do coordenador. Sem turma atribuída ele vê a escola
 * inteira (F1-01b), então a primeira turma recorta a visão e tirar a última
 * devolve a escola inteira: 'narrows' | 'widens' | 'same'.
 */
export function scopeChange(coordinator, classId, on) {
  const before = coordinator.class_ids.length
  const after = withClass(coordinator, classId, on).length
  if (before === 0 && after > 0) return 'narrows'
  if (before > 0 && after === 0) return 'widens'
  return 'same'
}
