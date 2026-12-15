/** Junta classes CSS, ignorando falsos: cx('btn', primary && 'btn--primary'). */
export function cx(...parts) {
  return parts.filter(Boolean).join(' ')
}
