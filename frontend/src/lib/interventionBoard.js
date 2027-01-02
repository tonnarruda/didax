/**
 * A tela de Intervenções do Radar: cada intervenção com a etapa, o que falta e
 * a ação de quem está vendo. Tudo sai do andamento real das atividades.
 */
import { nextStep } from './interventions.js'
import { skillTopic } from './skillTopic.js'

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

/** "João M."; nome sozinho fica como está. */
export function shortName(name = '') {
  const parts = name.trim().split(/\s+/)
  return parts.length > 1 ? `${parts[0]} ${parts.at(-1)[0].toUpperCase()}.` : parts[0]
}

/** "2 alunos (João M., Pedro A.)"; de quatro em diante, "e mais 2". */
export function peopleText(students = []) {
  const names = students.map((s) => shortName(s.name))
  if (names.length === 0) return 'Nenhum aluno'
  const shown = names.length > 3 ? `${names.slice(0, 2).join(', ')} e mais ${names.length - 2}` : names.join(', ')
  return `${plural(names.length, 'aluno', 'alunos')} (${shown})`
}

/** O título dado pela pessoa; o automático ("Intervenção em CÓDIGO") vira o assunto. */
export function boardTitle(it) {
  const auto = `Intervenção em ${(it.skill_codes ?? []).join(', ')}`
  const first = it.skills?.[0]?.description
  if (it.title !== auto || !first) return it.title
  const more = it.skill_codes.length - 1
  return `Intervenção em ${skillTopic(first)}${more > 0 ? ` e mais ${plural(more, 'habilidade', 'habilidades')}` : ''}`
}

const live = (it) => (it.activities ?? []).filter((a) => !a.missing)
const toGrade = (it) => live(it).reduce((n, a) => n + (a.to_grade ?? 0), 0)

const DECIDED = new Set(['reached', 'improving', 'unchanged', 'worse'])
/** Algum aluno já tem questões suficientes depois para comparar. */
const decided = (it) => (it.comparison?.changes ?? []).some((c) => DECIDED.has(c.outcome))

/**
 * A etapa de agora. Separa "waiting" em duas: quem espera é o professor
 * (grade, há entregas para corrigir) ou os alunos (delivery, falta entregar). E
 * "result" também: com questões de menos para todos (more), concluir seria cedo.
 */
export function boardStep(it) {
  const step = nextStep(it)
  if (step === 'result' && !decided(it)) return toGrade(it) > 0 ? 'grade' : 'more'
  return step === 'waiting' ? (toGrade(it) > 0 ? 'grade' : 'delivery') : step
}

const CHIP = {
  grade: { text: 'Aguardando correção da atividade', tone: 'info' },
  activity: { text: 'Falta uma atividade', tone: 'warn' },
  publish: { text: 'Falta publicar a atividade', tone: 'warn' },
  more: { text: 'Poucas questões para concluir', tone: 'warn' },
  result: { text: 'Resultado para avaliar', tone: 'info' },
  delivery: { text: 'Aguardando os alunos', tone: 'plain' },
}

export function stepChip(it) {
  if (it.status === 'done') return { text: 'Concluída', tone: 'good' }
  if (it.status === 'canceled') return { text: 'Cancelada', tone: 'plain' }
  return CHIP[boardStep(it)]
}

const STAGES = {
  activity: [0, 'Falta enviar atividade'],
  publish: [0, 'Falta publicar atividade'],
  delivery: [1, 'Aguardando entregas'],
  grade: [1, 'Aguardando correção'],
  more: [2, 'Falta outra atividade'],
  result: [2, 'Falta concluir'],
}

/** As quatro etapas: feitas, a de agora e as que faltam. Cancelada não tem. */
export function stages(it) {
  if (it.status === 'canceled') return []
  const names = [it.plan ? 'Planejada' : 'Registrada', 'Enviada', 'Corrigida', 'Concluída']
  if (it.status === 'done') return names.map((label) => ({ label, state: 'done' }))
  const [done, now] = STAGES[boardStep(it)]
  const next = ['', 'Atividade', 'Correção', 'Conclusão']
  return names.map((label, i) => {
    if (i <= done) return { label, state: 'done' }
    return i === done + 1 ? { label: now, state: 'now' } : { label: next[i], state: 'next' }
  })
}

const RECOVERED = new Set(['reached', 'improving'])

/**
 * Quem melhorou depois, na mesma conta da Visão geral: aluno em cada
 * habilidade. Só diz "alunos" quando cada um conta uma vez.
 */
export function recovered(it) {
  const list = it.comparison?.changes ?? []
  if (list.length === 0) return null
  return ratio(list.filter((c) => RECOVERED.has(c.outcome)).length, list.length, new Set(list.map((c) => c.student_id)).size)
}

function ratio(better, total, students) {
  const people = students === total
  const noun = people ? plural(total, 'aluno', 'alunos') : `${total} resultados (aluno e habilidade)`
  return { better, total, pct: Math.round((better / total) * 100), text: `${better} de ${noun} ${better === 1 ? 'melhorou' : 'melhoraram'}` }
}

/** A taxa das concluídas no período; null sem nenhuma com resultado. */
export function recoveryRate(effect) {
  const c = effect?.counts
  if (!c?.total) return null
  return ratio((c.reached ?? 0) + (c.improved ?? 0), c.total, new Set((effect.pairs ?? []).map((p) => p.student_id)).size)
}

/** O selo de uma concluída: sucesso só quando todos melhoraram. */
export function resultTag(it) {
  const r = recovered(it)
  if (!r) return { text: 'Sem resultado', tone: 'plain' }
  if (!decided(it)) return { text: 'Pouca evidência', tone: 'plain' }
  if (r.better === r.total) return { text: 'Sucesso', tone: 'good' }
  return r.better > 0 ? { text: 'Avanço parcial', tone: 'warn' } : { text: 'Sem avanço', tone: 'bad' }
}

/** A linha que diz o que falta. */
export function hint(it) {
  if (it.status === 'canceled') return null
  if (it.status === 'done') {
    const r = recovered(it)
    if (r && !decided(it)) return { tone: 'plain', text: 'Concluída com poucas questões: não dá para dizer quem melhorou.' }
    return { tone: 'plain', text: r ? `Resultado: ${r.text} depois da intervenção.` : 'Concluída sem atividade corrigida: não há resultado para comparar.' }
  }
  const sent = live(it).filter((a) => a.status !== 'draft').at(-1)
  switch (boardStep(it)) {
    case 'grade': {
      const n = toGrade(it)
      return { tone: 'warn', text: live(it).filter((a) => a.to_grade > 0).length > 1
        ? `${plural(n, 'entrega aguarda', 'entregas aguardam')} correção.`
        : `${plural(n, 'aluno já entregou a atividade e aguarda', 'alunos já entregaram a atividade e aguardam')} correção.` }
    }
    case 'activity':
      return { tone: 'tip', text: `Próximo passo: enviar uma atividade de ${topicOf(it)}.` }
    case 'publish':
      return { tone: 'warn', text: 'A atividade está em rascunho: nenhum aluno recebeu ainda.' }
    case 'more':
      return { tone: 'warn', text: 'As questões corrigidas ainda são poucas para dizer quem melhorou. Envie outra atividade.' }
    case 'result':
      return { tone: 'tip', text: `Já há resultado: ${recovered(it).text}. Avalie e conclua.` }
    default:
      return { tone: 'plain', text: `${sent?.submitted ?? 0} de ${plural(sent?.recipients ?? 0, 'aluno entregou', 'alunos entregaram')} a atividade.` }
  }
}

const topicOf = (it) => {
  const t = it.skills?.[0]?.description ? skillTopic(it.skills[0].description) : ''
  // Assunto cortado no meio não serve de frase: vai o código.
  return t && !t.endsWith('…') ? t.charAt(0).toLowerCase() + t.slice(1) : (it.skill_codes ?? []).join(', ')
}

/** "1 atividade aplicada", só com as que os alunos receberam. */
export function activitiesText(it) {
  const n = live(it).filter((a) => a.status !== 'draft').length
  return n === 0 ? 'Nenhuma atividade aplicada' : plural(n, 'atividade aplicada', 'atividades aplicadas')
}

/**
 * A ação principal. Só o professor envia, publica e corrige; a coordenação que
 * conduz pode concluir; a direção acompanha e não recebe botão de ação.
 */
export function boardAction(it, role) {
  if (it.status !== 'active' || !it.can_manage) return null
  const page = `/radar/intervencoes/${it.id}`
  const step = boardStep(it)
  if (step === 'result') return { label: 'Avaliar resultado', to: page }
  if (role !== 'professor') return null
  if (step === 'activity') return { label: 'Enviar atividade', to: `${page}?atividade=1`, icon: 'plus' }
  if (step === 'more') return { label: 'Enviar atividade', to: `${page}?atividade=1`, icon: 'plus' }
  if (step === 'publish') return { label: 'Publicar atividade', to: `/avaliacoes/${live(it).find((a) => a.status === 'draft').id}` }
  if (step === 'grade') return { label: 'Corrigir atividade', to: `/correcoes/${live(it).find((a) => a.to_grade > 0).id}`, dot: true }
  return null
}

const URGENCY = ['grade', 'publish', 'activity', 'more', 'result', 'delivery']
const PENDING = {
  grade: ['Aguardando correção', 'Urgente • Corrigir'],
  publish: ['Falta publicar', 'Publicar atividade'],
  activity: ['Falta uma atividade', 'Enviar atividade'],
  more: ['Falta outra atividade', 'Enviar atividade'],
  result: ['Resultado pronto', 'Avaliar e concluir'],
}

/** O próximo passo mais urgente entre as em andamento; null quando só falta o aluno. */
export function pendingAction(list) {
  const active = list.filter((it) => it.origin !== 'letramento' && it.status === 'active')
  const step = URGENCY.find((s) => PENDING[s] && active.some((it) => boardStep(it) === s))
  if (!step) return null
  const at = active.filter((it) => boardStep(it) === step)
  const students = step === 'grade' && at.length === 1 ? toGrade(at[0]) : countStudents(at)
  const where = at.length > 1 ? `${at.length} intervenções` : at[0].skill_codes.join(', ')
  return { step, value: PENDING[step][0], chip: PENDING[step][1], urgent: step === 'grade', sub: `${plural(students, 'aluno', 'alunos')} em ${where}` }
}

/** Alunos diferentes, uma vez cada, nas duas origens. */
export function countStudents(list) {
  return new Set(list.flatMap((it) => (it.origin === 'letramento' ? it.student_ids ?? [] : (it.students ?? []).map((s) => s.id)))).size
}

const plain = (s) => String(s ?? '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()

export const ORDERS = [
  { value: 'recentes', label: 'Recentes' },
  { value: 'proxima', label: 'Próxima ação' },
  { value: 'turma', label: 'Turma' },
]

/** Busca por título, assunto, habilidade, turma ou aluno, e a ordem pedida. */
export function boardView(list, { q = '', order = 'recentes' } = {}) {
  const words = plain(q).split(/\s+/).filter(Boolean)
  const found = list.filter((it) => {
    const text = plain([
      it.origin, it.class_name, it.subject, it.title, ...(it.skill_codes ?? []), ...(it.skills ?? []).map((s) => s.description),
      ...(it.students ?? []).map((s) => s.name), ...(it.student_names ?? []), it.recommendation?.skill, it.recommendation?.activity,
    ].join(' '))
    return words.every((w) => text.includes(w))
  })
  const rank = (it) => (it.origin === 'letramento' || it.status !== 'active' ? URGENCY.length : URGENCY.indexOf(boardStep(it)))
  if (order === 'proxima') return [...found].sort((a, b) => rank(a) - rank(b))
  if (order === 'turma') return [...found].sort((a, b) => String(a.class_name).localeCompare(String(b.class_name), 'pt-BR', { numeric: true }))
  return found
}

/** As últimas concluídas do Radar, da mais nova para a mais antiga. */
export function recentlyDone(list) {
  return list.filter((it) => it.origin !== 'letramento' && it.status === 'done')
    .sort((a, b) => String(b.closed_at ?? '').localeCompare(String(a.closed_at ?? '')))
}

/** De qual intervenção mostrar materiais: a que está sem atividade; senão, a primeira. */
export function materialsFor(list) {
  const active = list.filter((it) => it.origin !== 'letramento' && it.status === 'active')
  return active.find((it) => boardStep(it) === 'activity') ?? active[0] ?? null
}

/**
 * O que a escola já tem para a habilidade: planos, avaliações e questões. A
 * prova que esta turma já recebeu fica de fora: não é material novo para ela.
 */
export function skillMaterials(code, classId, { plans = [], assessments = [], questions = [] } = {}) {
  const has = (xs) => (xs ?? []).includes(code)
  const out = [
    ...plans.filter((p) => (p.content?.skills ?? []).some((s) => s.code === code))
      .map((p) => ({ id: p.id, kind: 'plan', label: 'Plano de aula', title: p.info?.title ?? p.title, to: `/planos/${p.id}` })),
    ...assessments.filter((a) => a.status !== 'trashed' && !a.intervention_id && !(a.class_ids ?? []).includes(classId) && (a.items ?? []).some((q) => has(q.skill_codes)))
      .map((a) => ({ id: a.id, kind: 'assessment', label: a.kind === 'atividade' ? 'Atividade' : 'Avaliação', title: a.title, to: `/avaliacoes/${a.id}` })),
  ].slice(0, 3)
  const n = questions.filter((q) => has(q.skill_codes)).length
  if (n > 0) out.push({ id: 'questions', kind: 'question', label: 'Banco de questões', title: plural(n, 'questão', 'questões'), to: '/banco-de-questoes' })
  return out
}

const day = (iso) => (iso ? new Date(iso).toLocaleDateString('pt-BR') : '')

/** A lista da tela em planilha. */
export function interventionRows(list) {
  return [
    ['Intervenção', 'Turma', 'Disciplina', 'Habilidades', 'Alunos', 'Situação', 'Criada em', 'Concluída em'],
    ...list.map((it) => (it.origin === 'letramento'
      ? [it.recommendation?.activity || it.recommendation?.skill || it.title || 'Intervenção do Letramento', it.class_name, 'Letramento', it.recommendation?.skill, (it.student_names ?? []).join(', '), it.group === 'active' ? 'Em andamento' : 'Encerrada', day(it.created_at), '']
      : [boardTitle(it), it.class_name, it.subject, (it.skill_codes ?? []).join(', '), (it.students ?? []).map((s) => s.name).join(', '), stepChip(it).text, day(it.created_at), day(it.closed_at)])),
  ]
}
