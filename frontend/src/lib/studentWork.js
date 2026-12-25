// O que o aluno vê em "Minhas redações" e "Minhas leituras" (SPEC-023): a
// situação DELE em cada atividade, não a da atividade, agrupada pelo que pede
// ação. Funções puras, testadas em studentWork.test.js.
import { isEnemActivity } from './enem.js'

export const GROUPS = [
  { id: 'todo', label: 'Para fazer' },
  { id: 'waiting', label: 'Aguardando o professor' },
  { id: 'done', label: 'Corrigidas' },
  { id: 'closed', label: 'Encerradas' },
]

/**
 * Situação de uma produção para o aluno. `sub` é a produção dele (ou nada);
 * `result_status: "published"` diz que a correção da versão atual foi publicada.
 * Devolve { group, label, tone, note }.
 */
export function writingState(activity, sub) {
  const closed = activity.status !== 'published'
  if (!sub) return closed ? { group: 'closed', label: 'Encerrada sem entrega', tone: 'neutral' } : { group: 'todo', label: 'Para fazer', tone: 'violet' }
  switch (sub.status) {
    case 'draft':
      if (closed && !sub.rewriting) return { group: 'closed', label: 'Encerrada · rascunho não enviado', tone: 'neutral' }
      return sub.rewriting ? { group: 'todo', label: 'Reescrevendo', tone: 'amber' } : { group: 'todo', label: 'Rascunho', tone: 'amber' }
    case 'processing':
    case 'evaluating':
      return { group: 'waiting', label: 'Em correção', tone: 'neutral' }
    case 'awaiting_validation':
      // D-18: quem confere a leitura das fotos é sempre o professor.
      return { group: 'waiting', label: 'Professor conferindo a leitura', tone: 'neutral' }
    case 'failed':
      return { group: 'waiting', label: 'Problema na correção', tone: 'pink', note: 'Seu texto está guardado; o professor pode pedir a correção de novo.' }
    default:
      if (sub.result_status === 'published') {
        const left = (activity.max_rewrites || 0) - (sub.rewrite_count || 0)
        return { group: 'done', label: 'Feedback disponível', tone: 'teal', note: left > 0 && !closed ? 'Você pode reescrever.' : '' }
      }
      if (sub.no_text) return { group: 'waiting', label: 'Entregue sem texto', tone: 'pink', note: 'Você saiu da página sem escrever.' }
      return { group: 'waiting', label: 'Entregue · aguardando o professor', tone: 'neutral', note: sub.left_page ? 'Entregue ao sair da página.' : '' }
  }
}

/** Situação de uma leitura para o aluno, a partir de `my_attempt`. */
export function readingState(activity) {
  const t = activity.my_attempt
  const closed = activity.status !== 'published'
  if (!t) return closed ? { group: 'closed', label: 'Encerrada sem leitura', tone: 'neutral' } : { group: 'todo', label: 'Para gravar', tone: 'violet' }
  if (t.rerecording && !closed) return { group: 'todo', label: 'Gravar de novo', tone: 'amber', note: 'Seu professor pediu outra gravação.' }
  if (t.status === 'in_progress') return closed ? { group: 'closed', label: 'Encerrada · não enviada', tone: 'neutral' } : { group: 'todo', label: 'Gravação começada', tone: 'amber' }
  if (t.status === 'published') return { group: 'done', label: 'Resultado disponível', tone: 'teal' }
  if (t.status === 'failed') return { group: 'waiting', label: 'Problema na medição', tone: 'pink' }
  if (t.status === 'rejected') return { group: 'closed', label: 'Leitura não aproveitada', tone: 'neutral', note: 'Fale com o professor.' }
  return { group: 'waiting', label: 'Enviada · aguardando o professor', tone: 'neutral' }
}

/**
 * Agrupa as atividades do aluno. Produções da matriz ENEM ficam fora (estão na
 * Preparação ENEM). Em "Para fazer", o prazo mais próximo primeiro; nos outros
 * grupos, a mais recente primeiro.
 */
export function groupWork(items, stateOf) {
  const due = (a) => (a.due_at ? new Date(a.due_at).getTime() : Infinity)
  const recent = (a) => -new Date(a.published_at || a.created_at || 0).getTime()
  const groups = GROUPS.map((g) => ({ ...g, items: [] }))
  for (const a of items) {
    const st = stateOf(a)
    groups.find((g) => g.id === st.group).items.push({ activity: a, state: st })
  }
  for (const g of groups) g.items.sort((x, y) => (g.id === 'todo' ? due(x.activity) - due(y.activity) : recent(x.activity) - recent(y.activity)))
  return groups.filter((g) => g.items.length)
}

/** Produções das aulas (sem as da matriz ENEM), com a produção do aluno ao lado. */
export function studentWritingGroups(activities = [], submissions = []) {
  const subOf = new Map(submissions.map((s) => [s.activity_id, s]))
  return groupWork(
    activities.filter((a) => !isEnemActivity(a)),
    (a) => writingState(a, subOf.get(a.id)),
  )
}

/**
 * Como o aluno está entregando esta produção: 'digitar' ou 'papel'. Reescrita
 * é sempre digitada; com fotos já recebidas, é papel; sem escolha do aluno,
 * digitar quando a atividade aceita (D-17: só a digitada é entregue ao sair).
 */
export function deliveryMode(activity, sub, chosen) {
  if (!activity || !sub) return null
  if (sub.rewriting) return 'digitar'
  if (sub.input_type === 'handwritten' && sub.file_count > 0) return 'papel'
  const modes = activity.modes ?? ['digital']
  if (!modes.includes('handwritten')) return 'digitar'
  if (!modes.includes('digital')) return 'papel'
  return chosen ?? 'digitar'
}

/** Situação da produção na lista do professor (D-17, D-18). */
export function teacherSubmissionLabel(s) {
  if (s.result_status === 'pending_review') return 'Correção pendente de revisão'
  if (s.result_status === 'published') return 'Feedback publicado'
  if (s.no_text) return 'Entregue sem texto'
  const queued = s.status === 'submitted' && QUEUED.includes(s.job_status)
  const base =
    {
      draft: s.rewriting ? 'Reescrevendo' : 'Escrevendo',
      submitted: queued ? 'Na fila de correção' : 'Entregue · aguardando correção por IA',
      processing: 'Lendo as fotos',
      evaluating: 'Corrigindo com IA',
      awaiting_validation: 'Conferir a leitura das fotos',
      completed: 'Corrigida',
      failed: 'Falha na correção',
    }[s.status] ?? s.status
  const flags = [s.left_page && 'entregue ao sair', s.late && 'atrasada', s.needs_attention && 'pede atenção', s.job_status === 'waiting_pack' && 'correção por IA indisponível no momento']
  return [base, ...flags.filter(Boolean)].join(' · ')
}

const QUEUED = ['queued', 'processing', 'waiting_pack']

/** O professor pode pedir a correção por IA desta produção (entregue, com texto, fora da fila). */
export function canAskAI(s) {
  return s.status === 'submitted' && !s.no_text && !QUEUED.includes(s.job_status)
}
