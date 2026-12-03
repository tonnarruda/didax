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
