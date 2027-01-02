/**
 * Radar: o que cada papel vê e os textos do módulo. As regras (situação,
 * prioridade, conclusão, efeito) são do servidor; aqui só se arruma e se diz
 * em português. Nada daqui vai para a tela do aluno.
 */
import { pct } from './diagnosis.js'
import { hasModule, Module } from './modules.js'

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

// ---- Seções por papel ------------------------------------------------------

const MANAGERS = ['coordenador', 'diretor', 'administrador']
// A administração vê os números da escola, mas não os dados de intervenção
// nem de investigação de cada aluno (matriz de acesso).
const FOLLOWS = ['professor', 'coordenador', 'diretor']

const SECTIONS = [
  { id: 'geral', path: '/radar', label: 'Visão geral', end: true },
  { id: 'diagnostico', path: '/radar/diagnostico', label: 'Diagnóstico' },
  { id: 'investigacoes', path: '/radar/investigacoes', label: 'Investigações' },
  { id: 'intervencoes', path: '/radar/intervencoes', label: 'Intervenções' },
  { id: 'evolucao', path: '/radar/evolucao', label: 'Evolução histórica' },
]

/** As seções do Radar que a sessão abre: recurso contratado e papel. */
export function radarSections(user) {
  const role = user?.role ?? 'professor'
  const radar = hasModule(user, Module.radar)
  const can = {
    // A visão da gestão é dos Painéis (Core); a do professor é do Radar.
    geral: MANAGERS.includes(role) ? radar || hasModule(user, Module.paineis) : role === 'professor' && radar,
    diagnostico: radar && (MANAGERS.includes(role) || role === 'professor'),
    investigacoes: radar && FOLLOWS.includes(role),
    intervencoes: radar && FOLLOWS.includes(role),
    // Média da turma, sem dado de aluno: a administração também vê.
    evolucao: radar && (MANAGERS.includes(role) || role === 'professor'),
  }
  return SECTIONS.filter((s) => can[s.id])
}

export function canRadar(user, section) {
  return radarSections(user).some((s) => s.id === section)
}

export function radarOn(user) {
  return radarSections(user).length > 0
}

/** Endereço novo de um link de antes do módulo único, sem o prefixo do papel. */
export function legacyRadarPath(pathname = '') {
  const path = pathname.replace(/^\/(coordenador|diretor)(?=\/)/, '')
  const literacy = /^\/intervencoes\/letramento\/(.+)$/.exec(path)
  if (literacy) return `/letramento/intervencoes/${literacy[1]}`
  if (path === '/gestao') return '/radar'
  return `/radar${path}`.replace(/\/$/, '')
}

// ---- O que acompanha a situação ---------------------------------------------

export const PRIORITY = {
  high: { label: 'Prioridade alta', tone: 'neg' },
  medium: { label: 'Prioridade média', tone: 'warn' },
  low: { label: 'Prioridade baixa', tone: 'muted' },
}

/** Por que a lacuna tem essa prioridade, em frases curtas. */
export function priorityReasons(skill) {
  const text = {
    dependents: `${plural(skill?.dependents ?? 0, 'habilidade depende', 'habilidades dependem')} desta`,
    recurrence: 'a dificuldade se repetiu em mais de uma avaliação',
    difficulty: 'dificuldade identificada',
    low_percent: 'acerto abaixo de 25%',
    confidence: 'evidência forte',
  }
  return (skill?.priority_reasons ?? [])
    .map((r) => (r === 'dependents' && !skill?.dependents ? 'outras habilidades dependem desta' : text[r]))
    .filter(Boolean)
}

/**
 * O que a situação sozinha não diz, numa linha: provas que se contradizem, a
 * conclusão de uma investigação e a possível causa. '' quando não há nada.
 */
export function skillNote(skill) {
  const causes = possibleCauses(skill)
  return [
    skill?.conflicting && 'Foi bem numa avaliação e mal em outra.',
    skill?.investigation && `Investigação: ${conclusionInfo(skill.investigation.conclusion).short}.`,
    causes.length > 0 && `Possível causa: ${causes.map(causeText).join('; ')}.`,
  ].filter(Boolean).join(' ')
}

/** Habilidades anteriores que também estão em dificuldade: possível causa. */
export function possibleCauses(skill) {
  return skill?.possible_causes ?? (skill?.prerequisites ?? []).filter((p) => p.possible_cause)
}

/** "EF05MA08, 40% em 5 questões". */
export function causeText(c) {
  if (!c.questions) return `${c.skill_code}, pela investigação`
  return `${c.skill_code}, ${pct(c.percent)} em ${plural(c.questions, 'questão', 'questões')}`
}

// ---- Investigação ----------------------------------------------------------

export const CONCLUSION = {
  confirmed: { label: 'Dificuldade confirmada', short: 'dificuldade confirmada', tone: 'negative' },
  prerequisite: { label: 'Possível causa em habilidade anterior', short: 'possível causa', tone: 'warning' },
  not_confirmed: { label: 'Dificuldade não confirmada', short: 'não confirmada', tone: 'positive' },
  inconclusive: { label: 'Inconclusiva', short: 'inconclusiva', tone: 'neutral' },
}

export function conclusionInfo(c) {
  return CONCLUSION[c] ?? CONCLUSION.inconclusive
}

const END_REASON = {
  enough_evidence: 'Terminou porque as respostas já bastavam para concluir.',
  question_limit: 'Terminou no limite de questões.',
  no_more_questions: 'Terminou porque acabaram as questões que serviam.',
  closed_by_teacher: 'Encerrada antes do fim.',
}

export function endReasonText(r) {
  return END_REASON[r] ?? ''
}

/** O que a conclusão quer dizer e o que fazer com ela. */
export function conclusionText(inv) {
  switch (inv?.conclusion) {
    case 'confirmed':
      return `As respostas confirmam a dificuldade em ${inv.skill_code}.`
    case 'prerequisite':
      return `A dificuldade em ${inv.skill_code} se confirmou, e o aluno também errou ${inv.prerequisite_code}, que vem antes. Pode ser a causa: vale retomar ${inv.prerequisite_code} primeiro.`
    case 'not_confirmed':
      return `O aluno acertou questões médias ou difíceis de ${inv.skill_code}. A dificuldade não se confirmou.`
    case 'inconclusive':
      return 'As respostas não permitem concluir. O diagnóstico continua como estava.'
    default:
      return ''
  }
}

/** Situação de uma investigação na lista. */
export function investigationStatus(inv) {
  if (inv.status === 'done') return conclusionInfo(inv.conclusion)
  if (inv.answered === 0) return { label: 'Aguardando o aluno começar', tone: 'warning' }
  return { label: `Respondendo · ${plural(inv.answered, 'questão', 'questões')}`, tone: 'primary' }
}

// ---- Quadro de investigações ------------------------------------------------

const newest = (a, b) => (a.created_at < b.created_at ? 1 : -1)
const skillKey = (x) => `${(x.subject ?? '').toLocaleLowerCase('pt-BR')}|${x.skill_code}`

/**
 * As investigações reunidas por habilidade na turma, que é como o professor
 * pensa nelas. Cada aluno conta uma vez: a conclusão mais nova dele vale até
 * sair outra, mesmo com uma investigação nova em andamento.
 */
export function investigationGroups(list = []) {
  const map = new Map()
  for (const inv of [...list].sort(newest)) {
    const id = `${inv.class_id}|${skillKey(inv)}`
    if (!map.has(id)) map.set(id, { id, kind: 'group', class_id: inv.class_id, class_name: inv.class_name, subject: inv.subject, skill_code: inv.skill_code, description: inv.description, updated_at: inv.created_at, items: [] })
    map.get(id).items.push(inv)
  }
  return [...map.values()].map((g) => {
    const perStudent = (list) => list.filter((x, i, all) => all.findIndex((y) => y.student_id === x.student_id) === i)
    const total = perStudent(g.items).length
    const finished = perStudent(g.items.filter((x) => x.status === 'done'))
    const counts = Object.fromEntries(Object.keys(CONCLUSION).map((c) => [c, finished.filter((x) => (x.conclusion ?? 'inconclusive') === c).length]))
    return { ...g, total, finished: finished.length, counts, status: g.items.some((x) => x.status !== 'done') ? 'open' : 'done' }
  })
}

/** O conjunto liberado ou em preparo de um grupo: o que dá para usar vem antes. */
export function kitFor(kits = [], group) {
  const same = kits.filter((k) => skillKey(k) === skillKey(group))
  return same.find((k) => k.status === 'released') ?? same[0] ?? null
}

/**
 * Os cartões da tela: os grupos e, em preparo, os conjuntos que ainda não
 * foram a nenhum aluno. Na turma filtrada, o preparo vale pela disciplina e ano.
 */
export function investigationBoard({ investigations = [], kits = [], classes = [], classId = '', subject = '' }) {
  const groups = investigationGroups(investigations)
  const used = new Set(groups.map(skillKey))
  const room = classes.find((c) => c.id === classId)
  const same = (a, b) => (a ?? '').toLocaleLowerCase('pt-BR') === (b ?? '').toLocaleLowerCase('pt-BR')
  const prep = kits.filter((k) => k.status !== 'released' || !used.has(skillKey(k)))
    .map((k) => ({ ...k, kind: 'kit', kit_status: k.status, status: 'prep' }))
  return [
    ...prep.filter((k) => !classId || (same(k.grade, room?.grade) && (room?.subjects ?? room?.my_subjects ?? []).some((s) => same(s, k.subject)))),
    ...groups.filter((g) => !classId || g.class_id === classId).sort((a, b) => (a.status === b.status ? newest({ created_at: a.updated_at }, { created_at: b.updated_at }) : a.status === 'open' ? -1 : 1)),
  ].filter((x) => !subject || same(x.subject, subject))
}

/** O quadro em planilha. Em preparo ainda não há turma nem aluno. */
export function investigationRows(items) {
  return [
    ['Habilidade', 'Descrição', 'Disciplina', 'Turma ou ano', 'Situação', 'Alunos', 'Com conclusão', ...Object.values(CONCLUSION).map((c) => c.label)],
    ...items.map((x) => (x.kind === 'kit'
      ? [x.skill_code, x.description, x.subject, x.grade, x.kit_status === 'released' ? 'Pronta para enviar' : 'Em preparo', '', '', ...Object.keys(CONCLUSION).map(() => '')]
      : [x.skill_code, x.description, x.subject, x.class_name, x.status === 'done' ? 'Concluída' : 'Em andamento', x.total, x.finished, ...Object.keys(CONCLUSION).map((c) => x.counts[c])])),
  ]
}

/** Quanto do estoque mínimo está pronto (questão existente e revisada). */
export function kitStock(kit) {
  const rows = (kit?.slots ?? []).map((s) => ({
    ...s,
    reviewed: Math.min(s.need, (kit.questions ?? []).filter((q) => q.reviewed && q.skill_code === s.skill_code && (!s.difficulty || q.difficulty === s.difficulty)).length),
  }))
  return { rows, need: rows.reduce((n, r) => n + r.need, 0), reviewed: rows.reduce((n, r) => n + r.reviewed, 0) }
}

/** O caminho do aluno, uma questão por passo. */
export function adaptivePath(inv) {
  return (inv?.answers ?? []).map((a) => ({
    label: a.skill_code === inv.skill_code ? DIFFICULTY[a.difficulty] ?? 'Questão' : a.skill_code,
    correct: a.correct,
  }))
}

export const DIFFICULTY = { easy: 'Fácil', medium: 'Média', hard: 'Difícil' }
export const LETTERS = 'ABCDEF'

/** "Faltam 4 questões e 3 revisões" ou "Pronto para liberar". */
export function kitProgress(kit) {
  if (kit.status === 'released') return 'Liberado para investigar'
  const parts = []
  if (kit.missing > 0) parts.push(plural(kit.missing, 'questão', 'questões'))
  if (kit.unreviewed > 0) parts.push(plural(kit.unreviewed, 'revisão', 'revisões'))
  if (parts.length === 0) return 'Pronto para liberar'
  return `${kit.missing + kit.unreviewed === 1 ? 'Falta' : 'Faltam'} ${parts.join(' e ')}`
}

/** Questões do conjunto por habilidade: a investigada primeiro, depois as anteriores. */
export function kitGroups(kit) {
  const order = { easy: 0, medium: 1, hard: 2 }
  const heads = [
    { skill_code: kit.skill_code, description: kit.description, target: true },
    ...(kit.prerequisites ?? []).map((p) => ({ ...p, target: false })),
  ]
  return heads.map((h) => ({
    ...h,
    slots: (kit.slots ?? []).filter((s) => s.skill_code === h.skill_code),
    questions: (kit.questions ?? []).filter((x) => x.skill_code === h.skill_code).sort((a, b) => order[a.difficulty] - order[b.difficulty]),
  }))
}

const SKIP = {
  already_open: ['já tem uma investigação aberta nesta habilidade', 'já têm uma investigação aberta nesta habilidade'],
  no_access: ['ainda não tem acesso ao Didax', 'ainda não têm acesso ao Didax'],
}

/** Resumo de quem entrou e quem ficou de fora ao iniciar, juntando por motivo. */
export function startSummary(res) {
  const n = res.items?.length ?? 0
  const byReason = new Map()
  for (const s of res.skipped ?? []) byReason.set(s.reason, [...(byReason.get(s.reason) ?? []), s.student_name])
  const out = [...byReason].map(([reason, names]) => {
    const [one, many] = SKIP[reason] ?? ['ficou de fora', 'ficaram de fora']
    return `${new Intl.ListFormat('pt-BR').format(names)} ${names.length === 1 ? one : many}.`
  })
  const head = n === 0 ? 'Nenhuma atividade enviada.' : `Atividade enviada para ${plural(n, 'aluno', 'alunos')}.`
  return { tone: n === 0 ? 'info' : 'success', text: [head, ...out].join(' ') }
}

// ---- Plano da intervenção --------------------------------------------------

export const EMPTY_PLAN = { objective: '', strategies: '', activities: '', success_criteria: '' }

const lines = (v) => (Array.isArray(v) ? v.join('\n') : v ?? '')
const items = (v) => String(v ?? '').split('\n').map((x) => x.trim()).filter(Boolean)

/** Plano da API → campos do formulário (uma estratégia ou atividade por linha). */
export function planToForm(plan) {
  if (!plan) return { ...EMPTY_PLAN }
  return { objective: plan.objective ?? '', strategies: lines(plan.strategies), activities: lines(plan.activities), success_criteria: plan.success_criteria ?? '' }
}

/** Formulário → plano da API; null quando está todo vazio. */
export function formToPlan(form) {
  const plan = {
    objective: (form?.objective ?? '').trim(), strategies: items(form?.strategies),
    activities: items(form?.activities), success_criteria: (form?.success_criteria ?? '').trim(),
  }
  return planEmpty(plan) ? null : plan
}

export function planEmpty(plan) {
  return !plan || !(plan.objective || plan.success_criteria || plan.strategies?.length || plan.activities?.length)
}

// ---- Efeito das intervenções ------------------------------------------------

/** Nunca "por causa da intervenção": o número diz só o que veio depois. */
export const RESULTS = [
  { id: 'reached', label: 'Atingiram o critério', tone: 'positive' },
  { id: 'improved', label: 'Melhoraram depois', tone: 'primary' },
  { id: 'unchanged', label: 'Sem mudança', tone: 'warning' },
  { id: 'worse', label: 'Pioraram', tone: 'negative' },
  { id: 'insufficient_evidence', label: 'Sem evidência suficiente', tone: 'neutral' },
]

/** As cinco situações em três grupos, para a barra. Sem evidência fica à parte. */
export function effectGroups(counts) {
  return [
    { id: 'better', label: 'Melhoraram', ids: ['reached', 'improved'] },
    { id: 'same', label: 'Sem mudança ou pioraram', ids: ['unchanged', 'worse'] },
    { id: 'thin', label: 'Sem evidência suficiente', ids: ['insufficient_evidence'] },
  ].map((g) => ({ ...g, n: g.ids.reduce((sum, id) => sum + (counts?.[id] ?? 0), 0) }))
}

/** "sem movimento há 21 dias". */
export function idleText(it) {
  return `sem movimento há ${plural(it.idle_days, 'dia', 'dias')}`
}
