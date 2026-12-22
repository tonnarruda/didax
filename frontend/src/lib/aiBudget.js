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

/**
 * Monta o que o cartão mostra. null quando a escola não tem franquia (o cartão
 * não aparece).
 */
export function aiBudgetView(data) {
  if (!data?.configured) return null
  const percent = Math.max(0, Number(data.percent) || 0)
  const resets = dayMonth(data.resets_on)
  const level = data.level === 'exhausted' || data.level === 'warn' ? data.level : 'ok'
  const bar = Math.min(percent, 100)
  // Sem projeção de fim antes de virar o mês, o cartão mostra só o percentual.
  let forecast = ''
  if (level === 'exhausted') forecast = `Pausada até ${resets}`
  else if (data.projected_end_on) forecast = `No ritmo atual, acaba em ${dayMonth(data.projected_end_on)}`
  return {
    level,
    percent,
    bar,
    used: `${Math.min(percent, 100)}% usado`,
    forecast,
    resets: `Renova em ${resets}`,
    tone: level === 'exhausted' ? 'danger' : level === 'warn' ? 'warn' : 'ok',
    alert:
      level === 'exhausted'
        ? `A IA do Didax está pausada na escola até ${resets}. O Letramento segue pelo pacote de correções. Para liberar antes, fale com a Didax.`
        : level === 'warn'
          ? 'A IA do mês está acabando. Quando chegar a 100%, a IA para até o mês virar.'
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
