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
 * Tirar a turma deixaria o coordenador sem nada para ver: ele vê só as turmas
 * dele (reach 'classes') e esta é a única. O servidor também recusa (D7).
 */
export function blocksRemoval(coordinator, classId) {
  return coordinator.reach === 'classes' && withClass(coordinator, classId, false).length === 0
}

/** O que o coordenador vê, numa frase curta, do ponto de vista da turma. */
export function reachLabel(coordinator) {
  if (coordinator.reach !== 'classes') return 'Vê a escola inteira'
  const others = coordinator.class_ids.length - 1
  if (others <= 0) return 'Vê só esta turma'
  return `Vê esta e mais ${others} ${others === 1 ? 'turma' : 'turmas'}`
}
