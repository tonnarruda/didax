/**
 * Visão geral e Evolução do Radar: textos e proporções da tela. As contagens
 * e os critérios são do servidor.
 */
import { effectGroups } from './radar.js'

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

/** Porcentagem inteira de n em total, entre 0 e 100; 0 sem total. */
export function share(n, total) {
  return total > 0 ? Math.min(100, Math.round((n / total) * 100)) : 0
}

/** Porcentagens inteiras que somam 100 (maiores restos). */
export function shares(values) {
  const total = values.reduce((a, b) => a + b, 0)
  if (total === 0) return values.map(() => 0)
  const raw = values.map((v) => (v / total) * 100)
  const out = raw.map(Math.floor)
  let left = 100 - out.reduce((a, b) => a + b, 0)
  for (const i of raw.map((_, i) => i).sort((a, b) => (raw[b] - out[b]) - (raw[a] - out[a]))) {
    if (left-- <= 0) break
    out[i] += 1
  }
  return out
}

/** Os períodos do filtro, com o de hoje marcado. */
export function periodOptions(data) {
  const name = (p) => p.name.replace(/\b(bi|tri|se)mestre/, (w) => w[0].toUpperCase() + w.slice(1))
  return (data?.periods ?? []).map((p) => ({ value: p.id, label: p.id === data.current_period ? `${name(p)} (Atual)` : name(p) }))
}

/** "bimestre", "trimestre", "semestre" ou "ano", pelo período escolhido. */
export function periodWord(period) {
  if (/^\d{4}$/.test(period?.id ?? '')) return 'ano'
  return /(bi|tri|se)mestre/i.exec(period?.name ?? '')?.[0].toLowerCase() ?? 'período'
}

export const PRIORITY_TEXT = {
  high: 'Prioridade pedagógica alta',
  medium: 'Prioridade pedagógica média',
  low: 'Prioridade pedagógica baixa',
}

/** Por que a turma e disciplina ainda não têm diagnóstico. */
export function gapText(kind, period) {
  if (kind === 'insufficient') return `Faltam diagnósticos para fechar o ${periodWord(period)}`
  return kind === 'no_skill_data' ? 'Sem dados de desempenho por habilidade' : 'Nenhum aluno avaliado ainda'
}

/** "EF06MA07 e EF07MA02 pendentes"; de três em diante, "e mais 2". */
export function codesText(skills = []) {
  const codes = skills.map((s) => s.skill_code)
  if (codes.length === 0) return ''
  if (codes.length === 1) return `${codes[0]} pendente`
  if (codes.length === 2) return `${codes[0]} e ${codes[1]} pendentes`
  return `${codes[0]}, ${codes[1]} e mais ${codes.length - 2} pendentes`
}

/** "1 aluno com dificuldade severa"; severa é acerto abaixo de 25%. */
export function actionTitle(action) {
  const n = action.students.length
  const head = `${plural(n, 'aluno', 'alunos')} com dificuldade`
  if (!action.severe) return head
  return action.severe === n ? `${head} severa` : `${head}, ${action.severe} severa`
}

/** A barra de uma habilidade, sobre todos os alunos das turmas avaliadas. */
export function skillBar(s) {
  const ok = Math.max(0, s.evaluated - s.students)
  const thin = Math.max(0, s.enrolled - s.evaluated)
  return {
    ok: s.enrolled > 0 ? (ok / s.enrolled) * 100 : 0,
    hit: s.enrolled > 0 ? (s.students / s.enrolled) * 100 : 0,
    text: `${s.students} com dificuldade, ${ok} sem dificuldade, ${thin} ainda sem avaliação suficiente`,
  }
}

const LABELS = { better: 'Melhoraram (Recuperados)' }

/**
 * O antes e depois das intervenções concluídas; null sem nenhuma. A conta é
 * por aluno em cada habilidade: só diz "alunos" quando cada um conta uma vez.
 */
export function effectSummary(effect) {
  const total = effect?.counts?.total ?? 0
  if (total === 0) return null
  const groups = effectGroups(effect.counts)
  const pcts = shares(groups.map((g) => g.n))
  const better = groups[0].n
  const once = new Set((effect.pairs ?? []).map((p) => p.student_id)).size === total
  const noun = once ? plural(total, 'aluno', 'alunos') : `${total} resultados (aluno e habilidade)`
  const verb = once ? (better === 1 ? 'recuperou' : 'recuperaram') : (better === 1 ? 'mostra recuperação' : 'mostram recuperação')
  const reached = effect.counts.reached ?? 0
  return {
    pct: pcts[0], reached,
    groups: groups.map((g, i) => ({ ...g, label: LABELS[g.id] ?? g.label, pct: pcts[i] })),
    text: `${better} de ${noun} ${verb} nota/habilidade`,
    goal: reached > 0 ? `${reached} de ${total} ${reached === 1 ? 'atingiu' : 'atingiram'} a meta` : 'Nenhum atingiu a meta ainda',
  }
}
