/** Portal dos responsáveis (F4-02): rótulos e regras da tela, sem DOM. */

export const RELATIONSHIPS = [
  { value: 'mae', label: 'Mãe' },
  { value: 'pai', label: 'Pai' },
  { value: 'responsavel', label: 'Responsável legal' },
  { value: 'outro', label: 'Outro' },
]

export const SECTIONS = [
  { key: 'report_card', label: 'Boletim' },
  { key: 'activities', label: 'Atividades' },
  { key: 'grades', label: 'Notas' },
]

/** O que nunca vai para o portal, qualquer que seja a configuração (revisão LGPD, R3). */
export const NEVER_SHOWN = 'Observações pedagógicas, diagnóstico por habilidade, intervenções, alertas de gestão, respostas e devolutivas nunca aparecem no portal.'

const ACCESS = { pending: 'Convite pendente', active: 'Acesso ativo', disabled: 'Conta desativada' }

export function accessLabel(a) {
  return ACCESS[a] ?? '—'
}

const ACTIVITY = {
  pendente: { label: 'Não entregue', tone: 'warn' },
  entregue: { label: 'Entregue, aguardando correção', tone: 'muted' },
  corrigida: { label: 'Corrigida', tone: 'ok' },
}

export function activityStatus(s) {
  return ACTIVITY[s] ?? { label: s, tone: 'muted' }
}

const KIND = { prova: 'Prova', trabalho: 'Trabalho', atividade: 'Atividade', simulado: 'Simulado' }

export function kindLabel(k) {
  return KIND[k] ?? k
}

/** As seções liberadas, na ordem da tela. */
export function visibleSections(sections = []) {
  return SECTIONS.filter((s) => sections.includes(s.key))
}

/**
 * Link do convite a partir do token, no formato de todo convite do Didax
 * (`/convite#token=`, o mesmo do backoffice). O token vai no fragmento, que
 * não chega ao servidor nem a logs e Referer. Achado na QA da F4-02: com
 * `?token=` a tela do convite não lia o token e o declarava inválido.
 */
export function inviteURL(origin, token) {
  return `${origin}/convite#token=${encodeURIComponent(token)}`
}

/** "2 ativos · 1 revogado" para o título da lista. */
export function linksSummary(links = []) {
  const active = links.filter((l) => l.status === 'active').length
  const revoked = links.length - active
  const parts = [`${active} ${active === 1 ? 'ativo' : 'ativos'}`]
  if (revoked) parts.push(`${revoked} ${revoked === 1 ? 'revogado' : 'revogados'}`)
  return parts.join(' · ')
}

/** Valida o formulário de vínculo; devolve o erro de cada campo. */
export function linkErrors(form) {
  const e = {}
  if (!form.class_id) e.class_id = 'Escolha a turma.'
  if (!form.student_id) e.student_id = 'Escolha o aluno.'
  if (!form.guardian_email?.trim()) e.guardian_email = 'Informe o e-mail.'
  else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.guardian_email.trim())) e.guardian_email = 'E-mail inválido.'
  if (!form.relationship) e.relationship = 'Escolha o parentesco.'
  return e
}

/**
 * Aba de notas que abre primeiro: o período de hoje, se já tem nota; senão o
 * mais recente antes dele que tenha nota (no começo do bimestre o responsável
 * vê o que acabou de fechar, não uma aba vazia); sem nota nenhuma, o de hoje.
 */
export function defaultGradePeriod(view) {
  const periods = view?.periods ?? []
  if (periods.length === 0) return ''
  const idx = periods.findIndex((p) => p.id === view.current)
  const upTo = idx >= 0 ? periods.slice(0, idx + 1) : periods
  const withGrades = upTo.filter((p) => p.count > 0)
  if (withGrades.length) return withGrades[withGrades.length - 1].id
  return idx >= 0 ? periods[idx].id : periods[periods.length - 1].id
}

/** As notas de um período, na ordem em que vieram (mais recentes primeiro). */
export function gradesIn(view, periodId) {
  return (view?.items ?? []).filter((g) => g.period_id === periodId)
}

/** Nome do grupo para item sem disciplina: fica por último. */
export const NO_SUBJECT = 'Sem disciplina'

/**
 * Agrupa atividades ou notas por disciplina, para o responsável ler matéria
 * por matéria: grupos em ordem alfabética (pt-BR), "Sem disciplina" no fim,
 * e dentro de cada grupo a ordem em que os itens vieram.
 */
export function groupBySubject(items = []) {
  const groups = new Map()
  for (const it of items) {
    const name = (it.subject ?? '').trim() || NO_SUBJECT
    if (!groups.has(name)) groups.set(name, [])
    groups.get(name).push(it)
  }
  return [...groups.entries()]
    .map(([subject, list]) => ({ subject, items: list }))
    .sort((a, b) => (a.subject === NO_SUBJECT) - (b.subject === NO_SUBJECT) || a.subject.localeCompare(b.subject, 'pt-BR'))
}
