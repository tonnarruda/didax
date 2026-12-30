/**
 * Intervenção pedagógica (F2-08): rótulos e resumos da tela. As regras de
 * quem vê e quem conduz são do servidor (can_manage).
 */
import { pct, statusInfo } from './diagnosis.js'

export const INTERVENTION_STATUS = {
  active: { label: 'Em andamento', tone: 'info' },
  done: { label: 'Concluída', tone: 'ok' },
  canceled: { label: 'Cancelada', tone: 'muted' },
}

export const STATUS_FILTERS = [
  { value: '', label: 'Todas' },
  { value: 'active', label: 'Em andamento' },
  { value: 'done', label: 'Concluídas' },
  { value: 'canceled', label: 'Canceladas' },
]

export function interventionStatus(status) {
  return INTERVENTION_STATUS[status] ?? { label: status || '—', tone: 'muted' }
}

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

/** "7º A • Ciências • EF07CI02 • 3 alunos • 1 atividade • Resp.: Prof. Ana". */
export function interventionMeta(it) {
  return [
    it.class_name,
    it.subject,
    (it.skill_codes ?? []).join(', '),
    plural(it.students?.length ?? 0, 'aluno', 'alunos'),
    plural(it.activities?.length ?? 0, 'atividade', 'atividades'),
    it.responsible_name ? `Resp.: ${it.responsible_name}` : '',
  ].filter(Boolean).join(' • ')
}

/** "2 de 3 enviaram"; atividade apagada: "Atividade removida". */
export function activityProgress(a) {
  if (a.missing) return 'Atividade removida'
  // O selo já diz "Rascunho"; aqui, o que isso significa para o andamento.
  if (a.status === 'draft') return 'Ainda não publicada: nenhum aluno recebeu'
  return `${a.submitted} de ${a.recipients} ${a.submitted === 1 ? 'enviou' : 'enviaram'}`
}

/**
 * A foto do diagnóstico por aluno: nome e a situação em cada habilidade
 * ("Dificuldade em EF07CI02, 25%"). Aluno fora da foto não aparece.
 */
export function baselineRows(it) {
  const names = Object.fromEntries((it.students ?? []).map((s) => [s.id, s.name]))
  const rows = new Map()
  for (const st of it.baseline?.students ?? []) {
    const row = rows.get(st.student_id) ?? { id: st.student_id, name: names[st.student_id] || 'Aluno fora da turma', skills: [] }
    row.skills.push(`${statusInfo(st.status).short} em ${st.skill_code}, ${pct(st.percent)}`)
    rows.set(st.student_id, row)
  }
  return [...rows.values()].sort((a, b) => a.name.localeCompare(b.name, 'pt-BR'))
}

/** As intervenções em andamento da turma que trabalham a habilidade. */
export function activeForSkill(list, classId, skill) {
  return (list ?? []).filter((it) => it.status === 'active' && it.class_id === classId && (it.skill_codes ?? []).includes(skill))
}

/** "Concluída em 04/12/2026" ou "Aberta em 01/12/2026". */
export function interventionDates(it) {
  const day = (iso) => (iso ? new Date(iso).toLocaleDateString('pt-BR') : '')
  const opened = `Aberta em ${day(it.created_at)}`
  if (it.status === 'done' && it.closed_at) return `${opened} · concluída em ${day(it.closed_at)}`
  if (it.status === 'canceled' && it.closed_at) return `${opened} · cancelada em ${day(it.closed_at)}`
  return opened
}

/**
 * Antes e depois (F2-09). Regra do PRD: uma melhora isolada não conta como
 * domínio; "Atingiu o critério" exige evidência suficiente depois.
 */
export const OUTCOME = {
  reached: { label: 'Atingiu o critério', tone: 'ok' },
  improving: { label: 'Melhorou, ainda com dificuldade ou hipótese', tone: 'info' },
  unchanged: { label: 'Sem mudança', tone: 'warn' },
  worse: { label: 'Piorou', tone: 'neg' },
  isolated_gain: { label: 'Melhora isolada (ainda não conta)', tone: 'info' },
  insufficient: { label: 'Pouca evidência depois', tone: 'muted' },
  no_evidence: { label: 'Sem resultado depois', tone: 'muted' },
}

export function outcomeInfo(o) {
  return OUTCOME[o] ?? { label: o || '—', tone: 'muted' }
}

/** "Faltam 1 questão e 1 avaliação para contar"; nada quando já conta. */
export function missingText(ch) {
  const q = ch.missing_questions ?? 0
  const a = ch.missing_assessments ?? 0
  if (!q && !a) return ''
  const parts = []
  if (q) parts.push(plural(q, 'questão', 'questões'))
  if (a) parts.push(plural(a, 'avaliação', 'avaliações'))
  return `${q + a === 1 ? 'Falta' : 'Faltam'} ${parts.join(' e ')} para contar`
}

const situation = (st) => `${statusInfo(st.status).short}, ${pct(st.percent)}`

/** Linhas da tabela: aluno, habilidade, antes, depois, resultado e o que falta. */
export function comparisonRows(it) {
  const names = Object.fromEntries((it.students ?? []).map((s) => [s.id, s.name]))
  return (it.comparison?.changes ?? []).map((ch) => ({
    key: `${ch.student_id}|${ch.skill_code}`,
    name: names[ch.student_id] || 'Aluno fora da turma',
    skill: ch.skill_code,
    before: situation(ch.before),
    after: ch.after ? pct(ch.after.percent) : '—',
    afterEvidence: ch.after ? `${plural(ch.after.questions, 'questão', 'questões')} em ${plural(ch.after.assessments, 'avaliação', 'avaliações')}` : '',
    delta: typeof ch.delta === 'number' ? `${ch.delta > 0 ? '+' : ''}${ch.delta.toLocaleString('pt-BR', { maximumFractionDigits: 1 })} p.p.` : '',
    outcome: ch.outcome,
    missing: missingText(ch),
  })).sort((a, b) => a.skill.localeCompare(b.skill) || OUTCOME_ORDER.indexOf(a.outcome) - OUTCOME_ORDER.indexOf(b.outcome) ||
    a.name.localeCompare(b.name, 'pt-BR'))
}

// O que pede atenção primeiro (mesma ordem do servidor), depois o nome.
const OUTCOME_ORDER = ['worse', 'unchanged', 'no_evidence', 'insufficient', 'isolated_gain', 'improving', 'reached']

/** "2 de 5 atingiram o critério · média dos 4 com resultado depois: 25% → 61%". */
export function skillSummaryText(s) {
  const reached = s.counts?.reached ?? 0
  const head = `${reached} de ${s.students} ${reached === 1 ? 'atingiu' : 'atingiram'} o critério`
  if (!s.compared) return `${head} · ninguém tem resultado depois ainda`
  return `${head} · média ${s.compared === 1 ? 'do aluno' : `dos ${s.compared}`} com resultado depois: ${pct(s.before_avg)} → ${pct(s.after_avg)}`
}

/** Resumo de uma linha para a lista (só com a comparação congelada). */
export function resultLine(it) {
  const skills = it.comparison?.skills ?? []
  if (!it.frozen || skills.length === 0) return ''
  const reached = skills.reduce((n, s) => n + (s.counts?.reached ?? 0), 0)
  const total = skills.reduce((n, s) => n + s.students, 0)
  return `Resultado: ${reached} de ${total} ${reached === 1 ? 'atingiu' : 'atingiram'} o critério`
}

/** Atividade corrigida antes da abertura não entra no "depois". */
export function activityEvidenceNote(a) {
  if (a.missing || a.status === 'draft') return ''
  if (a.evidence_after > 0) return `${plural(a.evidence_after, 'aluno', 'alunos')} com nota depois da abertura`
  if (a.evidence_before > 0) return 'Corrigida antes da intervenção: fica fora do depois'
  return ''
}

/** Tom da situação/resultado → selo do padrão (pe-tag). */
export function tagTone(tone) {
  return { ok: 'positive', info: 'primary', warn: 'warning', neg: 'negative' }[tone] ?? 'neutral'
}

/** Quantos alunos já têm resultado depois da abertura. */
export function resultCount(it) {
  const seen = new Set()
  for (const ch of it?.comparison?.changes ?? []) {
    if (ch.outcome && ch.outcome !== 'no_evidence') seen.add(ch.student_id)
  }
  return seen.size
}

/**
 * Em que ponto do ciclo a intervenção está (alunos → atividade → resultado
 * → conclusão), para a tela mostrar o próximo passo em vez de a pessoa
 * descobrir rolando a página:
 * - closed: concluída ou cancelada;
 * - activity: em andamento e sem atividade que meça o depois;
 * - publish: as atividades que podem medir o depois ainda são rascunho
 *   (a recuperação nasce assim): nenhum aluno recebeu, não há o que corrigir;
 * - waiting: tem atividade publicada que pode medir o depois, ainda sem nota;
 * - result: já há resultado para avaliar e concluir.
 *
 * Antes não havia "publish": recuperação em rascunho já mostrava "aguardando a
 * correção" (QA IA-PROFESSOR A-37).
 */
export function nextStep(it) {
  if (!it || it.status !== 'active') return 'closed'
  if (resultCount(it) > 0) return 'result'
  const live = (it.activities ?? []).filter(measuresAfter)
  if (live.length === 0) return 'activity'
  return live.every((a) => a.status === 'draft') ? 'publish' : 'waiting'
}

/**
 * A atividade ainda pode dar resultado de "depois"? Não, se sumiu ou se só
 * tem notas de antes da abertura: esperar a correção dela seria esperar algo
 * que não vem. Sem nota nenhuma ainda (rascunho, aplicada), pode.
 */
export function measuresAfter(a) {
  if (!a || a.missing) return false
  return (a.evidence_after ?? 0) > 0 || !((a.evidence_before ?? 0) > 0)
}

// ---- Lista única: Diagnóstico + Letramento ---------------------------------

const LIT_STATUS = { planejada: 'active', em_andamento: 'active', concluida: 'done', cancelada: 'canceled' }

/**
 * Junta as intervenções do Diagnóstico às do Letramento numa lista só, da mais
 * nova para a mais antiga. status: active | done | canceled | todas; origin:
 * '' | diagnostico | letramento; classId filtra a turma.
 */
export function mergeInterventions(diag = [], lit = [], { status = 'active', origin = '', classId = '' } = {}) {
  const a = origin === 'letramento' ? [] : diag.map((it) => ({ ...it, origin: 'diagnostico', group: it.status }))
  const b =
    origin === 'diagnostico'
      ? []
      : lit.map((it) => ({ ...it, origin: 'letramento', group: LIT_STATUS[it.status] ?? 'active' }))
  return [...a, ...b]
    .filter((it) => (status === 'todas' || it.group === status) && (!classId || it.class_id === classId))
    .sort((x, y) => String(y.created_at).localeCompare(String(x.created_at)))
}
