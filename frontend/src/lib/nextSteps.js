/**
 * Próximo passo de cada turma (F-03): textos e destinos da tela. A escolha do
 * passo e os números são do servidor; aqui nada é decidido nem somado de novo.
 */
import { pct } from './diagnosis.js'

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`
const q = encodeURIComponent

/** Nomes à vista no "por quê?"; o resto vira "e mais N". */
const NAMES = 5

const list = (items, max) => {
  const shown = items.slice(0, max)
  const more = items.length - shown.length
  if (more > 0) return `${shown.join(', ')} e mais ${more}`
  return shown.length > 1 ? `${shown.slice(0, -1).join(', ')} e ${shown.at(-1)}` : shown.join('')
}

/** "neste bimestre", "neste trimestre"…; "neste período" quando não dá para saber. */
export function inPeriod(period) {
  const word = /bimestre|trimestre|semestre/i.exec(period?.name ?? '')?.[0].toLowerCase()
  return `neste ${word ?? 'período'}`
}

/** "12 provas" quando todas são provas; senão, "12 entregas". */
function deliveries(step) {
  const exams = (step.assessments ?? []).length > 0 && step.assessments.every((a) => a.kind === 'prova')
  return exams ? plural(step.ungraded, 'prova', 'provas') : plural(step.ungraded, 'entrega', 'entregas')
}

/** O passo em uma frase. */
export function stepText(step, item, { period, hasDiagnosis = true } = {}) {
  switch (step.kind) {
    case 'correct':
      return `${deliveries(step)} para corrigir`
    case 'intervene':
      return `${plural(step.skill.students.length, 'aluno', 'alunos')} com dificuldade em ${step.skill.skill_code}`
    case 'check_result':
      return 'Já dá para ver se funcionou'
    case 'create_activity':
      return step.intervention.draft_id ? 'Atividade da intervenção em rascunho' : 'Intervenção sem atividade'
    case 'assess':
      return hasDiagnosis ? `Ainda sem diagnóstico ${inPeriod(period)}` : `Nenhuma avaliação corrigida ${inPeriod(period)}`
    case 'snoozed':
      return 'Passo adiado'
    default:
      return item?.students === 0 ? 'Turma sem alunos' : 'Em dia'
  }
}

/** Os números usados na escolha (F03-2), em frases curtas. */
export function stepReasons(step, item, { period, criteria } = {}) {
  const itv = step.intervention
  const others = step.other_interventions > 0
    ? [`${plural(step.other_interventions, 'outra intervenção', 'outras intervenções')} da turma na mesma situação.`] : []
  switch (step.kind) {
    case 'correct': {
      const by = step.assessments.map((a) => `${a.title} (${a.ungraded})`)
      return [`Sem correção em ${plural(by.length, 'avaliação', 'avaliações')}: ${list(by, 3)}.`]
    }
    case 'intervene': {
      const { skill, other_skills: more = [] } = step
      const cut = criteria ? `Acerto abaixo de ${criteria.difficulty_below}%, com evidência suficiente,` : 'Dificuldade identificada'
      return [
        skill.description ? `${skill.skill_code}: ${skill.description}` : '',
        `${cut} e nenhuma intervenção em andamento para a habilidade.`,
        `${skill.students.length === 1 ? 'Aluno' : 'Alunos'}: ${list(skill.students.map((s) => `${s.student_name || 'sem nome'} (${pct(s.percent)})`), NAMES)}.`,
        more.length > 0 ? `Também em ${list(more.map((s) => `${s.skill_code} (${plural(s.students, 'aluno', 'alunos')})`), 3)}. Ao todo, ${plural(step.students_total, 'aluno', 'alunos')}, cada um contado uma vez.` : '',
      ].filter(Boolean)
    }
    case 'check_result':
      return [`${itv.with_result} de ${plural(itv.students, 'aluno', 'alunos')} da intervenção “${itv.title}” já ${itv.with_result === 1 ? 'tem' : 'têm'} nota depois da abertura.`, ...others]
    case 'create_activity':
      return [
        `A intervenção “${itv.title}”, com ${plural(itv.students, 'aluno', 'alunos')}, está em andamento ${itv.draft_id ? 'e a atividade ainda não foi publicada: nenhum aluno recebeu.' : 'sem atividade que meça o resultado.'}`,
        ...others,
      ]
    case 'assess': {
      const waiting = step.assessments ?? []
      return [
        `Nenhuma avaliação desta turma foi corrigida ${inPeriod(period)}${period?.name ? ` (${period.name})` : ''}.`,
        waiting.length > 0
          ? `${plural(waiting.length, 'prova publicada', 'provas publicadas')} ainda sem entrega: ${list(waiting.map((a) => a.title), 3)}. Se já aplicou em papel, envie as fotos.`
          : item.published_in_period > 0 ? `${plural(item.published_in_period, 'avaliação publicada', 'avaliações publicadas')}, ainda sem entrega dos alunos.` : '',
      ].filter(Boolean)
    }
    default: {
      if (item.students === 0) return ['Quem matricula os alunos é a gestão da escola.']
      // Em dia não é "todos aprenderam": só o que foi conferido, e quem falta medir.
      return [
        criteria ? 'Nada para corrigir, nenhum aluno com dificuldade identificada sem intervenção e nenhuma intervenção esperando você.' : 'Nada para corrigir.',
        item.graded_in_period > 0 ? `${plural(item.graded_in_period, 'avaliação corrigida', 'avaliações corrigidas')} ${inPeriod(period)}.` : '',
        item.students_waiting > 0 ? `${plural(item.students_waiting, 'aluno aguarda', 'alunos aguardam')} nova avaliação depois de uma intervenção concluída.` : '',
      ].filter(Boolean)
    }
  }
}

/**
 * O botão do passo: para onde leva, já com turma, disciplina, habilidade e
 * alunos (F03-6). `dialog` abre o formulário de intervenção na própria tela.
 */
export function stepAction(step, item, { hasDiagnosis = true } = {}) {
  const scope = `turma=${q(item.class_id)}&disciplina=${q(item.subject)}`
  switch (step.kind) {
    case 'correct':
      return { label: 'Corrigir', to: `/correcoes/${q(step.assessments[0].id)}?turma=${q(item.class_id)}` }
    case 'intervene':
      return { label: 'Criar intervenção', dialog: true }
    case 'check_result':
      return { label: 'Conferir resultado', to: `/radar/intervencoes/${q(step.intervention.id)}` }
    case 'create_activity':
      return step.intervention.draft_id
        ? { label: 'Publicar atividade', to: `/avaliacoes/${q(step.intervention.draft_id)}` }
        : { label: 'Criar atividade', to: `/radar/intervencoes/${q(step.intervention.id)}?atividade=1` }
    case 'assess':
      // Já há prova publicada: criar outra seria repetir. As fotos entram na
      // tela de correção dela.
      if (step.assessments?.length > 0) return { label: 'Enviar fotos das provas', to: `/correcoes/${q(step.assessments[0].id)}?turma=${q(item.class_id)}` }
      return { label: 'Criar avaliação', to: `/avaliacoes/novo?${scope}` }
    case 'clear':
      return hasDiagnosis && item.students > 0 ? { label: 'Ver diagnóstico', to: `/radar/diagnostico?${scope}` } : null
    default:
      return null
  }
}

/** Correção pendente não pode ser adiada (F03-5). */
export function canSnooze(step) {
  return ['intervene', 'check_result', 'create_activity', 'assess'].includes(step.kind)
}

/** "mais 2 pendências"; '' sem outras. */
export function othersLabel(item) {
  const n = item.others?.length ?? 0
  return n ? `mais ${plural(n, 'pendência', 'pendências')}` : ''
}

/** "até 06/01". */
export function untilText(iso) {
  const d = iso ? new Date(iso) : null
  return d && !Number.isNaN(d.getTime()) ? `até ${d.toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })}` : ''
}

/** As linhas da tela, na ordem do servidor: pendentes à vista, o resto recolhido (F03-3). */
export function splitItems(items) {
  const all = items ?? []
  const quiet = new Set(['clear', 'snoozed'])
  return {
    pending: all.filter((i) => !quiet.has(i.step.kind)),
    snoozed: all.filter((i) => i.step.kind === 'snoozed'),
    clear: all.filter((i) => i.step.kind === 'clear'),
  }
}

/** "7º A · Ciências". */
export function rowName(item) {
  return [item.class_name, item.subject].filter(Boolean).join(' · ')
}
