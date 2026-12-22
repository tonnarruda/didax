/**
 * Franquia mensal de IA da escola (DIDAX-COM-003 §6): a Didax libera um valor
 * por mês para toda a IA, exceto o Letramento. A escola vê só o percentual,
 * a projeção e quando renova; nunca valores em reais.
 */

/** "2027-01-01" → "01/01". */
export function dayMonth(iso) {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso ?? '')
  return m ? `${m[3]}/${m[2]}` : ''
}

/** Dias de hoje (Brasília) até a data ISO; null se a data for inválida. */
export function daysUntil(iso, now = new Date()) {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso ?? '')
  if (!m) return null
  const today = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Sao_Paulo' }).format(now)
  const [y, mo, d] = today.split('-').map(Number)
  return Math.round((Date.UTC(+m[1], +m[2] - 1, +m[3]) - Date.UTC(y, mo - 1, d)) / 86400000)
}

/**
 * Monta o que o cartão mostra, no padrão de franquia das operadoras: o que
 * resta em destaque, quando renova e, se o ritmo esgota antes, quando acaba.
 * A cor segue o que resta: verde com folga, âmbar da metade para baixo e
 * vermelho só quando a IA parou. null quando a escola não tem franquia.
 */
export function aiBudgetView(data, now = new Date()) {
  if (!data?.configured) return null
  const percent = Math.max(0, Number(data.percent) || 0)
  const left = Math.max(0, 100 - Math.min(percent, 100))
  const level = data.level === 'exhausted' || data.level === 'warn' ? data.level : 'ok'
  const resets = dayMonth(data.resets_on)
  const days = daysUntil(data.resets_on, now)
  const ends = dayMonth(data.projected_end_on)
  const tone = level === 'exhausted' ? 'danger' : left > 50 ? 'ok' : 'warn'
  const renews = `Renova em ${resets}`
  const countdown = days === 1 ? 'amanhã' : days > 1 ? `faltam ${days} dias` : ''
  let forecast = ''
  if (level === 'exhausted') forecast = 'A IA está pausada até renovar.'
  else if (ends) forecast = `No ritmo atual, acaba em ${ends}.`
  return {
    level,
    tone,
    left,
    value: `${left}%`,
    label: `${left}% disponível`,
    renews,
    countdown,
    forecast,
    alert:
      level === 'exhausted'
        ? 'O Letramento segue pelo pacote de correções. Para liberar a IA antes, fale com a Didax.'
        : level === 'warn'
          ? 'A franquia de IA do mês está acabando. Quando chegar a 0%, a IA para até renovar.'
          : '',
  }
}

/**
 * Limite de IA atingido (franquia do mês da escola ou limite semanal da
 * pessoa): tentar de novo não adianta até renovar. A tela mostra a mensagem
 * do servidor e não oferece "Tentar novamente".
 */
export function aiLimitReached(error) {
  return error?.code === 'ai_budget_exhausted' || error?.code === 'ai_weekly_limit'
}
