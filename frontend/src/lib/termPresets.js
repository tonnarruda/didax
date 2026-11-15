/** Modelos de ano letivo para a coordenação começar (datas editáveis depois). */
export function presetPeriods(kind, year) {
  const d = (m, day) => `${year}-${String(m).padStart(2, '0')}-${String(day).padStart(2, '0')}`
  if (kind === 'trimestre') {
    return [
      { name: '1º trimestre', start: d(2, 1), end: d(5, 15) },
      { name: '2º trimestre', start: d(5, 16), end: d(8, 31) },
      { name: '3º trimestre', start: d(9, 1), end: d(12, 20) },
    ]
  }
  return [
    { name: '1º bimestre', start: d(2, 1), end: d(4, 15) },
    { name: '2º bimestre', start: d(4, 16), end: d(6, 30) },
    { name: '3º bimestre', start: d(7, 1), end: d(9, 30) },
    { name: '4º bimestre', start: d(10, 1), end: d(12, 20) },
  ]
}

/** Primeiro problema dos períodos, para avisar antes de enviar; '' se ok. */
export function periodsProblem(periods) {
  if (!periods.length) return 'Inclua ao menos um período.'
  const sorted = [...periods].sort((a, b) => (a.start || '').localeCompare(b.start || ''))
  for (const p of sorted) {
    if (!p.name?.trim()) return 'Dê um nome a cada período.'
    if (!p.start || !p.end) return `Preencha início e fim de "${p.name}".`
    if (p.end < p.start) return `"${p.name}" termina antes de começar.`
  }
  for (let i = 1; i < sorted.length; i += 1) {
    if (sorted[i].start <= sorted[i - 1].end) return `"${sorted[i - 1].name}" e "${sorted[i].name}" se sobrepõem.`
  }
  return ''
}
