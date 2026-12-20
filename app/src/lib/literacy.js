/** Seções e rótulos do Letramento no padrão do legado. */

export const STAFF_SECTIONS = [
  { id: 'producao-textual', label: 'Produção Textual' },
  { id: 'leitura', label: 'Fluência Leitora' },
  { id: 'redacao-enem', label: 'Redação ENEM' },
  { id: 'evolucao', label: 'Evolução' },
]

export const STUDENT_SECTIONS = [
  { id: 'producao-textual', label: 'Minhas redações' },
  { id: 'leitura', label: 'Minhas leituras' },
  { id: 'redacao-enem', label: 'Preparação ENEM' },
  { id: 'evolucao', label: 'Minha evolução' },
]

/** Seções do módulo para o papel. */
export function literacySections(role) {
  if (role === 'aluno') return STUDENT_SECTIONS
  return STAFF_SECTIONS
}

/** Coordenação, direção e admin abrem na visão geral. */
export function literacyHome(role) {
  if (role === 'coordenador' || role === 'diretor' || role === 'administrador') return 'visao-geral'
  return 'producao-textual'
}

/** Campo da API nova, que serializa o domínio em PascalCase. */
export function litField(item, key) {
  if (!item) return ''
  if (item[key] != null && item[key] !== '') return item[key]
  const pascal = key.split('_').map((part) => (part === 'id' ? 'ID' : part.charAt(0).toUpperCase() + part.slice(1))).join('')
  return item[pascal] ?? ''
}

const PROMPT_STATUS = { draft: 'Rascunho', approved: 'Aprovada', archived: 'Arquivada' }
const ACTIVITY_STATUS = { draft: 'Rascunho', published: 'Publicada', closed: 'Encerrada' }
const SUBMISSION_STATUS = { draft: 'Rascunho', submitted: 'Entregue', corrected: 'Corrigida', published: 'Publicada' }

export function promptStatusLabel(status) {
  return PROMPT_STATUS[status] ?? status
}

export function activityStatusLabel(status) {
  return ACTIVITY_STATUS[status] ?? status
}

export function submissionStatusLabel(status) {
  return SUBMISSION_STATUS[status] ?? status
}
