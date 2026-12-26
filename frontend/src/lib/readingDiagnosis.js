// Diagnóstico da Fluência Leitora. Funções puras, testadas em readingDiagnosis.test.js.

export const LEVEL_OPTIONS = [
  ['pre_leitor', 'Pré-leitor'],
  ['leitor_iniciante', 'Leitor iniciante'],
  ['leitor_em_desenvolvimento', 'Leitor em desenvolvimento'],
  ['leitor_fluente', 'Leitor fluente'],
]

export const isPending = (t) => t.diagnosis?.status === 'pendente'

/** Texto da coluna da lista. */
export function diagnosisCell(t) {
  const d = t.diagnosis
  if (!d) return '—'
  if (d.status === 'pendente') return 'Analisando…'
  if (d.status === 'falhou') return 'Análise falhou'
  return d.level_label
}

/** Apto, ainda não apto ou null quando não há categoria. */
export function aptitude(d) {
  if (!d?.verdict) return null
  return d.apt ? { tone: 'teal', label: 'Apto para a série' } : { tone: 'amber', label: 'Ainda não apto' }
}

const number = (v) => String(v).replace('.', ',')
// Uma casa: 90,4% não pode aparecer como "90%" ao lado de "mais de 90%".
const exactPercent = (v) => `${number(Math.round(v * 1000) / 10)}%`

/** A leitura diante da referência da série, uma linha por critério. Sem categoria, a medida não serve para comparar. */
export function comparison(d, part) {
  if (!d?.mark || !d.verdict || part?.words_per_minute == null) return []
  const { words_per_minute: speed, above, accuracy } = d.mark
  return [
    { label: 'Velocidade', value: `${number(part.words_per_minute)} palavras corretas por minuto`, goal: above ? `mais de ${speed}` : `${speed} ou mais`, met: d.speed_met },
    { label: 'Precisão', value: exactPercent(part.accuracy), goal: `mais de ${exactPercent(accuracy)}`, met: d.accuracy_met },
  ]
}
