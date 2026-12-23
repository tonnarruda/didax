/** Erro de validação de um campo, como o backend devolve. */
export interface FieldError {
  field: string
  reason: string
}

/** Erro padronizado de qualquer chamada à API (§5.4). */
export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly details: FieldError[]

  constructor(status: number, code: string, message: string, details: FieldError[] = []) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.details = details
  }

  get isForbidden(): boolean {
    return this.status === 403
  }

  get isUnauthenticated(): boolean {
    return this.status === 401
  }

  get isConflict(): boolean {
    return this.status === 409
  }
}

/** Mensagem legível para qualquer erro, para a tela. */
export function errorMessage(err: unknown): string {
  if (err instanceof ApiError) {
    if (err.status === 403) {
      // A mensagem do backend explica a recusa (ex.: só configurações técnicas).
      const m = err.message && !/^Erro 403$/.test(err.message) ? err.message : 'Seu perfil não tem acesso a esta área'
      return m.charAt(0).toUpperCase() + m.slice(1) + (m.endsWith('.') ? '' : '.')
    }
    if (err.status === 0) return 'Sem conexão com o servidor.'
    return err.message
  }
  if (err instanceof Error) return err.message
  return 'Erro inesperado.'
}
