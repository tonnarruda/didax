import { listClasses } from '../api/classes.js'

/** Formatação compartilhada pelas telas. */

const MINUTE = 60_000
const HOUR = 60 * MINUTE
const DAY = 24 * HOUR

/**
 * Rótulo relativo de data, como nos mockups: "Hoje, 10:30", "Ontem, 16:45",
 * "27/05/2025".
 */
export function relativeDate(iso) {
  if (!iso) return '—'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return '—'

  const now = new Date()
  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const startOfDate = new Date(date.getFullYear(), date.getMonth(), date.getDate())
  const dayDiff = Math.round((startOfToday - startOfDate) / DAY)

  const time = date.toLocaleTimeString('pt-BR', {
    hour: '2-digit',
    minute: '2-digit',
  })

  if (dayDiff === 0) return `Hoje, ${time}`
  if (dayDiff === 1) return `Ontem, ${time}`
  return date.toLocaleDateString('pt-BR')
}

/** Rótulo curto, para listas densas: "Hoje", "Ontem", "27/05". */
export function shortDate(iso) {
  if (!iso) return '—'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return '—'

  const now = new Date()
  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const startOfDate = new Date(date.getFullYear(), date.getMonth(), date.getDate())
  const dayDiff = Math.round((startOfToday - startOfDate) / DAY)

  if (dayDiff === 0) return 'Hoje'
  if (dayDiff === 1) return 'Ontem'
  return date.toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })
}

/**
 * Converte minutos em "N aulas (M min)", como nos mockups.
 *
 * Uma aula padrão são 50 minutos; abaixo disso mostramos só os minutos, porque
 * "0 aulas (30 min)" não diz nada ao professor.
 */
export function durationLabel(minutes) {
  if (!minutes) return '—'
  const lessons = Math.round(minutes / 50)
  if (lessons < 1) return `${minutes} min`
  const unit = lessons === 1 ? 'aula' : 'aulas'
  return `${lessons} ${unit} (${minutes} min)`
}

/** "há 2 min", para o indicador de salvamento automático. */
export function timeAgo(date) {
  if (!date) return ''
  const diff = Date.now() - new Date(date).getTime()
  if (diff < 5_000) return 'agora'
  if (diff < MINUTE) return `há ${Math.floor(diff / 1000)} s`
  if (diff < HOUR) return `há ${Math.floor(diff / MINUTE)} min`
  return `há ${Math.floor(diff / HOUR)} h`
}

/** Rótulos de status — os valores vêm do backend em inglês. */
export const statusLabel = {
  draft: 'Rascunho',
  published: 'Publicado',
  archived: 'Arquivado',
  trashed: 'Na lixeira',
}

export const originLabel = {
  manual: 'Manual',
  ai: 'Gerado com IA',
  duplicate: 'Cópia',
}

/**
 * Turmas.
 *
 * Nomes vêm do módulo Turmas (API). Mantemos um fallback local só para IDs
 * legados que ainda apareçam em planos antigos.
 */
const CLASS_NAMES = new Map(Object.entries({
  cls_9a: '9º A',
  cls_9b: '9º B',
  cls_8a: '8º A',
  cls_8b: '8º B',
  cls_7a: '7º A',
  cls_7b: '7º B',
  cls_6a: '6º A',
  cls_6b: '6º B',
}))

export function classLabel(id) {
  return CLASS_NAMES.get(id) ?? id
}

export function classListLabel(ids = []) {
  if (!ids.length) return null
  return ids.map(classLabel).join(', ')
}

/** Lista atualizada de turmas para filtros (não é snapshot estático). */
export function listKnownClasses() {
  return [...CLASS_NAMES.entries()].map(([id, name]) => ({ id, name }))
}

/** @deprecated use listKnownClasses() — mantido para imports legados. */
export const KNOWN_CLASSES = listKnownClasses()

export function setClassNames(items = []) {
  items.forEach(({ id, name }) => {
    if (id && name) CLASS_NAMES.set(id, name)
  })
}

export async function loadClassesCache(signal) {
  const result = await listClasses(signal)
  setClassNames(result?.items)
  return result?.items ?? []
}

/**
 * Progresso de preenchimento do plano, em porcentagem.
 *
 * Calculado no cliente porque é uma medida de completude editorial, não um dado
 * do domínio: o backend não tem opinião sobre "quanto falta" de um plano.
 */
export function completeness(plan) {
  if (!plan) return 0
  const c = plan.content ?? {}
  const checks = [
    Boolean(plan.info?.title?.trim()),
    Boolean(plan.info?.subject?.trim()),
    Boolean(plan.info?.grade?.trim()),
    Boolean(plan.info?.duration_minutes),
    (c.objectives ?? []).length > 0,
    (c.competencies ?? []).length > 0,
    (c.skills ?? []).length > 0,
    Boolean(c.syllabus?.trim()),
    Boolean(c.methodology?.trim()),
    (c.stages ?? []).length > 0,
    (c.resources ?? []).length > 0,
    (c.assessment ?? []).length > 0,
  ]
  const filled = checks.filter(Boolean).length
  return Math.round((filled / checks.length) * 100)
}

/** Ícone/cor do card conforme a disciplina, para a lista ter leitura rápida. */
export function subjectTone(subject = '') {
  const key = subject.toLowerCase()
  if (key.includes('matem')) return 'violet'
  if (key.includes('portug') || key.includes('ingl')) return 'teal'
  if (key.includes('hist')) return 'amber'
  if (key.includes('ciên') || key.includes('cien') || key.includes('quím')) return 'green'
  if (key.includes('geo')) return 'pink'
  if (key.includes('arte')) return 'indigo'
  return 'violet'
}
