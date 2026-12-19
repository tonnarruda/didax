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
 * Nomes vêm do módulo Turmas (API) via setClassNames / loadClassesCache.
 * Sem cache, o rótulo cai no próprio ID.
 */
const CLASS_NAMES = new Map()

export function classLabel(id) {
  return CLASS_NAMES.get(id) ?? id
}

/**
 * Nomes das turmas separados por vírgula. ID sem nome conhecido fica de fora:
 * o ID cru ("cls_3fdc…") não diz nada a quem lê. Sem nenhum nome, null.
 */
export function classListLabel(ids = []) {
  const names = (ids ?? []).map((id) => CLASS_NAMES.get(id)).filter(Boolean)
  return names.length ? names.join(', ') : null
}

export function setClassNames(items = []) {
  items.forEach(({ id, name }) => {
    if (id && name) CLASS_NAMES.set(id, name)
  })
}

export async function loadClassesCache(signal) {
  // Nomes de todos os anos: plano e evento antigos apontam para turma de 2026.
  const result = await listClasses(signal, { year: 'all' })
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

/**
 * Nota no formato brasileiro, com uma casa e vírgula decimal: 7.5 → "7,5".
 * Sem nota (null, undefined, vazio ou não numérico) → "—".
 */
export function scoreLabel(value) {
  if (value === null || value === undefined || value === '') return '—'
  const n = Number(value)
  if (!Number.isFinite(n)) return '—'
  return n.toLocaleString('pt-BR', { minimumFractionDigits: 1, maximumFractionDigits: 1 })
}

/** Títulos que acompanham o nome no diretório ("Prof. Ana Silva"). */
const TITULOS = /^(prof\.?|profa\.?|professor|professora|coord\.?|coordenador|coordenadora|dir\.?|dira\.?|diretor|diretora)$/i

/**
 * Nome curto para a saudação: o primeiro nome, mantendo o título se o
 * diretório já o trouxer ("Prof. Ana Silva" → "Prof. Ana", "Márcia Souza" →
 * "Márcia"). Vazio quando não há nome.
 */
export function greetingName(fullName = '') {
  const partes = String(fullName ?? '').trim().split(/\s+/).filter(Boolean)
  if (partes.length === 0) return ''
  if (TITULOS.test(partes[0]) && partes.length > 1) return `${partes[0]} ${partes[1]}`
  return partes[0]
}

/**
 * Nome da saudação da sessão. Nome de exibição escolhido nas configurações
 * aparece como a pessoa escreveu; sem escolha (igual ao do backoffice), vale o
 * nome curto do cadastro.
 */
export function greetingFor(user) {
  const shown = String(user?.display_name ?? '').trim()
  const registered = String(user?.name ?? '').trim()
  if (shown && shown !== registered) return shown
  return greetingName(registered)
}

/**
 * Iniciais para o avatar sem foto, ignorando o título ("Prof. Ana Silva" →
 * "AS", "Márcia" → "M").
 */
export function initials(fullName = '') {
  const partes = String(fullName ?? '').trim().split(/\s+/).filter(Boolean)
  const nomes = partes.length > 1 && TITULOS.test(partes[0]) ? partes.slice(1) : partes
  if (nomes.length === 0) return ''
  const primeira = nomes[0][0]
  const ultima = nomes.length > 1 ? nomes[nomes.length - 1][0] : ''
  return (primeira + ultima).toUpperCase()
}

/** Tipos de avaliação. Simulado é treino: fora da média, salvo escolha do professor. */
export const assessmentKinds = [
  { value: 'prova', label: 'Prova' },
  { value: 'trabalho', label: 'Trabalho' },
  { value: 'atividade', label: 'Atividade avaliativa' },
  { value: 'simulado', label: 'Simulado' },
]

/** Padrão de "conta para a média" de cada tipo (espelha assessment.Kind no backend). */
export function countsByDefault(kind) {
  return (kind || 'prova') !== 'simulado'
}

/**
 * Efeito final de "conta para a média": a escolha do professor (true/false)
 * ou, sem escolha (null), o padrão do tipo.
 */
export function countsForGrade(kind, override) {
  return override === null || override === undefined ? countsByDefault(kind) : override
}

/**
 * Texto de ajuda de "Nota": segue o efeito final, não só o tipo. Antes dizia
 * "entra na média" com a caixa desmarcada (a recuperação da F2-07 nasce assim).
 */
export function gradeHint(kind, override) {
  if (countsForGrade(kind, override)) return 'A nota entra na média do aluno.'
  if (override === null || override === undefined) return 'Simulado é treino: por padrão a nota não entra na média.'
  return 'A nota não entra na média do aluno.'
}
