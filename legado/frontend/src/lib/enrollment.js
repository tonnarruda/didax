// Matrícula e cadastro do aluno (SPEC-025): rótulos e resumos das telas de
// turma, de alunos e de professores. Sem DOM, para testar no node.

/** Motivos de encerrar a matrícula que a tela oferece (MT-05). A transferência tem ação própria. */
export const END_REASONS = [
  { value: 'left_school', label: 'Saiu da escola', hint: 'O aluno deixa de estudar aqui. O histórico na turma fica.' },
  { value: 'correction', label: 'Matriculado por engano', hint: 'Corrige uma matrícula feita na turma errada.' },
]

const REASON_LABEL = {
  transferred: 'Transferido',
  left_school: 'Saiu da escola',
  year_closed: 'Fim do ano letivo',
  correction: 'Matrícula corrigida',
}

/** Rótulo do motivo do encerramento. */
export function endReasonLabel(reason) {
  return REASON_LABEL[reason] ?? ''
}

/** Situação do cadastro do aluno. */
export function studentStatusLabel(status) {
  return status === 'inactive' ? 'Inativo' : 'Ativo'
}

/** Data "dd/mm/aaaa" de um ISO; vazio se não houver. */
export function dateBR(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? '' : d.toLocaleDateString('pt-BR', { timeZone: 'UTC' })
}

/** Uma linha do histórico de matrículas: "6º ano A · 2026 · 03/02/2026 a 10/06/2026 · Transferido". */
export function enrollmentLine(e) {
  const period = e.ended_at ? `${dateBR(e.started_at)} a ${dateBR(e.ended_at)}` : `desde ${dateBR(e.started_at)}`
  return [e.class_name || 'Turma', e.school_year, period, e.status === 'active' ? 'Ativa' : endReasonLabel(e.end_reason)]
    .filter(Boolean)
    .join(' · ')
}

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

/**
 * Resumo da matrícula em lote (MT-03): quantos entraram e, à parte, quem não
 * entrou e por quê. { tone, text }.
 */
export function enrollSummary(items = []) {
  const by = (o) => items.filter((it) => it.outcome === o)
  const ok = by('enrolled')
  const parts = []
  if (ok.length) parts.push(`${plural(ok.length, 'aluno matriculado', 'alunos matriculados')}.`)
  const already = by('already_enrolled')
  if (already.length) {
    parts.push(`Já matriculado neste ano: ${already.map((it) => `${it.name}${it.enrollment?.class_name ? ` (${it.enrollment.class_name})` : ''}`).join(', ')}. Use “Transferir para esta turma”.`)
  }
  const inactive = by('inactive')
  if (inactive.length) parts.push(`Inativo, reative no cadastro antes: ${inactive.map((it) => it.name).join(', ')}.`)
  const missing = by('not_found')
  if (missing.length) parts.push(`${plural(missing.length, 'aluno não encontrado', 'alunos não encontrados')} no cadastro.`)
  const tone = ok.length === items.length ? 'success' : ok.length ? 'info' : 'error'
  return { tone, text: parts.join(' ') || 'Nenhum aluno selecionado.' }
}

/**
 * Como cada aluno do cadastro aparece na busca de "Adicionar alunos" (UI-03):
 * já nesta turma, em outra turma do ano (pode transferir) ou livre.
 * classId é a turma aberta; student.enrollment é a matrícula ativa no ano.
 */
export function pickState(student, classId) {
  if (student.status === 'inactive') return { kind: 'inactive', note: 'Inativo' }
  const e = student.enrollment
  if (!e) return { kind: 'free', note: 'Sem turma' }
  if (e.class_id === classId) return { kind: 'here', note: 'Já está nesta turma' }
  return { kind: 'elsewhere', note: `Em ${e.class_name || 'outra turma'}` }
}

/** Turmas para onde transferir: do mesmo ano, ativas, fora a de origem. */
export function transferTargets(classes = [], from) {
  return classes
    .filter((c) => c.id !== from?.id && (c.status ?? 'active') === 'active' && (!from?.school_year || c.school_year === from.school_year))
    .sort((a, b) => a.name.localeCompare(b.name, 'pt-BR', { numeric: true }))
}

/** Situação do professor na lista da escola (PF-03). */
export function teacherStatus(status) {
  switch (status) {
    case 'pending':
      return { label: 'Convite pendente', tone: 'warn', canReissue: true }
    case 'disabled':
      return { label: 'Desativado', tone: 'muted', canReissue: false }
    default:
      return { label: null, tone: null, canReissue: false }
  }
}
