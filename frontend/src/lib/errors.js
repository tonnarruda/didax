// Erro da API → o que a tela mostra (SPEC-005 BR-57). Mensagens do backend
// valem quando existem: são escritas para o usuário (SPEC-001 BR-03 só esconde
// a do 500).
import { ErrorCode } from '../api/client.js'

/** Motivo de campo (details do 422) → texto. Campo sem tradução usa o genérico. */
const reasons = {
  required: 'Preencha este campo.',
  too_long: 'Texto longo demais.',
  too_short: 'Texto curto demais.',
  invalid: 'Valor inválido.',
  invalid_type: 'Valor inválido.',
  out_of_range: 'Fora do intervalo permitido.',
  not_allowed: 'Opção não permitida.',
  unknown_field: 'Campo não reconhecido.',
  too_many: 'Itens demais.',
  duplicated: 'Repetido.',
  incorrect: 'Senha atual incorreta.',
  empty: 'Arquivo vazio.',
  too_large: 'Arquivo maior que 12 MB.',
  unsupported_type: 'Tipo de arquivo não aceito.',
  NOT_IN_GRADE_SUBJECT: 'Habilidade fora da série e disciplina da turma.',
  NOT_IN_MATRIX: 'Disciplina fora da matriz desta série.',
  INACTIVE: 'Disciplina inativa.',
  NOT_TEACHER: 'Só quem tem o papel de professor dá aula.',
  NOT_MEMBER: 'Pessoa fora da equipe desta escola.',
}

export function reasonText(reason) {
  return reasons[reason] ?? 'Valor inválido.'
}

/** Mapa campo → texto, para marcar o formulário. */
export function fieldErrors(err) {
  const out = {}
  for (const d of err?.details ?? []) {
    if (d?.field && !out[d.field]) out[d.field] = reasonText(d.reason)
  }
  return out
}

/** "2 min", "45 s": o tempo do Retry-After para o usuário. */
export function waitText(seconds) {
  if (!seconds || seconds <= 0) return ''
  if (seconds < 60) return `${seconds} s`
  return `${Math.ceil(seconds / 60)} min`
}

/**
 * Como mostrar um erro: { tone, title, message, fields, retryAfter, kind }.
 * kind ajuda a tela a escolher a ação: 'session', 'forbidden', 'notFound',
 * 'version', 'conflict', 'credits', 'subscription', 'seats', 'rate', 'ai', 'network', 'invalid', 'other'.
 */
/** Primeira letra maiúscula: algumas mensagens do backend vêm em minúscula. */
export function sentence(text) {
  if (!text) return text
  return text.charAt(0).toLocaleUpperCase('pt-BR') + text.slice(1)
}

export function describeError(err) {
  const code = err?.code
  const msg = sentence(err?.message)
  const base = { tone: 'danger', fields: {}, retryAfter: err?.retryAfter ?? 0 }
  switch (code) {
    case ErrorCode.UNPROCESSABLE:
      return { ...base, kind: 'invalid', title: 'Confira os campos marcados.', message: '', fields: fieldErrors(err) }
    case ErrorCode.BAD_REQUEST:
      return { ...base, kind: 'invalid', title: 'Não foi possível enviar.', message: msg }
    case ErrorCode.UNAUTHENTICATED:
      return { ...base, kind: 'session', title: 'Sua sessão terminou.', message: 'Entre de novo para continuar.' }
    case ErrorCode.FORBIDDEN:
      return { ...base, tone: 'warning', kind: 'forbidden', title: 'Sem permissão.', message: msg }
    case ErrorCode.NOT_FOUND:
      return { ...base, tone: 'warning', kind: 'notFound', title: 'Não encontrado.', message: msg }
    case ErrorCode.CONFLICT:
      // 409 de versão (SPEC-004 FR-76) pede recarregar; os outros, só a mensagem.
      return /alterado por outra pessoa/i.test(msg ?? '')
        ? { ...base, tone: 'warning', kind: 'version', title: 'Este plano mudou em outro lugar.', message: msg }
        : { ...base, tone: 'warning', kind: 'conflict', title: msg }
    case ErrorCode.PAYMENT_REQUIRED:
      // Três 402 no backend: créditos de IA (SPEC-004), assinatura (SPEC-003 FR-54,
      // SPEC-004 D-31) e vagas de professor (SPEC-003 FR-52).
      if (/assinatura/i.test(msg ?? ''))
        return { ...base, tone: 'warning', kind: 'subscription', title: msg, message: 'Fale com a direção da escola.' }
      if (/professores contratados|vagas/i.test(msg ?? ''))
        return { ...base, tone: 'warning', kind: 'seats', title: msg, message: 'Libere uma vaga ou peça mais vagas à equipe Didax.' }
      return { ...base, tone: 'warning', kind: 'credits', title: msg }
    case ErrorCode.RATE_LIMITED: {
      const wait = waitText(err.retryAfter)
      return { ...base, tone: 'warning', kind: 'rate', title: msg, message: wait ? `Tente de novo em ${wait}.` : '' }
    }
    case ErrorCode.BAD_GATEWAY:
    case ErrorCode.UNAVAILABLE:
      return { ...base, kind: 'ai', title: msg }
    case ErrorCode.NETWORK:
      return { ...base, kind: 'network', title: msg }
    default:
      return { ...base, kind: 'other', title: 'Algo deu errado do nosso lado.', message: 'Tente de novo em instantes.' }
  }
}
