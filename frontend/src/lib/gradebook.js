/**
 * Situação de um aluno no boletim do período (SPEC-017 BL-12).
 * Devolve { label, tone } para o selo da tabela.
 */
export function situation(row) {
  if (!row) return { label: '—', tone: 'neutral' }
  const semNota = row.average === null || row.average === undefined
  const semChamada = row.attendance === null || row.attendance === undefined
  if (row.below_grade && row.low_attendance) return { label: 'Abaixo da média e da frequência', tone: 'negative' }
  if (row.below_grade) return { label: 'Abaixo da média', tone: 'negative' }
  if (row.low_attendance) return { label: 'Frequência baixa', tone: 'negative' }
  if (semNota && semChamada) return { label: 'Sem notas nem chamada', tone: 'neutral' }
  if (semNota) return { label: 'Sem notas', tone: 'neutral' }
  return { label: 'Dentro do esperado', tone: 'positive' }
}

/** "87,5%" ou "—". */
export function percentLabel(value) {
  if (value === null || value === undefined) return '—'
  return `${Number(value).toLocaleString('pt-BR', { maximumFractionDigits: 1 })}%`
}

/** Ordena por nome à moda brasileira (acentos no lugar certo). */
export function byName(a, b) {
  return (a.name || '').localeCompare(b.name || '', 'pt-BR', { sensitivity: 'base' })
}

/** Rótulo e tom do resultado anual (SPEC-017 BL-10). */
export function annualLabel(annual) {
  if (!annual?.complete) return { label: 'Em andamento', tone: 'neutral' }
  switch (annual.situation) {
    case 'aprovado':
      return { label: 'Aprovado', tone: 'positive' }
    case 'abaixo_da_media':
      return { label: 'Abaixo da média', tone: 'negative' }
    case 'frequencia_insuficiente':
      return { label: 'Frequência insuficiente', tone: 'negative' }
    case 'abaixo_da_media_e_frequencia':
      return { label: 'Abaixo da média e da frequência', tone: 'negative' }
    default:
      return { label: 'Sem notas', tone: 'neutral' }
  }
}
