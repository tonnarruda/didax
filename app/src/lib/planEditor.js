/** Regras de tela do editor de plano, no recorte do legado. */

export const PLAN_EDITOR_TABS = [
  { id: 'visao', label: 'Visão geral' },
  { id: 'roteiro', label: 'Roteiro da aula' },
  { id: 'avaliacao', label: 'Avaliação' },
  { id: 'materiais', label: 'Materiais e anexos' },
]

export const PLAN_AI_ACTIONS = [
  { action: 'rewrite', label: 'Reescrever' },
  { action: 'simplify', label: 'Simplificar linguagem' },
  { action: 'lengthen', label: 'Ampliar a aula' },
  { action: 'shorten', label: 'Encurtar a aula' },
  { action: 'harden', label: 'Aumentar dificuldade' },
  { action: 'adapt_asd', label: 'Adaptar para TEA' },
  { action: 'adapt_adhd', label: 'Adaptar para TDAH' },
  { action: 'adapt_low_literacy', label: 'Adaptar para baixa alfabetização' },
  { action: 'insert_dynamic', label: 'Criar dinâmica' },
  { action: 'insert_practical_activity', label: 'Inserir atividade prática' },
  { action: 'insert_group_activity', label: 'Inserir atividade em grupo' },
  { action: 'generate_exercises', label: 'Gerar exercícios' },
  { action: 'generate_rubric', label: 'Gerar rubrica' },
  { action: 'generate_materials_list', label: 'Gerar lista de materiais' },
  { action: 'generate_homework', label: 'Gerar dever de casa' },
  { action: 'generate_assessment', label: 'Gerar avaliação' },
  { action: 'generate_slides', label: 'Gerar slides' },
]

export const PLAN_AI_GROUPS = [
  { title: 'Ajustar', actions: ['rewrite', 'simplify', 'harden', 'shorten', 'lengthen'] },
  { title: 'Adaptar', actions: ['adapt_asd', 'adapt_adhd', 'adapt_low_literacy'] },
  {
    title: 'Acrescentar',
    actions: [
      'insert_dynamic',
      'insert_practical_activity',
      'insert_group_activity',
      'generate_exercises',
      'generate_rubric',
      'generate_materials_list',
      'generate_homework',
    ],
  },
  { title: 'Criar a partir do plano', actions: ['generate_slides', 'generate_assessment'] },
]

const TAB_QUICK = {
  visao: ['adapt_asd', 'adapt_adhd', 'simplify', 'insert_dynamic'],
  roteiro: ['adapt_asd', 'adapt_adhd', 'insert_dynamic', 'shorten'],
  avaliacao: ['generate_rubric', 'generate_exercises', 'generate_assessment'],
  materiais: ['generate_materials_list', 'generate_slides', 'generate_homework'],
}

/** Kind que a API de adaptação espera a partir da ação do Tuco. */
export function adaptKind(action) {
  if (action === 'adapt_asd') return 'asd'
  if (action === 'adapt_adhd') return 'adhd'
  if (action === 'adapt_low_literacy') return 'low_literacy'
  return ''
}

/** Junta disciplina, série e duração para o cabeçalho do editor. */
export function planMetaLine(plan = {}) {
  const parts = [plan.subject, plan.grade, plan.duration_minutes ? `${plan.duration_minutes} min` : ''].filter(Boolean)
  return parts.length ? parts.join(' · ') : '—'
}

/** Direção, plano arquivado ou na lixeira ficam somente leitura. */
export function planEditorReadOnly({ role, support = false, status } = {}) {
  if (!support && role === 'diretor') return true
  if (role === 'aluno') return true
  return status === 'archived' || status === 'trashed'
}

/** Monta o PATCH do plano só com os campos aceitos pela API. */
export function planSaveBody(plan = {}) {
  const content = plan.content ?? {}
  return {
    title: plan.title ?? '',
    subject: plan.subject ?? '',
    grade: plan.grade ?? '',
    class_ids: plan.class_ids ?? [],
    duration_minutes: plan.duration_minutes ?? 50,
    content: {
      objectives: content.objectives ?? [],
      skills: content.skills ?? [],
      syllabus: content.syllabus ?? '',
      methodology: content.methodology ?? '',
      stages: (content.stages ?? []).map((stage) => ({
        name: stage.name ?? '',
        duration_minutes: Number(stage.duration_minutes) || 0,
        description: stage.description ?? '',
      })),
      resources: content.resources ?? [],
      assessment: content.assessment ?? [],
      activities: content.activities ?? [],
      homework: content.homework ?? '',
      notes: content.notes ?? '',
    },
  }
}

/** Ações rápidas do Tuco Copilot para a aba aberta. */
export function tabQuickActions(tab) {
  return TAB_QUICK[tab] ?? TAB_QUICK.visao
}
