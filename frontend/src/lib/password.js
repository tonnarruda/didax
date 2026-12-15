// Regras de senha da SPEC-002 FR-09, conferidas antes de enviar (o backend
// confere de novo): 8 a 72 bytes (limite do bcrypt), diferente do e-mail.

export const MIN_BYTES = 8
export const MAX_BYTES = 72

const bytes = (s) => new TextEncoder().encode(s).length

/** Erro do campo senha (texto) ou '' quando passa. */
export function passwordError(password, email = '') {
  if (!password) return 'Crie uma senha.'
  const n = bytes(password)
  if (n < MIN_BYTES) return `Use pelo menos ${MIN_BYTES} caracteres.`
  if (n > MAX_BYTES) return 'Senha longa demais.'
  if (email && password.trim().toLowerCase() === email.trim().toLowerCase()) return 'A senha não pode ser o seu e-mail.'
  return ''
}

/** Erro da confirmação ou ''. */
export function confirmError(password, confirm) {
  if (!confirm) return 'Repita a senha.'
  return password === confirm ? '' : 'As senhas não são iguais.'
}
