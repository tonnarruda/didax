/**
 * Sessão do operador (SPEC-016 BO-02): o token vale 30 min e a tela o renova
 * enquanto o operador usa o backoffice. Parado, o token vence e a sessão cai;
 * o servidor nunca renova além de 12 h do login.
 */

/** Renova no máximo a cada 5 min: a sessão cai entre 25 e 30 min sem uso. */
export const REFRESH_EVERY_MS = 5 * 60 * 1000

/** Atividade conta no máximo uma vez a cada 30 s (mousemove dispara muito). */
export const ACTIVITY_THROTTLE_MS = 30 * 1000

/**
 * shouldRefresh diz se a atividade de agora deve renovar o token: há sessão,
 * ela ainda vale e o token tem 5 min ou mais. Sessão sem issuedAt (gravada
 * antes da renovação existir) renova na primeira atividade.
 */
export function shouldRefresh(session, now = Date.now()) {
  if (!session?.token) return false
  const expires = new Date(session.expiresAt).getTime()
  if (!Number.isFinite(expires) || expires <= now) return false
  return now - Number(session.issuedAt ?? 0) >= REFRESH_EVERY_MS
}

/** msUntilExpiry é quanto falta para o token vencer (0 se já venceu ou é inválido). */
export function msUntilExpiry(session, now = Date.now()) {
  const expires = new Date(session?.expiresAt).getTime()
  return Number.isFinite(expires) ? Math.max(expires - now, 0) : 0
}
