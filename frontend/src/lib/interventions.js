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
