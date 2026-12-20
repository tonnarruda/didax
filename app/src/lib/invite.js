/** Regras puras da tela de convite. */

export const MIN_PASSWORD_LENGTH = 8
export const MAX_PASSWORD_BYTES = 72

export function parseInviteToken(hash = '') {
  const raw = hash.startsWith('#') ? hash.slice(1) : hash
  const value = new URLSearchParams(raw).get('token')
  return (value ?? '').trim()
}

export function validateNewPassword(password = '', confirm = '') {
  if (password.trim() === '') return 'Informe uma senha.'
  if ([...password].length < MIN_PASSWORD_LENGTH) {
    return `A senha precisa ter pelo menos ${MIN_PASSWORD_LENGTH} caracteres.`
  }
  if (new TextEncoder().encode(password).length > MAX_PASSWORD_BYTES) {
    return 'A senha é longa demais.'
  }
  if (password !== confirm) return 'As senhas não são iguais.'
  return ''
}

export const INVALID_INVITE_MESSAGE =
  'Este convite é inválido, expirou ou já foi usado. Peça um novo link à escola.'

export const LOGIN_AFTER_INVITE = '/?convite=ok'
