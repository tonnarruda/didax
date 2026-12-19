import type { Role } from '@/types/auth'
import { ROLE_LABELS } from '@/types/auth'

export interface OperatorFormValues {
  email: string
  name: string
  role: Role | ''
}

export type OperatorFormErrors = Partial<Record<keyof OperatorFormValues, string>>

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

/** Mesmas regras do domínio (operator.Validate): e-mail com @, nome até 120 letras, perfil válido. */
export function validateOperator(v: OperatorFormValues): OperatorFormErrors {
  const errors: OperatorFormErrors = {}
  const email = v.email.trim()
  const name = v.name.trim()
  if (!email) errors.email = 'Informe o e-mail.'
  else if (!EMAIL_RE.test(email)) errors.email = 'E-mail inválido.'
  if (!name) errors.name = 'Informe o nome.'
  else if ([...name].length > 120) errors.name = 'Use no máximo 120 caracteres.'
  if (!v.role) errors.role = 'Escolha o perfil.'
  else if (!(v.role in ROLE_LABELS)) errors.role = 'Perfil inválido.'
  return errors
}

export const hasErrors = (e: object) => Object.keys(e).length > 0
