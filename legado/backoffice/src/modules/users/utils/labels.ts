import type { Tone } from '@/components'

export const ROLE_LABEL: Record<string, string> = {
  administrador: 'Administrador',
  diretor: 'Diretor',
  coordenador: 'Coordenador',
  professor: 'Professor',
  aluno: 'Aluno',
}

export const USER_STATUS: Record<string, { label: string; tone: Tone }> = {
  pending: { label: 'Aguardando senha', tone: 'warn' },
  active: { label: 'Ativo', tone: 'ok' },
  disabled: { label: 'Desativado', tone: 'neutral' },
}

export function statusOf(s: string): { label: string; tone: Tone } {
  return USER_STATUS[s] ?? { label: s || '—', tone: 'neutral' }
}

export const AI_FEATURE_LABEL: Record<string, string> = {
  plano_gerar: 'Gerar plano de aula',
  plano_revisar: 'Revisar plano com IA',
  plano_anual: 'Gerar plano anual',
  plano_sequencia: 'Gerar aulas da unidade',
  plano_perguntas: 'Perguntas antes de gerar o plano',
  questoes: 'Banco de questões',
  prova: 'Gerar prova',
  material: 'Material didático',
  recuperacao: 'Recuperação pelo diagnóstico',
  correcao_scan: 'Correção por scan',
  correcao_aberta: 'Correção de discursivas',
  correcao_aberta_lote: 'Correção de discursivas por questão',
  correcao_transcricao: 'Leitura das discursivas no papel',
  feedback: 'Feedback de correção',
  chat: 'Chat do Tuco',
  quiz: 'Gerar quiz',
  quiz_editar: 'Editar quiz com IA',
  letramento_proposta: 'Letramento: gerar proposta',
  letramento_transcricao: 'Letramento: transcrever manuscrito',
  letramento_correcao: 'Letramento: corrigir produção',
  letramento_enem: 'Letramento: corrigir redação ENEM',
  desconhecida: 'Origem desconhecida',
}
