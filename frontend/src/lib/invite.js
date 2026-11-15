/** Regras puras da tela de convite (SPEC-015 IV-09, IV-11) — testáveis sem DOM. */

/** Mínimo de caracteres da senha (US-07). */
export const MIN_PASSWORD_LENGTH = 8

/** Máximo em bytes UTF-8 da senha (limite do bcrypt, US-07). */
export const MAX_PASSWORD_BYTES = 72

/**
 * Extrai o token do fragmento (`#token=…`). O fragmento não vai ao servidor
 * nem ao log de acesso (IV-09).
 * @param {string} hash ex.: window.location.hash
 * @returns {string}
 */
export function parseInviteToken(hash = '') {
  const raw = hash.startsWith('#') ? hash.slice(1) : hash
  const value = new URLSearchParams(raw).get('token')
  return (value ?? '').trim()
}

/**
 * Valida senha e confirmação. Devolve a mensagem de erro, ou '' quando ok.
 * @param {string} password
 * @param {string} confirm
 */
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

/** Mensagem única para convite inválido, expirado, usado ou revogado (IV-12). */
export const INVALID_INVITE_MESSAGE =
  'Este convite é inválido, expirou ou já foi usado. Peça um novo link à escola.'

/** Destino após definir a senha (IV-11). */
export const LOGIN_AFTER_INVITE = '/login?convite=ok'
